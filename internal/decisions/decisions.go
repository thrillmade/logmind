// Package decisions writes and reads entries in the form that
// docs/decision-format.md gives.
package decisions

import (
	"cmp"
	"errors"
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
	files, err := os.ReadDir(filepath.Join(root, "docs", "decisions-branches"))
	failed(err)
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".md") {
			paths = append(paths, "docs/decisions-branches/"+file.Name())
		}
	}
	for _, path := range paths {
		data, err := os.ReadFile(filepath.Join(root, path))
		failed(err)
		first := len(entries) // this file's entries start here
		content := strings.TrimPrefix(string(data), "\ufeff")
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
			}
		}
		// A branch file of free-form notes is 1 entry with no date. 1.x left a
		// few lines of explanation in the other 2, which aren't a reason.
		if len(entries) == first && strings.HasPrefix(path, "docs/decisions-branches/") {
			if text := strings.TrimLeft(content, " \t\r\n"); text != "" {
				head, body, _ := strings.Cut(text, "\n")
				entries = append(entries, Entry{Path: path, Heading: strings.TrimRight(head, "\r"), Body: body})
			}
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
