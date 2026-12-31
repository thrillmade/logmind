// Package atomicio replaces a file in one step, so a crash leaves the old
// bytes or the new ones.
package atomicio

import (
	"fmt"
	"os"
)

// WriteFile writes data beside path and renames it over path. A file already
// there keeps its mode. A link at path is replaced, not followed.
func WriteFile(path string, data []byte) (err error) {
	temp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	f, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(temp)
		}
	}()
	if old, err := os.Stat(path); err == nil {
		if err := f.Chmod(old.Mode().Perm()); err != nil {
			return err
		}
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
