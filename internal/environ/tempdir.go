package environ

import (
	"os"
	"path/filepath"
)

// MkdirTemp is os.MkdirTemp under the TMPDIR env names (the process's
// when env is nil or names none), so a command's temporary directory sits
// where the operator who started it said (BUG-049).
func MkdirTemp(env []string, pattern string) (string, error) {
	return os.MkdirTemp(Get(env, "TMPDIR"), pattern)
}

// RemoveAll removes dir and everything under it, read-only directories
// included (Go's module cache makes its directories 0555), which
// os.RemoveAll alone cannot empty.
func RemoveAll(dir string) {
	if os.RemoveAll(dir) == nil {
		return
	}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
	_ = os.RemoveAll(dir)
}
