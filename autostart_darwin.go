//go:build darwin

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func launchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", appID+".plist"), nil
}

// setLaunchAtLogin writes or removes the LaunchAgent. It is not loaded into
// launchd now, which would start a second copy; launchd reads it at login.
func setLaunchAtLogin(enabled bool) error {
	path, err := launchAgentPath()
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
	return writeFileAtomic(path, []byte(launchAgentPlist(appID, launchAgentArgs(exe))), 0o644)
}
