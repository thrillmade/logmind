package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thrillmade/logmind/v2/internal/decisions"
	"github.com/thrillmade/logmind/v2/internal/gitcli"
)

func runLog(dir string, a arguments, stdout, stderr io.Writer) int {
	if len(a.words) != 1 || decisions.Line(a.words[0]) == "" {
		return refuse(stderr, "give 1 title, in quotes: "+usage+".")
	}
	reasons := a.flags["-r"]
	if len(reasons) == 0 || strings.TrimSpace(reasons[len(reasons)-1]) == "" {
		return refuse(stderr, `there is no reason. Add -r "<why this way and not another>".`)
	}
	root, err := gitcli.TopLevel(dir)
	if err != nil {
		return noGit(stderr, err)
	}
	branch := gitcli.Branch(root)
	if branch == "" {
		return refuse(stderr, "this isn't on a branch, so the reason has no file. Make a branch with git switch -c <name>, or finish the rebase, then run it again.")
	}
	name := "docs/decisions-branches/" + strings.ReplaceAll(branch, "/", "__") + ".md"
	path, err := decisions.Inside(root, name)
	if err != nil {
		return refuse(stderr, err.Error()+".")
	}
	entry := decisions.Format(time.Now(), a.words[0], reasons[len(reasons)-1],
		a.flags["-a"], a.flags["-i"])
	switch wrote, err := appendEntry(path, entry); {
	case wrote > 0: // not cut back: another log may have appended after it
		fmt.Fprintf(stderr, "logmind: %v. Part of the entry is at the end of %s. Take it out.\n", err, name)
		return 1
	case err != nil:
		return refuse(stderr, err.Error()+".")
	}
	fmt.Fprintf(stdout, "Wrote the reason to %s. Commit that file with the change.\n", name)
	return 0
}

// appendEntry appends with 1 write, so 2 at once both land. wrote is how much
// of the entry reached the file.
func appendEntry(path, entry string) (wrote int, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	// A heading has to start its own line.
	if old, err := os.ReadFile(path); err == nil && len(old) > 0 && !bytes.HasSuffix(old, []byte("\n")) {
		entry = "\n\n" + entry
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if wrote, err = f.WriteString(entry); err != nil {
		return wrote, err
	}
	return 0, f.Close()
}
