// Package config reads and writes steamchat's YAML settings file.
package config

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/bdeb1337/steamchat/internal/fsutil"
	"gopkg.in/yaml.v3"
)

// Setting keys.
const (
	StartMinimized   = "start_minimized"
	MinimizeOnClose  = "minimize_on_close"
	MinimizeToTray   = "minimize_to_tray"
	LaunchOnStartup  = "launch_on_startup"
	HideDockIcon     = "hide_dock_icon"
	SteamSound       = "steam_notification_sound"
	linkDoNotDisturb = "link_os_do_not_disturb"
)

// defaults match the Electron app's, plus SteamSound.
var defaults = map[string]any{
	StartMinimized:   false,
	MinimizeOnClose:  true,
	MinimizeToTray:   false,
	LaunchOnStartup:  false,
	linkDoNotDisturb: false,
	HideDockIcon:     true,
	SteamSound:       true,
}

// Config is the YAML configuration file. Values are kept as decoded so
// present keys, extra keys, and non-bool values survive a round trip.
type Config struct {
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

// legacyConfigPath is where the Electron versions kept the config on macOS.
// It is empty on other systems, where the path did not change.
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
// exist yet. It leaves the legacy file in place, so an Electron version still
// starts with its settings. It reports whether a copy was made.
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

// LoadUser loads the user's config, falling back to in-memory defaults when
// the platform path or the file cannot be used.
func LoadUser() *Config {
	dirs := systemConfigDirs()
	path, err := dirs.configPath()
	if err != nil {
		log.Printf("steamchat: config path: %v (using defaults in memory)", err)
		return &Config{values: cloneDefaults()}
	}
	legacy := dirs.legacyConfigPath()
	if copied, err := migrateLegacyConfig(legacy, path); err != nil {
		log.Printf("steamchat: copy config from %s: %v", legacy, err)
	} else if copied {
		log.Printf("steamchat: copied config from %s to %s", legacy, path)
	}
	config, err := Load(path)
	if err != nil {
		log.Printf("steamchat: load config %s: %v (using defaults in memory)", path, err)
		return &Config{values: cloneDefaults()}
	}
	return config
}

// checked reports whether a value turns an option on. Only a real boolean
// true counts; strings, numbers, and nil do not.
func checked(value any) bool {
	on, ok := value.(bool)
	return ok && on
}

// Load reads path, creating or repairing the file as needed.
func Load(path string) (*Config, error) {
	config := &Config{path: path}

	values, needsWrite, err := readFile(path)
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

func readFile(path string) (map[string]any, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cloneDefaults(), true, nil
		}
		return nil, false, err
	}

	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil || values == nil {
		// Null, arrays, scalars, and parse failures all become defaults.
		return cloneDefaults(), true, nil
	}

	missing := false
	for key, value := range defaults {
		if _, ok := values[key]; !ok {
			values[key] = value
			missing = true
		}
	}
	return values, missing, nil
}

func cloneDefaults() map[string]any {
	values := make(map[string]any, len(defaults))
	for key, value := range defaults {
		values[key] = value
	}
	return values
}

// Path is the file the config is saved to, or "" for an in-memory config.
func (c *Config) Path() string { return c.path }

// Bool reports whether the option key is on.
func (c *Config) Bool(key string) bool { return checked(c.Get(key)) }

// Get returns the current value for key, or nil when it is absent.
func (c *Config) Get(key string) any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[key]
}

// Set writes key to the file and only then applies it in memory, so a failed
// save never leaves the app showing a value that is not on disk. A config
// without a path (the in-memory fallback) only changes memory.
func (c *Config) Set(key string, value any) error {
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

func (c *Config) writeLocked() error {
	return writeConfigFile(c.path, c.values)
}

// writeConfigFile writes values as YAML to path atomically.
func writeConfigFile(path string, values map[string]any) error {
	data, err := yaml.Marshal(values)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, 0o644)
}
