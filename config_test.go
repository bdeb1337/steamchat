package main

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func tempConfigPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "steamchat", "steamchat.conf")
}

func readConfigMap(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil {
		t.Fatalf("parse config: %v", err)
	}
	return values
}

func TestLoadSteamchatConfigMissingFileCreatesDefaults(t *testing.T) {
	path := tempConfigPath(t)

	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := config.Get("minimize_on_close"); got != true {
		t.Fatalf("minimize_on_close = %v, want true", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file not created: %v", err)
	}

	values := readConfigMap(t, path)
	for key, want := range steamchatConfigDefaults {
		if got, ok := values[key]; !ok || got != want {
			t.Fatalf("%s = %v (present %v), want %v", key, got, ok, want)
		}
	}
}

func TestLoadSteamchatConfigPartialFileMergesDefaults(t *testing.T) {
	path := tempConfigPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("make config dir: %v", err)
	}
	partial := "start_minimized: true\nminimize_to_tray: \"no\"\nextra_key: 42\n"
	if err := os.WriteFile(path, []byte(partial), 0o644); err != nil {
		t.Fatalf("write partial config: %v", err)
	}

	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := config.Get("start_minimized"); got != true {
		t.Fatalf("start_minimized = %v, want true", got)
	}
	if got := config.Get("minimize_to_tray"); got != "no" {
		t.Fatalf("minimize_to_tray = %v, want %q", got, "no")
	}
	if got := config.Get("minimize_on_close"); got != true {
		t.Fatalf("minimize_on_close = %v, want true", got)
	}
	if got := config.Get("extra_key"); got != 42 {
		t.Fatalf("extra_key = %v, want 42", got)
	}

	values := readConfigMap(t, path)
	if got := values["extra_key"]; got != 42 {
		t.Fatalf("rewritten extra_key = %v, want 42", got)
	}
	for key := range steamchatConfigDefaults {
		if _, ok := values[key]; !ok {
			t.Fatalf("rewritten config missing %s", key)
		}
	}
}

func TestLoadSteamchatConfigInvalidYAMLResetsDefaults(t *testing.T) {
	path := tempConfigPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("make config dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("- not\n- a\n- mapping\n"), 0o644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}

	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	for key, want := range steamchatConfigDefaults {
		if got := config.Get(key); got != want {
			t.Fatalf("%s = %v, want %v", key, got, want)
		}
	}

	values := readConfigMap(t, path)
	for key, want := range steamchatConfigDefaults {
		if got := values[key]; got != want {
			t.Fatalf("rewritten %s = %v, want %v", key, got, want)
		}
	}
}

func TestChatStartsHidden(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "boolean true", value: true, want: true},
		{name: "boolean false", value: false, want: false},
		{name: "nil", value: nil, want: false},
		{name: "non-bool string", value: "true", want: false},
		{name: "non-bool number", value: 1, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := chatStartsHidden(test.value); got != test.want {
				t.Fatalf("chatStartsHidden(%v) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestMinimizesToTray(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "boolean true", value: true, want: true},
		{name: "boolean false", value: false, want: false},
		{name: "nil", value: nil, want: false},
		{name: "non-bool string", value: "true", want: false},
		{name: "non-bool number", value: 1, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := minimizesToTray(test.value); got != test.want {
				t.Fatalf("minimizesToTray(%v) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestConfigChecked(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "boolean true", value: true, want: true},
		{name: "boolean false", value: false, want: false},
		{name: "nil", value: nil, want: false},
		{name: "non-bool string", value: "true", want: false},
		{name: "non-bool number", value: 1, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := configChecked(test.value); got != test.want {
				t.Fatalf("configChecked(%v) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestDockIconHidden(t *testing.T) {
	tests := []struct {
		name            string
		preference      any
		chatVisible     bool
		settingsVisible bool
		want            bool
	}{
		{name: "true when both hidden", preference: true, want: true},
		{name: "false when chat visible", preference: true, chatVisible: true, want: false},
		{name: "false when settings visible", preference: true, settingsVisible: true, want: false},
		{name: "false when both visible", preference: true, chatVisible: true, settingsVisible: true, want: false},
		{name: "false preference false", preference: false, want: false},
		{name: "false preference nil", preference: nil, want: false},
		{name: "false preference string", preference: "true", want: false},
		{name: "false preference number", preference: 1, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := dockIconHidden(test.preference, test.chatVisible, test.settingsVisible)
			if got != test.want {
				t.Fatalf("dockIconHidden(%v, %v, %v) = %v, want %v",
					test.preference, test.chatVisible, test.settingsVisible, got, test.want)
			}
		})
	}
}

func TestSteamchatConfigSetPersists(t *testing.T) {
	path := tempConfigPath(t)

	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := config.Set("minimize_on_close", false); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := config.Set("launch_on_startup", true); err != nil {
		t.Fatalf("set: %v", err)
	}

	reloaded, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := reloaded.Get("minimize_on_close"); got != false {
		t.Fatalf("reloaded minimize_on_close = %v, want false", got)
	}
	if got := reloaded.Get("launch_on_startup"); got != true {
		t.Fatalf("reloaded launch_on_startup = %v, want true", got)
	}
}

func TestConfigSetKeepsMemoryWhenWriteFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steamchat.conf")
	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	// Make the directory read-only so the temp file cannot be created.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)

	if err := config.Set("start_minimized", true); err == nil {
		t.Fatal("Set succeeded in a read-only directory")
	}
	if got := config.Get("start_minimized"); got != false {
		t.Fatalf("start_minimized = %v after failed Set, want false", got)
	}
}

func TestConfigSetWithoutPathChangesMemory(t *testing.T) {
	config := &steamchatConfig{values: cloneConfigDefaults()}
	if err := config.Set("start_minimized", true); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if got := config.Get("start_minimized"); got != true {
		t.Fatalf("start_minimized = %v, want true", got)
	}
}

func testConfigDirs(goos, xdg string) configDirs {
	return configDirs{
		goos:          goos,
		getenv:        func(k string) string { return map[string]string{"XDG_CONFIG_HOME": xdg}[k] },
		homeDir:       func() (string, error) { return "/Users/me", nil },
		userConfigDir: func() (string, error) { return "/Users/me/Library/Application Support", nil },
	}
}

func TestConfigPathPerPlatform(t *testing.T) {
	cases := []struct {
		goos, xdg, want, legacy string
	}{
		{"darwin", "", "/Users/me/.config/steamchat/steamchat.conf", "/Users/me/Library/Application Support/steamchat/steamchat.conf"},
		{"darwin", "/x/cfg", "/x/cfg/steamchat/steamchat.conf", "/Users/me/Library/Application Support/steamchat/steamchat.conf"},
		{"darwin", "relative", "/Users/me/.config/steamchat/steamchat.conf", "/Users/me/Library/Application Support/steamchat/steamchat.conf"},
		{"linux", "", "/Users/me/Library/Application Support/steamchat/steamchat.conf", ""},
	}
	for _, c := range cases {
		d := testConfigDirs(c.goos, c.xdg)
		got, err := d.configPath()
		if err != nil || got != c.want {
			t.Errorf("%s xdg=%q configPath = %q, %v; want %q", c.goos, c.xdg, got, err, c.want)
		}
		if legacy := d.legacyConfigPath(); legacy != c.legacy {
			t.Errorf("%s legacyConfigPath = %q, want %q", c.goos, legacy, c.legacy)
		}
	}
}

func TestMigrateLegacyConfig(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "old", "steamchat.conf")
	path := filepath.Join(dir, "new", "steamchat", "steamchat.conf")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("start_minimized: true\nextra: kept\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	copied, err := migrateLegacyConfig(legacy, path)
	if err != nil || !copied {
		t.Fatalf("first migrate = %v, %v; want copied", copied, err)
	}
	config, err := loadSteamchatConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if config.Get("start_minimized") != true || config.Get("extra") != "kept" {
		t.Fatalf("migrated values wrong: %v", config.values)
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Fatalf("legacy file removed: %v", err)
	}

	// An existing new file is never overwritten.
	if err := os.WriteFile(legacy, []byte("start_minimized: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if copied, err := migrateLegacyConfig(legacy, path); err != nil || copied {
		t.Fatalf("second migrate = %v, %v; want no copy", copied, err)
	}
}

func TestMigrateLegacyConfigSkips(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.conf")
	if copied, err := migrateLegacyConfig("", path); copied || err != nil {
		t.Fatalf("empty legacy = %v, %v", copied, err)
	}
	if copied, err := migrateLegacyConfig(filepath.Join(dir, "missing.conf"), path); copied || err != nil {
		t.Fatalf("missing legacy = %v, %v", copied, err)
	}
	bad := filepath.Join(dir, "bad.conf")
	os.WriteFile(bad, []byte(":\n- not a map"), 0o644)
	if copied, err := migrateLegacyConfig(bad, path); copied || err != nil {
		t.Fatalf("invalid legacy = %v, %v", copied, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("skipped migration created the new file")
	}
}
