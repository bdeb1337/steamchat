//go:build !darwin && !windows

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func autostartEntryPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "autostart", appID+".desktop"), nil
}

// setLaunchAtLogin writes or removes the XDG autostart entry.
func setLaunchAtLogin(enabled bool) error {
	path, err := autostartEntryPath()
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
	return writeFileAtomic(path, []byte(autostartDesktopEntry(exe)), 0o644)
}
