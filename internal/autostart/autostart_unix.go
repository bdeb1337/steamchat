//go:build !darwin && !windows

package autostart

import (
	"errors"
	"github.com/bdeb1337/steamchat/internal/fsutil"
	"io/fs"
	"os"
	"path/filepath"
)

func autostartEntryPath(id string) (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "autostart", id+".desktop"), nil
}

// Set writes or removes the XDG autostart entry.
func Set(id string, enabled bool) error {
	path, err := autostartEntryPath(id)
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := currentExecutable()
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, []byte(autostartDesktopEntry(exe)), 0o644)
}
