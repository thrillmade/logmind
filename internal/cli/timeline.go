package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/thrillmade/logmind/v2/internal/decisions"
	"github.com/thrillmade/logmind/v2/internal/gitcli"
)

func runTimeline(dir string, a arguments, stdout, stderr io.Writer) int {
	count := 10
	for _, value := range a.flags["-n"] {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			return refuse(stderr, "-n takes a number, 1 or more. Run logmind --help.")
		}
		count = n
	}
	root, gitErr := gitcli.TopLevel(dir)
	if gitErr != nil {
		root = dir
	}
	entries, bad, errs := decisions.Read(root)
	code := min(len(errs), 1)
	for _, err := range errs {
		fmt.Fprintf(stderr, "logmind: %v.\n", err)
	}
	for _, b := range bad {
		fmt.Fprintf(stderr, "logmind: %s looks like an entry, but its heading can't be read. Make it: ## YYYY-MM-DD HH:MM - <title>\n", b)
	}
	if len(entries) == 0 && code == 0 {
		if gitErr != nil {
			return noGit(stderr, gitErr)
		}
		fmt.Fprintf(stderr, "No reasons here yet. Write one with: %s\n", usage)
	}
	if _, all := a.flags["--all"]; all || count > len(entries) {
		count = len(entries)
	}
	for _, e := range entries[:count] {
		text := e.Heading + "\n" + e.Path + "\n" + strings.TrimRight(e.Body, "\r\n")
		fmt.Fprintf(stdout, "%s\n\n", strings.TrimSuffix(text, "\n"))
	}
	if count < len(entries) {
		fmt.Fprintf(stderr, "%d of %d. For the rest: logmind timeline --all\n", count, len(entries))
	}
	return code
}
