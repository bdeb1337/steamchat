//go:build darwin

package autostart

import (
	"errors"
	"github.com/bdeb1337/steamchat/internal/fsutil"
	"io/fs"
	"os"
	"path/filepath"
)

func launchAgentPath(id string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", id+".plist"), nil
}

// Set writes or removes the LaunchAgent. It is not loaded into
// launchd now, which would start a second copy; launchd reads it at login.
func Set(id string, enabled bool) error {
	path, err := launchAgentPath(id)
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
	return fsutil.WriteFileAtomic(path, []byte(launchAgentPlist(id, launchAgentArgs(exe))), 0o644)
}
