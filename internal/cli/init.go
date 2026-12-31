package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/thrillmade/logmind/v2/internal/atomicio"
	"github.com/thrillmade/logmind/v2/internal/decisions"
	"github.com/thrillmade/logmind/v2/internal/gitcli"
)

const (
	blockStart   = "<!-- logmind-start -->"
	blockEnd     = "<!-- logmind-end -->"
	blockVersion = 11
)

// block is what init puts in AGENTS.md. docs/design.md shows the same text.
const block = blockStart + `
<!-- logmind-block-version: v11 -->
## Why it is this way

Before you change how something works, read why it is that way: ` + "`logmind timeline`" + `

When you choose one way over another, write down why, before you commit:
` + "`logmind log \"<what was decided>\" -r \"<why this way and not another>\"`" + `

It only adds to this branch's file in ` + "`docs/decisions-branches/`" + `. Commit that file with the change.
When to write one, and how to write it by hand: ` + docURL + `decision-format.md
` + blockEnd

var (
	markerLine  = regexp.MustCompile(`(?m)^\x{FEFF}?[ \t]*(` + blockStart + `|` + blockEnd + `)[ \t\r]*$`)
	versionLine = regexp.MustCompile(`<!-- logmind-block-version: v(\d+)`)
	oldHook     = regexp.MustCompile(`logmind-hook-version|(?m)^\s*logmind check-decisions`)
	oldGuard    = regexp.MustCompile(`"command"\s*:\s*"logmind guard-commit`)
)

func runInit(dir string, stdout, stderr io.Writer) int {
	root, err := gitcli.TopLevel(dir)
	if err != nil {
		return noGit(stderr, err)
	}
	said, err := putBlock(root)
	if err != nil {
		return refuse(stderr, err.Error()+".")
	}
	fmt.Fprintln(stdout, said)
	if err := leftOver(root, stdout); err != nil {
		fmt.Fprintf(stderr, "logmind: %v.\n", err)
		return 1
	}
	return 0
}

// putBlock changes no byte of AGENTS.md outside the markers.
func putBlock(root string) (said string, err error) {
	path, err := decisions.Inside(root, "AGENTS.md")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "Made AGENTS.md with the logmind block in it.", atomicio.WriteFile(path, []byte(block+"\n"))
	}
	if err != nil {
		return "", err
	}
	old, eol := string(data), "\n"
	if strings.Contains(old, "\r\n") {
		eol = "\r\n"
	}
	ours := strings.ReplaceAll(block, "\n", eol)

	// Where each marker itself starts and ends: a BOM and indents stay outside.
	markers := markerLine.FindAllStringSubmatchIndex(old, -1)
	if len(markers) == 0 {
		if old != "" {
			if !strings.HasSuffix(old, "\n") {
				old += eol
			}
			if !strings.HasSuffix(old, eol+eol) {
				old += eol
			}
		}
		return "Added the logmind block to the end of AGENTS.md.", atomicio.WriteFile(path, []byte(old+ours+eol))
	}
	if len(markers) != 2 || old[markers[0][2]:markers[0][3]] != blockStart || old[markers[1][2]:markers[1][3]] != blockEnd {
		return "", errors.New("AGENTS.md doesn't have exactly 1 logmind-start line with 1 logmind-end line after it. Mend that by hand, then run this again")
	}
	start, end := markers[0][2], markers[1][3]
	current := old[start:end]
	lf := func(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }
	if lf(current) == block {
		return "AGENTS.md already has this block. Nothing to do.", nil
	}
	if m := versionLine.FindStringSubmatch(current); m != nil {
		if n, _ := strconv.Atoi(m[1]); n > blockVersion {
			return "AGENTS.md has a newer logmind's block. It was left alone.", nil
		}
	}
	// The old block is only in git if HEAD holds it.
	if head, err := gitcli.Committed(path); err != nil || !strings.Contains(lf(head), lf(current)) {
		return "", errors.New("The logmind block in AGENTS.md isn't committed as it is now, and would be replaced. Commit it, then run this again")
	}
	return "Replaced the logmind block in AGENTS.md. The old one is in git.",
		atomicio.WriteFile(path, []byte(old[:start]+ours+old[end:]))
}

// leftOver says what of a 1.x setup is still here. It only reads.
func leftOver(root string, stdout io.Writer) (failed error) {
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			failed = err
		}
		return string(data)
	}
	here := func(name string) string { return read(filepath.Join(root, name)) }

	claude, err := os.Stat(filepath.Join(root, "CLAUDE.md"))
	agents, _ := os.Stat(filepath.Join(root, "AGENTS.md"))
	if err == nil && !os.SameFile(claude, agents) && !strings.Contains(here("CLAUDE.md"), "@AGENTS.md") {
		fmt.Fprintln(stdout, "Claude Code reads CLAUDE.md and not AGENTS.md here. Add this line to CLAUDE.md: @AGENTS.md")
	}

	// Without both of these, a 1.x init writes over the old decision files.
	entries, _, _ := decisions.Read(root)
	old := slices.ContainsFunc(entries, func(e decisions.Entry) bool { return !strings.HasPrefix(e.Path, "docs/decisions-branches/") })
	// Read won't follow a link out or into .git, so what is there may be old entries.
	for _, name := range []string{"docs/decisions.md", "docs/decisions-archive.md"} {
		_, err := os.Stat(filepath.Join(root, name))
		if _, out := decisions.Inside(root, name); err == nil && out != nil {
			old = true
		}
	}
	for _, name := range []string{".logmind/config.yml", "docs/decisions.md"} {
		if _, err := os.Stat(filepath.Join(root, name)); old && errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(stdout, "A 1.x logmind init would erase the old entries in docs/. To stop that, make .logmind/config.yml and docs/decisions.md, even empty, where missing.")
			break
		}
	}

	// with is those of the files that hold the text.
	with := func(text string, names ...string) (found []string) {
		for _, name := range names {
			if strings.Contains(here(name), text) {
				found = append(found, name)
			}
		}
		return found
	}

	var idle []string
	hooks, err := gitcli.HooksDir(root)
	if err != nil {
		return err
	}
	// A hooks path that isn't a folder, such as /dev/null, holds no hooks.
	var files []fs.DirEntry
	if info, err := os.Stat(hooks); err == nil && info.IsDir() {
		if files, err = os.ReadDir(hooks); err != nil {
			failed = err
		}
	}
	for _, file := range files {
		path := filepath.Join(hooks, file.Name())
		if !file.IsDir() && oldHook.MatchString(read(path)) {
			if short, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(short) {
				path = short
			}
			idle = append(idle, filepath.ToSlash(path))
		}
	}
	idle = append(idle, with("merge=logmind-", ".gitattributes")...)
	if oldGuard.MatchString(here(".claude/settings.json")) {
		idle = append(idle, ".claude/settings.json")
	}
	run := with("logmind", ".github/workflows/check-decisions.yml", ".github/workflows/check-doc-links.yml",
		".github/workflows/logmind-self-update.yml", ".github/workflows/regen-timeline.yml")
	pages := with("logmind", "docs/timeline.md", "docs/timeline-archive.md", "docs/file-structure.md")
	say := func(says string, files []string) {
		if len(files) > 0 {
			fmt.Fprintf(stdout, "%s\n  %s\n", says, strings.Join(files, "\n  "))
		}
	}
	say("While logmind 2 is installed, the logmind lines in these block nothing:", idle)
	say("These still run on GitHub, whatever is installed here:", run)
	say("Nothing updates these pages now:", pages)
	if len(idle)+len(run)+len(pages) > 0 {
		fmt.Fprintf(stdout, "How to take them out: %sdesign.md#moving-an-old-project-over\n", docURL)
	}
	return failed
}
