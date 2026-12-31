// Package gitcli asks git the few things logmind needs to know.
package gitcli

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

func output(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", errors.New(strings.Join(strings.Fields(string(exit.Stderr)), " "))
	}
	return strings.TrimSuffix(string(out), "\n"), err
}

// TopLevel is the root of the work tree at dir. The error says what git said.
func TopLevel(dir string) (string, error) {
	return output(dir, "rev-parse", "--show-toplevel")
}

// Branch is the branch HEAD is on, also before the first commit. It is empty
// when HEAD is detached, as it is during a rebase.
func Branch(root string) string {
	ref, _ := output(root, "symbolic-ref", "--quiet", "HEAD")
	return strings.TrimPrefix(ref, "refs/heads/")
}

// Committed is what HEAD holds of the file at path. It is asked from the file's
// folder, so a file in a submodule is looked up there.
func Committed(path string) (string, error) {
	return output(filepath.Dir(path), "cat-file", "blob", "HEAD:./"+filepath.Base(path))
}

// HooksDir is the folder git runs hooks from.
func HooksDir(root string) (string, error) {
	dir, err := output(root, "rev-parse", "--git-path", "hooks")
	if err != nil || filepath.IsAbs(dir) {
		return dir, err
	}
	return filepath.Join(root, dir), nil
}
