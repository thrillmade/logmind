// Package decisions writes and reads entries in the form that
// docs/decision-format.md gives.
package decisions

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Entry is one decision as it sits in its file.
type Entry struct {
	Path    string // from the repository root, with forward slashes
	Heading string
	Body    string // everything up to the next heading

	when string // the date and time, which sort as text
	line int
}

var (
	heading   = regexp.MustCompile(`^## (\d{4}-\d{2}-\d{2})(?: (\d{2}:\d{2}))? - .`)
	mistyped  = regexp.MustCompile(`^## \d{4}[-/.]`)
	noReason  = regexp.MustCompile(`^(← back to \[|<!-- logmind-|- \*\*\d{4}-\d{2}-\d{2}\*\* — |# )`)
	oneLine   = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")
	lineFeeds = strings.NewReplacer("\r\n", "\n", "\r", "\n")
)

// Line makes text safe to put on 1 line of an entry.
func Line(text string) string { return strings.TrimSpace(oneLine.Replace(text)) }

// Format is the text of one entry. Nothing in it can pass for a second heading.
func Format(now time.Time, title, reason string, alternatives, implications []string) string {
	lines := strings.Split(strings.TrimSpace(lineFeeds.Replace(reason)), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			lines[i] = `\` + line
		}
	}
	text := "## " + now.Format("2006-01-02 15:04") + " - " + Line(title) + "\n\n" +
		"**Reasoning:** " + strings.Join(lines, "\n") + "\n\n"
	if alternatives = oneEach(alternatives); len(alternatives) > 0 {
		text += "**Alternatives considered:** " + strings.Join(alternatives, ", ") + "\n\n"
	}
	if implications = oneEach(implications); len(implications) > 0 {
		text += "**Implications:**\n- " + strings.Join(implications, "\n- ") + "\n\n"
	}
	return text + "---\n\n"
}

// oneEach puts each value on 1 line and drops the empty ones.
func oneEach(values []string) (kept []string) {
	for _, value := range values {
		if value = Line(value); value != "" {
			kept = append(kept, value)
		}
	}
	return kept
}

// Inside follows the links on the way to root/name and returns the file they
// lead to, which may not exist yet. It fails if that is outside root or in .git.
func Inside(root, name string) (string, error) {
	root, err := filepath.Abs(root) // a link can lead to a full path
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path := root
	for _, part := range strings.Split(name, "/") {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode()&fs.ModeSymlink == 0 {
			continue
		}
		if err != nil {
			return "", err
		}
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return "", err
		}
		to, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(to) {
			return "", fmt.Errorf("%s leads out of this repository", name)
		}
		if slices.ContainsFunc(strings.Split(to, string(filepath.Separator)), isGit) {
			return "", fmt.Errorf("%s leads into .git", name)
		}
	}
	return path, nil
}

func isGit(part string) bool { return strings.EqualFold(part, ".git") }

// Read returns every entry under root/docs, newest first, and as path:line each
// mistyped heading. A file it can't read is an error; the rest are read.
func Read(root string) (entries []Entry, bad []string, errs []error) {
	paths := []string{"docs/decisions-archive.md", "docs/decisions.md"}
	// Nothing there is not a failure.
	failed := func(err error) {
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	var files []fs.DirEntry
	folder, err := Inside(root, "docs/decisions-branches")
	if err == nil {
		files, err = os.ReadDir(folder)
	}
	failed(err)
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".md") {
			paths = append(paths, "docs/decisions-branches/"+file.Name())
		}
	}
	for _, path := range paths {
		var data []byte
		file, err := Inside(root, path)
		if err == nil {
			data, err = os.ReadFile(file)
		}
		failed(err)
		first := len(entries) // this file's entries start here
		content := strings.TrimPrefix(string(data), "\ufeff")
		above := 0 // how much of the file is above its first entry
		for i, line := range strings.SplitAfter(content, "\n") {
			text := strings.TrimRight(line, "\r\n")
			if m := heading.FindStringSubmatch(text); m != nil && valid(m[1]+" "+cmp.Or(m[2], "00:00")) {
				entries = append(entries, Entry{Path: path, Heading: text, when: m[1] + " " + m[2], line: i})
				continue
			}
			if mistyped.MatchString(text) {
				bad = append(bad, path+":"+strconv.Itoa(i+1))
			}
			if len(entries) > first {
				entries[len(entries)-1].Body += line
			} else {
				above += len(line)
			}
		}
		// In a branch file, notes above the first entry are 1 entry with no date.
		// 1.x left a few lines of explanation in the other 2 files.
		notes := content[:above]
		if strings.HasPrefix(path, "docs/decisions-branches/") && slices.ContainsFunc(strings.Split(notes, "\n"), written) {
			head, body, _ := strings.Cut(strings.TrimLeft(notes, " \t\r\n"), "\n")
			entries = append(entries, Entry{Path: path, Heading: strings.TrimRight(head, "\r"), Body: body})
		}
	}
	// No date sorts last, and no time sorts last in its day. With equal times
	// in 1 file, the lower entry is newer.
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(b.when, a.when), cmp.Compare(a.Path, b.Path), cmp.Compare(b.line, a.line))
	})
	return entries, bad, errs
}

func valid(when string) bool {
	_, err := time.Parse("2006-01-02 15:04", when)
	return err == nil
}

// written reports whether the line can be part of a reason: it isn't blank, a
// title, or 1 of the lines 1.x wrote.
func written(line string) bool {
	return strings.TrimSpace(line) != "" && !noReason.MatchString(line)
}
