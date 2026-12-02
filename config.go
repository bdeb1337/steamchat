package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"gopkg.in/yaml.v3"
)

// steamchatConfigDefaults mirror the Electron configuration defaults.
var steamchatConfigDefaults = map[string]any{
	"start_minimized":        false,
	"minimize_on_close":      true,
	"minimize_to_tray":       false,
	"launch_on_startup":      false,
	"link_os_do_not_disturb": false,
	"hide_dock_icon":         true,
	// steam_notification_sound plays Steam's message sound
	// with notifications instead of the system sound.
	"steam_notification_sound": true,
}

// steamchatConfig is the YAML configuration file. Values are kept as decoded
// so present keys, extra keys, and non-bool values survive a round trip.
type steamchatConfig struct {
	mu     sync.Mutex
	path   string
	values map[string]any
}

// configDirs locates the config directory for goos. macOS uses the XDG
// layout like Linux ($XDG_CONFIG_HOME, else ~/.config) instead of
// ~/Library/Application Support. Other systems use os.UserConfigDir.
type configDirs struct {
	goos          string
	getenv        func(string) string
	homeDir       func() (string, error)
	userConfigDir func() (string, error)
}

func systemConfigDirs() configDirs {
	return configDirs{
		goos:          runtime.GOOS,
		getenv:        os.Getenv,
		homeDir:       os.UserHomeDir,
		userConfigDir: os.UserConfigDir,
	}
}

// configPath is <config dir>/steamchat/steamchat.conf.
func (d configDirs) configPath() (string, error) {
	if d.goos == "darwin" {
		if xdg := d.getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
			return filepath.Join(xdg, "steamchat", "steamchat.conf"), nil
		}
		home, err := d.homeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".config", "steamchat", "steamchat.conf"), nil
	}
	dir, err := d.userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "steamchat", "steamchat.conf"), nil
}

// legacyConfigPath is where the Electron app keeps its config on macOS. It
// is empty on other systems, where the path did not change.
func (d configDirs) legacyConfigPath() string {
	if d.goos != "darwin" {
		return ""
	}
	dir, err := d.userConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "steamchat", "steamchat.conf")
}

// migrateLegacyConfig copies the legacy config to path when path does not
// exist yet. It copies rather than moves because the Electron app still reads
// the legacy file. It reports whether a copy was made.
func migrateLegacyConfig(legacy, path string) (bool, error) {
	if legacy == "" || legacy == path {
		return false, nil
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	data, err := os.ReadFile(legacy)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil || values == nil {
		return false, nil
	}
	if err := writeConfigFile(path, values); err != nil {
		return false, err
	}
	return true, nil
}

// loadSteamchatConfigOrDefault loads the user's config, falling back to the
// in-memory defaults when the platform path or the file cannot be used.
func loadSteamchatConfigOrDefault() *steamchatConfig {
	dirs := systemConfigDirs()
	path, err := dirs.configPath()
	if err != nil {
		log.Printf("steamchat: config path: %v (using defaults in memory)", err)
		return &steamchatConfig{values: cloneConfigDefaults()}
	}
	legacy := dirs.legacyConfigPath()
	if copied, err := migrateLegacyConfig(legacy, path); err != nil {
		log.Printf("steamchat: copy config from %s: %v", legacy, err)
	} else if copied {
		log.Printf("steamchat: copied config from %s to %s", legacy, path)
	}
	config, err := loadSteamchatConfig(path)
	if err != nil {
		log.Printf("steamchat: load config %s: %v (using defaults in memory)", path, err)
		return &steamchatConfig{values: cloneConfigDefaults()}
	}
	return config
}

// chatStartsHidden reports whether a config value asks for a hidden chat
// window. Only a real boolean true counts; strings, numbers, and nil do not.
func chatStartsHidden(value any) bool {
	hidden, ok := value.(bool)
	return ok && hidden
}

// minimizesToTray reports whether a config value asks for minimize-to-tray.
// Only a real boolean true counts; strings, numbers, and nil do not.
func minimizesToTray(value any) bool {
	enabled, ok := value.(bool)
	return ok && enabled
}

// configChecked reports the checked state for a tray checkbox. Only a real
// boolean true counts; strings, numbers, and nil are unchecked.
func configChecked(value any) bool {
	checked, ok := value.(bool)
	return ok && checked
}

// dockIconHidden reports whether the Dock icon should be hidden: only when
// the preference is boolean true and neither window is visible.
func dockIconHidden(preference any, chatVisible bool, settingsVisible bool) bool {
	hide, ok := preference.(bool)
	return ok && hide && !chatVisible && !settingsVisible
}

// loadSteamchatConfig reads path, creating or repairing the file as needed.
func loadSteamchatConfig(path string) (*steamchatConfig, error) {
	config := &steamchatConfig{path: path}

	values, needsWrite, err := readSteamchatConfig(path)
	if err != nil {
		return nil, err
	}
	config.values = values
	if needsWrite {
		if err := config.writeLocked(); err != nil {
			return nil, err
		}
	}
	return config, nil
}

func readSteamchatConfig(path string) (map[string]any, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cloneConfigDefaults(), true, nil
		}
		return nil, false, err
	}

	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil || values == nil {
		// Null, arrays, scalars, and parse failures all become defaults.
		return cloneConfigDefaults(), true, nil
	}

	missing := false
	for key, value := range steamchatConfigDefaults {
		if _, ok := values[key]; !ok {
			values[key] = value
			missing = true
		}
	}
	return values, missing, nil
}

func cloneConfigDefaults() map[string]any {
	values := make(map[string]any, len(steamchatConfigDefaults))
	for key, value := range steamchatConfigDefaults {
		values[key] = value
	}
	return values
}

// Get returns the current value for key, or nil when it is absent.
func (c *steamchatConfig) Get(key string) any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[key]
}

// Set writes key to the file and only then applies it in memory, so a failed
// save never leaves the app showing a value that is not on disk. A config
// without a path (the in-memory fallback) only changes memory.
func (c *steamchatConfig) Set(key string, value any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := make(map[string]any, len(c.values)+1)
	for k, v := range c.values {
		next[k] = v
	}
	next[key] = value
	if c.path != "" {
		if err := writeConfigFile(c.path, next); err != nil {
			return err
		}
	}
	c.values = next
	return nil
}

func (c *steamchatConfig) writeLocked() error {
	return writeConfigFile(c.path, c.values)
}

// writeConfigFile writes values as YAML to path atomically.
func writeConfigFile(path string, values map[string]any) error {
	data, err := yaml.Marshal(values)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data, 0o644)
}

// writeFileAtomic replaces path atomically: temp file in the same directory,
// sync, then rename, so a crash never leaves a half-written file.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
