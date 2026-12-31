package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

var binary string

// TestMain builds logmind, puts it first on PATH for the hooks, and keeps git
// away from this machine's settings.
func TestMain(m *testing.M) {
	temp, err := os.MkdirTemp("", "logmind-bin")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(temp, "logmind")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "XDG_CONFIG_HOME"} {
		os.Unsetenv(name)
	}
	for name, value := range map[string]string{
		"HOME": temp, "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.com",
		"PATH": temp + string(os.PathListSeparator) + os.Getenv("PATH"),
	} {
		os.Setenv(name, value)
	}
	code := m.Run()
	os.RemoveAll(temp)
	os.Exit(code)
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func must(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	out, err := command(dir, name, args...)
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return out
}

func write(t *testing.T, dir, name, content string, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Old setups never block. testdata holds the hooks, merge drivers, and
// .gitattributes that 1.2.0's init and install-hook wrote.
func TestOldSetupsNeverBlock(t *testing.T) {
	dir := t.TempDir()
	must(t, dir, "git", "init", "-q", "-b", "main")
	for _, hook := range []string{"pre-commit", "commit-msg", "post-merge", "post-rewrite"} {
		write(t, dir, ".git/hooks/"+hook, fixture(t, hook), 0o755)
	}
	for _, line := range strings.Split(strings.TrimSpace(fixture(t, "merge-drivers")), "\n") {
		key, value, _ := strings.Cut(line, " ")
		must(t, dir, "git", "config", key, value)
	}
	write(t, dir, ".gitattributes", fixture(t, "gitattributes"), 0o644)
	write(t, dir, ".logmind/config.yml", "git:\n  auto_commit: true\n", 0o644)
	commit := func(page string) {
		t.Helper()
		write(t, dir, "docs/timeline.md", page+"\n", 0o644)
		must(t, dir, "git", "add", ".")
		must(t, dir, "git", "commit", "-q", "-m", page)
	}
	commit("first")
	write(t, dir, "amended", "x", 0o644)
	must(t, dir, "git", "add", "amended")
	must(t, dir, "git", "commit", "-q", "--amend", "--no-edit")
	must(t, dir, "git", "switch", "-q", "-c", "side")
	commit("theirs")
	must(t, dir, "git", "switch", "-q", "main")
	commit("ours")
	must(t, dir, "git", "merge", "--no-edit", "side")
	if status := must(t, dir, "git", "status", "--porcelain"); status != "" {
		t.Fatalf("left behind: %q", status)
	}
}

// 2 at once both land.
func TestSixtyLogsAtOnce(t *testing.T) {
	dir := t.TempDir()
	must(t, dir, "git", "init", "-q", "-b", "main")
	reason := strings.Repeat("a long reason ", 500) + "ends"
	var wg sync.WaitGroup
	for range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if out, err := command(dir, binary, "log", "one of 60", "-r", reason); err != nil {
				t.Error(err, out)
			}
		}()
	}
	wg.Wait()
	data, err := os.ReadFile(filepath.Join(dir, "docs/decisions-branches/main.md"))
	if err != nil {
		t.Fatal(err)
	}
	whole := regexp.MustCompile(`## [0-9-]{10} [0-9:]{5} - one of 60\n\n\*\*Reasoning:\*\* ` + reason + `\n\n---\n\n`)
	// A log that reads another's half-written entry adds blank lines.
	if n := len(whole.FindAll(data, -1)); n != 60 || len(bytes.TrimSpace(whole.ReplaceAll(data, nil))) != 0 {
		t.Fatalf("%d whole entries of 60", n)
	}
}

// A write cut short leaves part of an entry, and says so. The shell's file size
// limit stops the write partway, as a full disk would.
func TestAWriteCutShortSaysWhatIsLeft(t *testing.T) {
	dir := t.TempDir()
	must(t, dir, "git", "init", "-q", "-b", "main")
	reason := strings.Repeat("a long reason ", 500)
	out, err := command(dir, "sh", "-c", `ulimit -f 1; exec "$0" log "cut short" -r "$1"`, binary, reason)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("want exit 1: %v %s", err, out)
	}
	const tail = "file too large. Part of the entry is at the end of docs/decisions-branches/main.md. Take it out.\n"
	if !strings.HasPrefix(out, "logmind: ") || !strings.HasSuffix(out, tail) {
		t.Fatalf("it said %q", out)
	}
	left, err := os.ReadFile(filepath.Join(dir, "docs/decisions-branches/main.md"))
	if err != nil || len(left) == 0 || len(left) >= len(reason) {
		t.Fatalf("%d bytes left, %v", len(left), err)
	}
}

// go install finds 2.0 only at a path that ends in /v2, and a release sets the
// version with the flag .goreleaser.yaml gives.
func TestAReleaseReportsItsVersion(t *testing.T) {
	module := must(t, "../..", "go", "list", "-m")
	if !strings.HasSuffix(module, "/v2\n") {
		t.Errorf("module path %q", module)
	}
	data, err := os.ReadFile("../../.goreleaser.yaml")
	if err != nil {
		t.Fatal(err)
	}
	flag := regexp.MustCompile(`-X '([^']+)=\{\{\.Version\}\}'`).FindSubmatch(data)
	if flag == nil {
		t.Fatal("no -X flag in .goreleaser.yaml")
	}
	built := filepath.Join(t.TempDir(), "logmind")
	must(t, ".", "go", "build", "-ldflags", "-X "+string(flag[1])+"=9.8.7", "-o", built, ".")
	if out := must(t, ".", built, "--version"); out != "logmind 9.8.7\n" {
		t.Fatalf("%q", out)
	}
}

// The docs promise only what it does: every command they show runs. README.md
// and skill/SKILL.md join this list when they are rewritten.
func TestEveryCommandInTheDocsRuns(t *testing.T) {
	docs := []string{
		"AGENTS.md", "CLAUDE.md", ".cursorrules", "CONTRIBUTING.md", "SECURITY.md",
		".github/PULL_REQUEST_TEMPLATE.md", ".github/ISSUE_TEMPLATE/bug_report.md",
		"docs/decision-format.md", "docs/design.md", "docs/install.md", "docs/orchestrator-app.md",
	}
	ran := 0
	for _, doc := range docs {
		data, err := os.ReadFile(filepath.Join("../..", doc))
		if err != nil {
			t.Fatal(err)
		}
		for _, args := range commands(string(data)) {
			// "logmind log" alone names the command.
			if len(args) == 1 && args[0] == "log" {
				continue
			}
			dir := t.TempDir()
			must(t, dir, "git", "init", "-q", "-b", "main")
			out, err := command(dir, binary, args...)
			// The design has to name what was removed.
			if err != nil || (doc != "docs/design.md" && strings.Contains(out, "was removed in 2.0")) {
				t.Errorf("%s shows logmind %q: %v %s", doc, args, err, out)
			}
			ran++
		}
	}
	if ran < 10 {
		t.Fatalf("found only %d commands", ran)
	}
}

var (
	inCode  = regexp.MustCompile("`(?:\\./bin/)?logmind ([^`]+)`")
	onALine = regexp.MustCompile(`(?m)^\s*(?:- run: |\$ )?(?:\./bin/)?logmind ([^` + "`" + `\n]+)$`)
	fence   = regexp.MustCompile("(?ms)^\\s*```[a-z]*\n(.*?)^\\s*```")
	word    = regexp.MustCompile(`"[^"]*"|#.*|[^\s"#]+`)
)

// commands lists the arguments of every logmind command a page shows, in code
// spans and code blocks.
func commands(page string) (all [][]string) {
	var found [][]string
	for _, block := range fence.FindAllStringSubmatch(page, -1) {
		found = append(found, onALine.FindAllStringSubmatch(strings.ReplaceAll(block[1], "\\\n", " "), -1)...)
	}
	found = append(found, inCode.FindAllStringSubmatch(fence.ReplaceAllString(page, ""), -1)...)
	for _, match := range found {
		text := strings.NewReplacer("]...", "", "[", "", "]", "", "<count>", "1").Replace(match[1])
		var args []string
		for _, w := range word.FindAllString(text, -1) {
			if !strings.HasPrefix(w, "#") {
				args = append(args, strings.Trim(w, `"`))
			}
		}
		// "logmind 2.0.0" is what it prints, not a command.
		if len(args) > 0 && (args[0][0] < '0' || args[0][0] > '9') {
			all = append(all, args)
		}
	}
	return all
}
