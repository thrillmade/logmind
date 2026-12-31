package cli

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMain keeps git away from this machine's settings.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "logmind-home")
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "XDG_CONFIG_HOME"} {
		os.Unsetenv(name)
	}
	for name, value := range map[string]string{
		"HOME": home, "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.com",
	} {
		os.Setenv(name, value)
	}
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	return dir
}

func run(dir string, args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := Run(dir, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func commit(t *testing.T, dir, name, content string) {
	t.Helper()
	write(t, dir, name, content)
	git(t, dir, "add", name)
	git(t, dir, "commit", "-q", "-m", name)
}

// anyCase skips a test where the disk tells AGENTS.md from agents.md.
func anyCase(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Skip("names differ by case on this disk")
	}
}

// snapshot is everything git can see and every byte in the folder.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		b.WriteString(git(t, dir, "status", "--porcelain", "--ignored", "--untracked-files=all"))
		b.WriteString(read(t, dir, ".git/config"))
	}
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			data, _ := os.ReadFile(path)
			fmt.Fprintf(&b, "%s %v %q\n", path, d.Type(), data)
		}
		return nil
	})
	return b.String()
}

func TestLogStartsItsOwnLine(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "docs/decisions-branches/main.md", "## 2026-01-01 10:00 - by hand\n\nno last newline")
	if code, _, errs := run(dir, "log", "next", "-r", "w"); code != 0 {
		t.Fatal(errs)
	}
	if got := read(t, dir, "docs/decisions-branches/main.md"); !strings.Contains(got, "no last newline\n\n## ") {
		t.Fatalf("%q", got)
	}
}

func TestLogWritesTheEntryInTheForm(t *testing.T) {
	dir := newRepo(t)
	code, out, errs := run(dir, "log", "Keep sessions in the database", "-r", "Restarts signed people out.",
		"-a", "Redis", "--alternative=signed cookies", "-i", "One more read", "-i", "Nightly cleanup", "--no-commit", "--stage", "scoped")
	want := "Wrote the reason to docs/decisions-branches/main.md. Commit that file with the change.\n"
	if code != 0 || out != want || errs != "" {
		t.Fatalf("code %d\nstdout %q\nstderr %q", code, out, errs)
	}
	got := read(t, dir, "docs/decisions-branches/main.md")
	form := regexp.MustCompile(`^## \d{4}-\d{2}-\d{2} \d{2}:\d{2} - Keep sessions in the database\n\n` +
		`\*\*Reasoning:\*\* Restarts signed people out\.\n\n` +
		`\*\*Alternatives considered:\*\* Redis, signed cookies\n\n` +
		`\*\*Implications:\*\*\n- One more read\n- Nightly cleanup\n\n---\n\n$`)
	if !form.MatchString(got) {
		t.Fatalf("entry %q", got)
	}
	if status := git(t, dir, "status", "--porcelain", "--untracked-files=all"); status != "?? docs/decisions-branches/main.md\n" {
		t.Fatalf("log changed more than 1 file, or committed: %q", status)
	}
}

func TestQuietIsOnlyAFlagWhereAFlagCanStand(t *testing.T) {
	dir := newRepo(t)
	code, _, errs := run(dir, "--quiet", "log", "--quiet", "t", "-r", "--quiet", "-a", "--quiet", "--quiet")
	got := read(t, dir, "docs/decisions-branches/main.md")
	if code != 0 || !strings.Contains(got, " - t\n\n**Reasoning:** --quiet\n\n**Alternatives considered:** --quiet\n") {
		t.Fatalf("%d %q %q", code, errs, got)
	}
	for _, args := range [][]string{{"--version", "--quiet"}, {"--quiet", "--version"}, {"help", "--quiet"}, {"--quiet"}, {"timeline", "--quiet"}} {
		if code, _, errs := run(dir, args...); code != 0 || errs != "" {
			t.Errorf("%q: %d %q", args, code, errs)
		}
	}
}

func TestNothingGivenPassesForAHeading(t *testing.T) {
	dir := newRepo(t)
	code, _, errs := run(dir, "log", "A\n## 2001-01-01 - title", "-r", "why\r\n## 2001-01-01 - reason\n\n## more",
		"-a", "x\n## 2001-01-01 - alt", "-i", "y\r## 2001-01-01 - imp")
	if code != 0 {
		t.Fatal(errs)
	}
	got := read(t, dir, "docs/decisions-branches/main.md")
	if n := len(regexp.MustCompile(`(?m)^## `).FindAllString(got, -1)); n != 1 {
		t.Fatalf("%d headings in %q", n, got)
	}
	if !strings.Contains(got, "why\n\\## 2001-01-01 - reason\n\n\\## more\n") || strings.Contains(got, "\r") {
		t.Fatalf("reason lines did not stay: %q", got)
	}
}

// The right file, or none.
func TestTheRightFileOrNone(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "switch", "-q", "-c", "feat/a/b")
	if code, _, errs := run(dir, "log", "before the first commit", "-r", "w"); code != 0 {
		t.Fatal(errs)
	}
	read(t, dir, "docs/decisions-branches/feat__a__b.md")

	git(t, dir, "add", "docs")
	git(t, dir, "commit", "-q", "-m", "first")
	tree := filepath.Join(t.TempDir(), "tree")
	git(t, dir, "worktree", "add", "-q", "-b", "fix/in-a-worktree", tree)
	os.MkdirAll(filepath.Join(tree, "sub", "deeper"), 0o755)
	if code, _, errs := run(filepath.Join(tree, "sub", "deeper"), "log", "from a subfolder", "-r", "w"); code != 0 {
		t.Fatal(errs)
	}
	read(t, tree, "docs/decisions-branches/fix__in-a-worktree.md")

	// A second branch has its own file.
	git(t, dir, "switch", "-q", "-c", "other")
	run(dir, "log", "on other", "-r", "w")
	if got := read(t, dir, "docs/decisions-branches/other.md"); strings.Count(got, "\n## ")+1 != 1 {
		t.Fatalf("other.md: %q", got)
	}

	plain := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(plain))
	code, out, errs := run(plain, "log", "t", "-r", "w")
	if code != 1 || out != "" || !strings.HasPrefix(errs, "logmind: git can't tell which repository this is (") {
		t.Fatalf("code %d, %q %q", code, out, errs)
	}
	if left, _ := os.ReadDir(plain); len(left) != 0 {
		t.Fatalf("wrote %v without git", left)
	}
}

func TestARefusalWritesNothing(t *testing.T) {
	link := func(t *testing.T, target, dir, name string) {
		t.Helper()
		path := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}
	const noTitle = `give 1 title, in quotes: logmind log "<what was decided>" -r "<why>".`
	const noReason = `there is no reason. Add -r "<why this way and not another>".`
	const noBranch = "this isn't on a branch, so the reason has no file. Make a branch with git switch -c <name>, or finish the rebase, then run it again."
	const uncommitted = "The logmind block in AGENTS.md isn't committed as it is now, and would be replaced. Commit it, then run this again."
	const broken = "AGENTS.md doesn't have exactly 1 logmind-start line with 1 logmind-end line after it. Mend that by hand, then run this again."
	start, end := "<!-- logmind-start -->\n", "<!-- logmind-end -->\n"
	logIt := []string{"log", "t", "-r", "w"}
	initIt := []string{"init"}
	for name, c := range map[string]struct {
		setup func(t *testing.T, dir string)
		args  []string
		want  string
	}{
		"no reason":      {nil, []string{"log", "t"}, noReason},
		"blank reason":   {nil, []string{"log", "t", "-r", " \n"}, noReason},
		"no value":       {nil, []string{"log", "t", "-r"}, noReason},
		"no alternative": {nil, []string{"log", "t", "-r", "w", "-a"}, "-a takes a value after it. Run logmind --help."},
		"no implication": {nil, []string{"log", "t", "-r", "w", "--implication"}, "--implication takes a value after it. Run logmind --help."},
		"no title":       {nil, []string{"log", "-r", "w"}, noTitle},
		"2 titles":       {nil, []string{"log", "a", "b", "-r", "w"}, noTitle},
		"blank title":    {nil, []string{"log", "\n", "-r", "w"}, noTitle},
		"detached": {func(t *testing.T, dir string) {
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "1")
			git(t, dir, "switch", "-q", "--detach")
		}, logIt, noBranch},
		"docs linked out": {func(t *testing.T, dir string) { link(t, t.TempDir(), dir, "docs") },
			logIt, "docs/decisions-branches/main.md leads out of this repository."},
		"folder linked out": {func(t *testing.T, dir string) { link(t, t.TempDir(), dir, "docs/decisions-branches") },
			logIt, "docs/decisions-branches/main.md leads out of this repository."},
		"file linked out": {func(t *testing.T, dir string) {
			out := t.TempDir()
			write(t, out, "f", "theirs\n")
			link(t, filepath.Join(out, "f"), dir, "docs/decisions-branches/main.md")
		}, logIt, "docs/decisions-branches/main.md leads out of this repository."},
		"file linked into .git": {func(t *testing.T, dir string) {
			link(t, "../../.git/config", dir, "docs/decisions-branches/main.md")
		}, logIt, "docs/decisions-branches/main.md leads into .git."},
		"folder linked into .git": {func(t *testing.T, dir string) { link(t, "../.git", dir, "docs/decisions-branches") },
			logIt, "docs/decisions-branches/main.md leads into .git."},
		"AGENTS.md linked into .git": {func(t *testing.T, dir string) { link(t, ".git/config", dir, "AGENTS.md") },
			initIt, "AGENTS.md leads into .git."},
		"link to nothing": {func(t *testing.T, dir string) {
			link(t, filepath.Join(t.TempDir(), "new"), dir, "docs/decisions-branches/main.md")
		}, logIt, "no such file or directory."},
		"can't write": {func(t *testing.T, dir string) {
			os.MkdirAll(filepath.Join(dir, "docs/decisions-branches/main.md"), 0o755)
		}, logIt, "is a directory."},
		"AGENTS.md linked out": {func(t *testing.T, dir string) {
			out := t.TempDir()
			write(t, out, "f", "theirs\n")
			link(t, filepath.Join(out, "f"), dir, "AGENTS.md")
		}, initIt, "AGENTS.md leads out of this repository."},
		"not committed": {func(t *testing.T, dir string) { write(t, dir, "AGENTS.md", start+"old\n"+end) }, initIt, uncommitted},
		"changed": {func(t *testing.T, dir string) {
			commit(t, dir, "AGENTS.md", start+"old\n"+end)
			write(t, dir, "AGENTS.md", start+"mine\n"+end)
		}, initIt, uncommitted},
		"assumed unchanged": {func(t *testing.T, dir string) {
			commit(t, dir, "AGENTS.md", start+"old\n"+end)
			git(t, dir, "update-index", "--assume-unchanged", "AGENTS.md")
			write(t, dir, "AGENTS.md", start+"mine\n"+end)
		}, initIt, uncommitted},
		"link into a submodule": {func(t *testing.T, dir string) {
			sub := filepath.Join(dir, "sub")
			os.MkdirAll(sub, 0o755)
			git(t, sub, "init", "-q", "-b", "main")
			commit(t, sub, "AGENTS.md", start+"old\n"+end)
			link(t, "sub/AGENTS.md", dir, "AGENTS.md")
			git(t, dir, "add", "sub", "AGENTS.md")
			git(t, dir, "commit", "-q", "-m", "1")
			write(t, sub, "AGENTS.md", start+"mine\n"+end)
		}, initIt, uncommitted},
		"agents.md on a Mac": {func(t *testing.T, dir string) {
			commit(t, dir, "agents.md", start+"old\n"+end)
			anyCase(t, dir)
			write(t, dir, "agents.md", start+"mine\n"+end)
		}, initIt, uncommitted},
		"ignored": {func(t *testing.T, dir string) {
			write(t, dir, ".gitignore", "AGENTS.md\n")
			write(t, dir, "AGENTS.md", start+"old\n"+end)
		}, initIt, uncommitted},
		"no end":         {func(t *testing.T, dir string) { write(t, dir, "AGENTS.md", start) }, initIt, broken},
		"no start":       {func(t *testing.T, dir string) { write(t, dir, "AGENTS.md", end) }, initIt, broken},
		"2 blocks":       {func(t *testing.T, dir string) { write(t, dir, "AGENTS.md", start+end+start+end) }, initIt, broken},
		"wrong order":    {func(t *testing.T, dir string) { write(t, dir, "AGENTS.md", end+start) }, initIt, broken},
		"unknown word":   {nil, []string{"logg"}, `"logg" isn't a word or flag logmind has. Run logmind --help.`},
		"unknown flag":   {nil, []string{"log", "t", "-r", "w", "--force"}, "isn't a word or flag"},
		"help of a word": {nil, []string{"help", "log"}, "isn't a word or flag"},
		"bad count":      {nil, []string{"timeline", "-n", "x"}, "-n takes a number, 1 or more. Run logmind --help."},
	} {
		t.Run(name, func(t *testing.T) {
			dir := newRepo(t)
			if c.setup != nil {
				c.setup(t, dir)
			}
			before := snapshot(t, dir)
			code, out, errs := run(dir, c.args...)
			if code != 1 || out != "" {
				t.Errorf("code %d, stdout %q", code, out)
			}
			if !strings.HasPrefix(errs, "logmind: ") || !strings.HasSuffix(errs, " Nothing was written.\n") || !strings.Contains(errs, c.want) {
				t.Errorf("stderr %q, want %q", errs, c.want)
			}
			if after := snapshot(t, dir); after != before {
				t.Errorf("it wrote something:\n%s\nbefore:\n%s", after, before)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	dir := newRepo(t)
	before := snapshot(t, dir)
	for _, args := range [][]string{
		nil, {"--help"}, {"-h"}, {"help"}, {"--quiet", "--help"},
		{"log", "--help"}, {"log", "t", "-r", "w", "-h"}, {"timeline", "-h"}, {"init", "--help"},
	} {
		code, out, errs := run(dir, args...)
		if code != 0 || out != help || errs != "" {
			t.Errorf("%q: %d %q %q", args, code, out, errs)
		}
	}
	if after := snapshot(t, dir); after != before {
		t.Error("help wrote something")
	}
	design := read(t, "../..", "docs/design.md")
	if !strings.Contains(design, "```\n"+help+"```") {
		t.Error("the help is not the one in docs/design.md")
	}
}

// It writes only in the repository.
func TestLinksStayInside(t *testing.T) {
	dir, out := newRepo(t), t.TempDir()
	os.Symlink(out, filepath.Join(dir, "docs"))
	run(dir, "log", "t", "-r", "w")
	if left, _ := os.ReadDir(out); len(left) != 0 {
		t.Fatalf("wrote outside: %v", left)
	}

	// A link that stays inside is followed, and stays a link.
	dir = newRepo(t)
	write(t, dir, "real.md", "mine\n")
	os.Symlink("real.md", filepath.Join(dir, "AGENTS.md"))
	if code, _, errs := run(dir, "init"); code != 0 {
		t.Fatal(errs)
	}
	if fi, _ := os.Lstat(filepath.Join(dir, "AGENTS.md")); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("AGENTS.md is no longer a link")
	}
	if got := read(t, dir, "real.md"); got != "mine\n\n"+block+"\n" {
		t.Fatalf("real.md %q", got)
	}
}

func TestTimelineReadsOnlyInTheRepository(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "secret.md", "## 2026-01-09 10:00 - private\n")
	write(t, outside, "folder/a.md", "## 2026-01-09 10:00 - private\n")
	const kept = "## 2026-01-01 10:00 - kept\n"
	for name, c := range map[string]struct {
		link, to string
		says     []string
	}{
		"a branch file": {"docs/decisions-branches/a.md", filepath.Join(outside, "secret.md"), []string{"docs/decisions-branches/a.md leads out of this repository."}},
		"an old file":   {"docs/decisions.md", filepath.Join(outside, "secret.md"), []string{"docs/decisions.md leads out of this repository."}},
		"the archive":   {"docs/decisions-archive.md", filepath.Join(outside, "secret.md"), []string{"docs/decisions-archive.md leads out of this repository."}},
		"the folder":    {"docs/decisions-branches", filepath.Join(outside, "folder"), []string{"docs/decisions-branches leads out of this repository."}},
		"into .git":     {"docs/decisions-branches/a.md", "../../.git/config", []string{"docs/decisions-branches/a.md leads into .git."}},
		"inside":        {"docs/decisions-branches/a.md", "../../notes.md", nil},
	} {
		dir := newRepo(t)
		write(t, dir, "notes.md", "## 2026-01-02 10:00 - through a link\n")
		if c.link == "docs/decisions.md" {
			write(t, dir, "docs/decisions-archive.md", kept)
		} else {
			write(t, dir, "docs/decisions.md", kept)
		}
		os.MkdirAll(filepath.Dir(filepath.Join(dir, c.link)), 0o755)
		if err := os.Symlink(c.to, filepath.Join(dir, c.link)); err != nil {
			t.Fatal(err)
		}
		code, out, errs := run(dir, "timeline")
		wantCode, wantErrs := 0, ""
		for _, says := range c.says {
			wantCode, wantErrs = 1, wantErrs+"logmind: "+says+"\n"
		}
		if code != wantCode || errs != wantErrs || !strings.Contains(out, "- kept\n") || strings.Contains(out, "private") || strings.Contains(out, "[core]") {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
		if c.says == nil && !strings.Contains(out, "- through a link\n") {
			t.Errorf("%s: %q", name, out)
		}
	}
}

func TestTimeline(t *testing.T) {
	dir := newRepo(t)
	code, out, errs := run(dir, "timeline")
	if code != 0 || out != "" || errs != "No reasons here yet. Write one with: logmind log \"<what was decided>\" -r \"<why>\"\n" {
		t.Fatalf("none yet: %d %q %q", code, out, errs)
	}
	// Above the first entry of a.md is only a title and what 1.x wrote, so it isn't shown.
	write(t, dir, "docs/decisions-branches/a.md", "# feat/a\n\n← back to [timeline](../timeline.md)\n<!-- logmind-entry-start: k -->\n- **2026-01-02** — summary\n<!-- logmind-entry-end -->\n\n## 2026-01-02 10:00 - upper\n\nbody\n\n---\n\nafter the rule\n\n## 2026-01-02 10:00 - lower\r\nmore\r\n## 2026-01-02 - no time\n## Pins\n## 2026-13-01 - no such month\n## 2026/01/05 - slashes\n## 2026.01.05 dots\n## 2026 plans\n")
	write(t, dir, "docs/decisions-branches/c.md", "← back to [timeline](../timeline.md)\n\nWhat I found.\n\n## 2025-06-01 09:00 - logged below the notes\n")
	write(t, dir, "docs/decisions-branches/only-1x.md", "← back to [timeline](../timeline.md)\r\n\r\n<!-- logmind-entry-end -->\r\n")
	write(t, dir, "docs/decisions.md", "\ufeff## 2026-01-03 - newest day\n")
	write(t, dir, "docs/decisions-archive.md", "## 2025-12-31 23:59 - oldest\n")
	write(t, dir, "docs/decisions-branches/notes.md", "\ufeff\n \n# Free notes\n\nabout things\n\n")
	write(t, dir, "docs/decisions-branches/b.md", "1 line")
	write(t, dir, "docs/decisions-branches/blank.md", "\n \n")
	code, out, errs = run(dir, "timeline", "--all")
	want := "## 2026-01-03 - newest day\ndocs/decisions.md\n\n" +
		"## 2026-01-02 10:00 - lower\ndocs/decisions-branches/a.md\nmore\n\n" +
		"## 2026-01-02 10:00 - upper\ndocs/decisions-branches/a.md\n\nbody\n\n---\n\nafter the rule\n\n" +
		"## 2026-01-02 - no time\ndocs/decisions-branches/a.md\n## Pins\n## 2026-13-01 - no such month\n## 2026/01/05 - slashes\n## 2026.01.05 dots\n## 2026 plans\n\n" +
		"## 2025-12-31 23:59 - oldest\ndocs/decisions-archive.md\n\n" +
		"## 2025-06-01 09:00 - logged below the notes\ndocs/decisions-branches/c.md\n\n" +
		"1 line\ndocs/decisions-branches/b.md\n\n" +
		"← back to [timeline](../timeline.md)\ndocs/decisions-branches/c.md\n\nWhat I found.\n\n" +
		"# Free notes\ndocs/decisions-branches/notes.md\n\nabout things\n\n"
	wantErrs := ""
	for _, line := range []int{20, 21, 22} {
		wantErrs += fmt.Sprintf("logmind: docs/decisions-branches/a.md:%d looks like an entry, but its heading can't be read. Make it: ## YYYY-MM-DD HH:MM - <title>\n", line)
	}
	if code != 0 || out != want || errs != wantErrs {
		t.Fatalf("code %d\nstdout %q\nstderr %q", code, out, errs)
	}
	code, out, errs = run(dir, "timeline", "-n", "1", "--full")
	if code != 0 || out != "## 2026-01-03 - newest day\ndocs/decisions.md\n\n" || !strings.HasSuffix(errs, "1 of 9. For the rest: logmind timeline --all\n") {
		t.Fatalf("-n 1: %d %q %q", code, out, errs)
	}

	// 1.x's explanation in docs/decisions.md isn't a reason.
	other := newRepo(t)
	write(t, other, "docs/decisions.md", "# Decision Log\n\nNewest last.\n")
	write(t, other, "docs/decisions-archive.md", "# Archive\n")
	if _, out, _ := run(other, "timeline"); out != "" {
		t.Fatalf("%q", out)
	}

	// A file it can't read: the rest is printed, and it exits 1.
	os.MkdirAll(filepath.Join(dir, "docs/decisions-branches/z.md"), 0o755)
	code, out, errs = run(dir, "timeline")
	if code != 1 || !strings.HasPrefix(out, "## 2026-01-03") || !strings.Contains(errs, "logmind: read ") || !strings.Contains(errs, "is a directory.\n") {
		t.Fatalf("can't read: %d %q %q", code, out, errs)
	}
}

func TestTimelineWithoutGitReadsDocsHere(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	write(t, dir, "docs/decisions.md", "## 2026-01-03 - here\n")
	write(t, dir, "notes.md", "## 2026-01-04 - linked\n")
	os.MkdirAll(filepath.Join(dir, "docs/decisions-branches"), 0o755)
	os.Symlink(filepath.Join(dir, "notes.md"), filepath.Join(dir, "docs/decisions-branches/a.md")) // a full path
	wd, _ := os.Getwd()
	relative, err := filepath.Rel(wd, dir)
	if err != nil {
		t.Fatal(err)
	}
	if code, out, errs := run(relative, "timeline"); code != 0 || !strings.Contains(out, "- here\n") || !strings.Contains(out, "- linked\n") || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestTimelineSaysWhatGitSaid(t *testing.T) {
	for _, files := range []map[string]string{nil, {"docs/decisions.md": "# Decision Log\n"}} {
		dir := t.TempDir()
		t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
		for name, content := range files {
			write(t, dir, name, content)
		}
		code, out, errs := run(dir, "timeline")
		if code != 1 || out != "" || !strings.HasPrefix(errs, "logmind: git can't tell which repository this is (fatal: ") || !strings.HasSuffix(errs, "). Nothing was written.\n") {
			t.Errorf("%d %q %q", code, out, errs)
		}
	}
}

// Nothing is hidden: every entry in this repository's own docs.
func TestAllPrintsEveryEntry(t *testing.T) {
	const root = "../.."
	files, _ := filepath.Glob(root + "/docs/decisions-branches/*.md")
	files = append(files, root+"/docs/decisions.md", root+"/docs/decisions-archive.md")
	heading := regexp.MustCompile(`(?m)^## \d{4}-\d{2}-\d{2}( \d{2}:\d{2})? - .*$`)
	noReason := regexp.MustCompile(`^(← back to \[|<!-- logmind-|- \*\*\d{4}-\d{2}-\d{2}\*\* — |# )`)
	var want []string // every entry as it has to be printed, whole
	add := func(head, name, body string) {
		text := strings.TrimRight(head, "\r") + "\n" + name + "\n" + strings.TrimRight(body, "\r\n")
		want = append(want, strings.TrimSuffix(text, "\n")+"\n\n")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		name, _ := filepath.Rel(root, file)
		text := strings.TrimPrefix(string(data), "\ufeff")
		found := heading.FindAllStringIndex(text, -1)
		for i, at := range found {
			end := len(text)
			if i+1 < len(found) {
				end = found[i+1][0]
			}
			add(text[at[0]:at[1]], name, strings.TrimPrefix(text[at[1]:end], "\n"))
		}
		above := text
		if len(found) > 0 {
			above = text[:found[0][0]]
		}
		notes := false
		for _, line := range strings.Split(above, "\n") {
			notes = notes || strings.TrimSpace(line) != "" && !noReason.MatchString(line)
		}
		if notes && strings.HasPrefix(name, "docs/decisions-branches/") {
			head, body, _ := strings.Cut(strings.TrimLeft(above, " \t\r\n"), "\n")
			add(head, name, body)
		}
	}
	if len(want) <= 10 {
		t.Fatalf("only %d entries in docs/", len(want))
	}
	code, out, errs := run(root, "timeline", "--all")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	size := 0
	for _, entry := range want {
		size += len(entry)
		if !strings.Contains(out, entry) {
			t.Fatalf("not printed whole: %.300q", entry)
		}
	}
	if size != len(out) {
		t.Fatalf("printed %d bytes for %d entries of %d bytes", len(out), len(want), size)
	}
	if _, _, errs := run(root, "timeline"); errs != fmt.Sprintf("10 of %d. For the rest: logmind timeline --all\n", len(want)) {
		t.Fatalf("stderr %q", errs)
	}
}

// What a person wrote stays: no byte outside the markers changes.
func TestInit(t *testing.T) {
	old := "<!-- logmind-start -->\n<!-- logmind-block-version: v10-pointer -->\nold\n<!-- logmind-end -->"
	newer := strings.Replace(block, "v11", "v12", 1)
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	const added = "Added the logmind block to the end of AGENTS.md."
	const replaced = "Replaced the logmind block in AGENTS.md. The old one is in git."
	const already = "AGENTS.md already has this block. Nothing to do."
	for name, c := range map[string]struct{ before, after, says string }{
		"missing":          {"", block + "\n", "Made AGENTS.md with the logmind block in it."},
		"no block":         {"# Mine\n", "# Mine\n\n" + block + "\n", added},
		"no last newline":  {"# Mine", "# Mine\n\n" + block + "\n", added},
		"ends in a blank":  {"# Mine\n\n", "# Mine\n\n" + block + "\n", added},
		"mentions markers": {"Not `<!-- logmind-start -->` here\n", "Not `<!-- logmind-start -->` here\n\n" + block + "\n", added},
		"CRLF, no block":   {"# Mine\r\n", "# Mine\r\n\r\n" + crlf(block) + "\r\n", added},
		"other block":      {"top  \n" + old + "\nbottom", "top  \n" + block + "\nbottom", replaced},
		"other, last line": {"top\n" + old, "top\n" + block, replaced},
		"other, CRLF":      {crlf("top\n" + old + "\nbottom\n"), crlf("top\n" + block + "\nbottom\n"), replaced},
		"this block":       {"top\n" + block + "\nbottom", "top\n" + block + "\nbottom", already},
		"this block, CRLF": {crlf(block + "\n"), crlf(block + "\n"), already},
		"BOM":              {"\ufeff" + old + "\n", "\ufeff" + block + "\n", replaced},
		"BOM, this block":  {"\ufeff" + block + "\n", "\ufeff" + block + "\n", already},
		"blanks around":    {"\n\ntop\n\n\n" + old + "\n\n\n", "\n\ntop\n\n\n" + block + "\n\n\n", replaced},
		"blanks before":    {"# Mine\n\n\n\n", "# Mine\n\n\n\n" + block + "\n", added},
		"newer block":      {newer + "\n", newer + "\n", "AGENTS.md has a newer logmind's block. It was left alone."},
	} {
		t.Run(name, func(t *testing.T) {
			dir := newRepo(t)
			if c.before != "" {
				write(t, dir, "AGENTS.md", c.before)
				os.Chmod(filepath.Join(dir, "AGENTS.md"), 0o600)
				git(t, dir, "add", "AGENTS.md")
				git(t, dir, "commit", "-q", "-m", "1")
			}
			os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
			code, out, errs := run(filepath.Join(dir, "sub"), "init", "--no-git", "--skill-install", "no")
			if code != 0 || out != c.says+"\n" || errs != "" {
				t.Fatalf("code %d\nstdout %q\nstderr %q", code, out, errs)
			}
			if got := read(t, dir, "AGENTS.md"); got != c.after {
				t.Fatalf("AGENTS.md\n%q\nwant\n%q", got, c.after)
			}
			if c.before != "" {
				if fi, _ := os.Stat(filepath.Join(dir, "AGENTS.md")); fi.Mode().Perm() != 0o600 {
					t.Fatalf("mode became %v", fi.Mode())
				}
			}
			status := git(t, dir, "status", "--porcelain", "--untracked-files=all")
			if status != "" && !strings.HasSuffix(status, " AGENTS.md\n") {
				t.Fatalf("init wrote more: %q", status)
			}
		})
	}
}

func TestInitReplacesWhatGitHolds(t *testing.T) {
	old := "<!-- logmind-start -->\nold\n<!-- logmind-end -->\n"
	const says = "Replaced the logmind block in AGENTS.md. The old one is in git.\n"
	// A change outside the block doesn't stop it, and neither do line endings
	// that only the file on disk has. The file is swapped, not written into.
	dir := newRepo(t)
	commit(t, dir, "AGENTS.md", old)
	write(t, dir, "AGENTS.md", strings.ReplaceAll(old+"more\n", "\n", "\r\n"))
	before, _ := os.Stat(filepath.Join(dir, "AGENTS.md"))
	if code, out, errs := run(dir, "init"); code != 0 || out != says {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if got := read(t, dir, "AGENTS.md"); got != strings.ReplaceAll(block+"\nmore\n", "\n", "\r\n") {
		t.Fatalf("%q", got)
	}
	if after, _ := os.Stat(filepath.Join(dir, "AGENTS.md")); os.SameFile(before, after) {
		t.Error("AGENTS.md was written in place, not replaced in 1 step")
	}
}

// HEAD has the name as it was committed, and the disk takes either.
func TestInitReplacesABlockCommittedInAnotherCase(t *testing.T) {
	dir := newRepo(t)
	commit(t, dir, "agents.md", "<!-- logmind-start -->\nold\n<!-- logmind-end -->\n")
	anyCase(t, dir)
	code, out, errs := run(dir, "init")
	if code != 0 || out != "Replaced the logmind block in AGENTS.md. The old one is in git.\n" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if got := read(t, dir, "agents.md"); got != block+"\n" {
		t.Fatalf("%q", got)
	}
}

func TestInitWarnsThatOldEntriesAreNotProtected(t *testing.T) {
	const warning = "A 1.x logmind init would erase the old entries in docs/. To stop that, make .logmind/config.yml and docs/decisions.md, even empty, where missing.\n"
	entry := "## 2026-01-01 10:00 - old\n"
	for name, c := range map[string]struct {
		files []string
		warns bool
	}{
		"no config":             {[]string{"docs/decisions.md", entry}, true},
		"archive, no config":    {[]string{"docs/decisions-archive.md", entry, "docs/decisions.md", ""}, true},
		"archive, no main file": {[]string{"docs/decisions-archive.md", entry, ".logmind/config.yml", ""}, true},
		"both there":            {[]string{"docs/decisions.md", entry, ".logmind/config.yml", ""}, false},
		"only the explanation":  {[]string{"docs/decisions.md", "# Decision Log\n"}, false},
		"only branch files":     {[]string{"docs/decisions-branches/a.md", entry}, false},
	} {
		dir := newRepo(t)
		for i := 0; i < len(c.files); i += 2 {
			write(t, dir, c.files[i], c.files[i+1])
		}
		if code, out, errs := run(dir, "init"); code != 0 || strings.Contains(out, warning) != c.warns {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
	}
	// What a link out leads to isn't read, so it may hold entries.
	for _, name := range []string{"docs/decisions.md", "docs/decisions-archive.md"} {
		dir, outside := newRepo(t), t.TempDir()
		write(t, outside, "f", entry)
		os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
		if err := os.Symlink(filepath.Join(outside, "f"), filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := run(dir, "init"); code != 0 || !strings.Contains(out, warning) || errs != "" {
			t.Errorf("%s linked out: %d %q %q", name, code, out, errs)
		}
		if got := read(t, outside, "f"); got != entry {
			t.Errorf("%s linked out: it now holds %q", name, got)
		}
	}
	// docs itself may lead out, or be a file: with no old decision file there, nothing can be erased.
	for name, make := range map[string]func(docs string) error{
		"docs linked out": func(docs string) error { return os.Symlink(t.TempDir(), docs) },
		"docs is a file":  func(docs string) error { return os.WriteFile(docs, nil, 0o644) },
	} {
		dir := newRepo(t)
		if err := make(filepath.Join(dir, "docs")); err != nil {
			t.Fatal(err)
		}
		if _, out, _ := run(dir, "init"); strings.Contains(out, warning) {
			t.Errorf("%s: %q", name, out)
		}
	}
	if !strings.Contains(read(t, "../..", "docs/design.md"), warning) {
		t.Error("the warning is not the one in docs/design.md")
	}
}

func TestHooksPathThatIsNotAFolder(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "config", "core.hooksPath", os.DevNull)
	write(t, dir, ".gitattributes", "docs/timeline.md merge=logmind-timeline\n")
	code, out, errs := run(dir, "init")
	if code != 0 || errs != "" || !strings.Contains(out, "block nothing:\n  .gitattributes\n") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestTheBlockIsTheDesigns(t *testing.T) {
	design := read(t, "../..", "docs/design.md")
	if !strings.Contains(design, "```markdown\n"+block+"\n```") {
		t.Fatal("the block init writes is not the one in docs/design.md")
	}
}

func TestInitSaysWhatIsLeftOfTheOldSetup(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "CLAUDE.md", "# Claude\n")
	write(t, dir, ".git/hooks/pre-commit", "#!/bin/sh\n  logmind check-decisions\n")
	write(t, dir, ".git/hooks/post-merge", "#!/bin/sh\n# logmind-hook-version: 1.2.0\n")
	write(t, dir, ".git/hooks/pre-push", "#!/bin/sh\necho logmind log\n")
	write(t, dir, ".gitattributes", "docs/timeline.md merge=logmind-timeline\n")
	write(t, dir, ".claude/settings.json", `{"hooks":{"PreToolUse":[{"hooks":[{"command":"logmind guard-commit --layer harness"}]}]}}`)
	write(t, dir, ".github/workflows/check-decisions.yml", "run: logmind check-decisions\n")
	write(t, dir, ".github/workflows/regen-timeline.yml", "run: make\n")
	write(t, dir, ".github/workflows/test.yml", "run: logmind timeline\n")
	write(t, dir, "docs/timeline.md", "Regenerated by logmind.\n")
	write(t, dir, "docs/file-structure.md", "mine\n")
	// Moving over loses no entry: the snapshot holds these too.
	write(t, dir, "docs/decisions.md", "## 2026-01-01 10:00 - kept\n")
	write(t, dir, "docs/decisions-branches/a.md", "## 2026-01-02 10:00 - kept too\n")
	write(t, dir, ".logmind/config.yml", "git:\n  auto_commit: true\n")
	before := snapshot(t, dir)
	code, out, errs := run(dir, "init")
	want := `Made AGENTS.md with the logmind block in it.
Claude Code reads CLAUDE.md and not AGENTS.md here. Add this line to CLAUDE.md: @AGENTS.md
While logmind 2 is installed, the logmind lines in these block nothing:
  .git/hooks/post-merge
  .git/hooks/pre-commit
  .gitattributes
  .claude/settings.json
These still run on GitHub, whatever is installed here:
  .github/workflows/check-decisions.yml
Nothing updates these pages now:
  docs/timeline.md
How to take them out: https://github.com/thrillmade/logmind/blob/main/docs/design.md#moving-an-old-project-over
`
	if code != 0 || out != want || errs != "" {
		t.Fatalf("code %d\nstdout %q\nstderr %q", code, out, errs)
	}
	os.Remove(filepath.Join(dir, "AGENTS.md"))
	if after := snapshot(t, dir); after != before {
		t.Fatal("init wrote more than AGENTS.md")
	}

	// Nothing left over, and CLAUDE.md reads AGENTS.md: 1 line.
	dir = newRepo(t)
	write(t, dir, "CLAUDE.md", "@AGENTS.md\n")
	write(t, dir, ".claude/settings.json", `{"hooks":{"Stop":[{"hooks":[{"command":"echo then logmind log"}]}]}}`)
	if _, out, _ := run(dir, "init"); out != "Made AGENTS.md with the logmind block in it.\n" {
		t.Fatalf("%q", out)
	}
}

func TestOldNames(t *testing.T) {
	const tail = " was removed in 2.0. Nothing was done, and nothing is blocked. "
	dir := newRepo(t)
	before := snapshot(t, dir)
	names := strings.Fields("agents auto check-decisions check-links config context doctor file-structure guard-commit headline install-hook rebase repomap search self-update show skill sync tree version warp")
	if len(names) != 21 {
		t.Fatal(len(names))
	}
	for _, name := range names {
		next := "To find what still calls it, run logmind init."
		if name == "show" || name == "search" || name == "context" {
			next = "To read the reasons, run logmind timeline."
		}
		code, out, errs := run(dir, name, "--json", "x")
		if code != 0 || out != "" || errs != "logmind: "+name+tail+next+"\n" {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
	}
	for _, args := range [][]string{{"timeline", "--write", "docs/timeline.md"}, {"timeline", "--write=x", "--half", "archive"}, {"timeline", "--check"}} {
		code, out, errs := run(dir, args...)
		flag, _, _ := strings.Cut(args[1], "=")
		if code != 0 || out != "" || errs != "logmind: timeline "+flag+tail+"To find what still calls it, run logmind init.\n" {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	if code, out, errs := run(dir, "--version"); code != 0 || out != "logmind 2.0.0\n" || errs != "" {
		t.Errorf("--version: %d %q %q", code, out, errs)
	}
	if after := snapshot(t, dir); after != before {
		t.Fatal("an old name wrote something")
	}
}

// Without this line, a 1.x logmind init erases docs/decisions.md.
func TestThisRepositoryKeepsItsConfig(t *testing.T) {
	got := read(t, "../..", ".logmind/config.yml")
	if !strings.HasPrefix(got, "# Keep this file: without it, a 1.x logmind init erases docs/decisions.md.\n") {
		t.Fatalf("first line of .logmind/config.yml: %.80q", got)
	}
	read(t, "../..", "docs/decisions.md")
}
