//go:build windows

package main

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

// setLaunchAtLogin sets or deletes the HKCU Run value.
func setLaunchAtLogin(enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue(appID); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := currentExecutable()
	if err != nil {
		return err
	}
	return key.SetStringValue(appID, windowsRunValue(exe))
}
