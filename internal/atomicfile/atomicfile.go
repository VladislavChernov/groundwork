// Package atomicfile writes files by replacing them with a temporary sibling.
package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFile writes data to a temporary file in the target directory, syncs
// and closes it, then renames it over path. On any failure the temporary file
// is removed and the original target is left unchanged.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if path == "" {
		return errors.New("atomicfile: empty path")
	}

	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".groundwork-tmp-*")
	if err != nil {
		return fmt.Errorf("atomicfile: create temp file for %q: %w", path, err)
	}
	tempName := temp.Name()
	closed := false
	renamed := false
	defer func() {
		if !closed {
			_ = temp.Close()
		}
		if !renamed {
			_ = os.Remove(tempName)
		}
	}()

	if _, err := temp.Write(data); err != nil {
		return fmt.Errorf("atomicfile: write temp file for %q: %w", path, err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("atomicfile: sync temp file for %q: %w", path, err)
	}
	if err := temp.Chmod(perm); err != nil {
		return fmt.Errorf("atomicfile: chmod temp file for %q: %w", path, err)
	}
	if err := temp.Close(); err != nil {
		closed = true
		return fmt.Errorf("atomicfile: close temp file for %q: %w", path, err)
	}
	closed = true
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("atomicfile: replace %q: %w", path, err)
	}
	renamed = true
	return nil
}
