package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNativeSettingsPrecedence(t *testing.T) {
	settings := parseNativeSettings(strings.NewReader("P4PORT=ssl:parent:1666 (config '/workspace (copy)/.p4config')\r\nP4USER=registered-user (set)\r\nP4CLIENT=workspace with spaces (enviro)\r\n"))
	for _, envWins := range []bool{true, false} {
		cfg := P4Config{Port: "toml:1666", User: "toml-user", EnvOverTOML: envWins}
		applyNativeSettings(&cfg, settings)
		if cfg.Port != "ssl:parent:1666" || cfg.Client != "workspace with spaces" {
			t.Fatalf("config override or native fallback failed: %+v", cfg)
		}
		wantUser := "toml-user"
		if envWins {
			wantUser = "registered-user"
		}
		if cfg.User != wantUser {
			t.Fatalf("env_over_toml=%v: got user %q, want %q", envWins, cfg.User, wantUser)
		}
	}
}

func TestNativeConfigInheritanceAndDuplicates(t *testing.T) {
	if _, err := exec.LookPath("p4"); err != nil {
		t.Skip("native configuration fixture requires p4 in PATH")
	}
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{
		filepath.Join(root, ".p4config"):       "P4PORT=first:1666\nP4PORT=last:1666\n",
		filepath.Join(child, ".p4config"):      "P4CLIENT=child-client\n",
		filepath.Join(root, "settings.enviro"): "P4USER=enviro-user\n",
	} {
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("P4CONFIG", ".p4config")
	t.Setenv("P4ENVIRO", filepath.Join(root, "settings.enviro"))
	t.Setenv("P4PORT", "env:1666")
	t.Setenv("P4USER", "")
	if err := os.Unsetenv("P4USER"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("P4CLIENT", "")
	t.Chdir(child)
	settings, err := nativeSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings["P4PORT"].value != "first:1666" || !settings["P4PORT"].config || settings["P4CLIENT"].value != "child-client" || settings["P4USER"].value != "enviro-user" {
		t.Fatalf("effective settings differ from native ancestor/duplicate/enviro semantics: %#v", settings)
	}
	// Explicit TOML values remain below P4CONFIG, including inherited settings.
	cfg := P4Config{Port: "toml:1666", User: "toml-user", Client: "toml-client", EnvOverTOML: false}
	applyNativeSettings(&cfg, settings)
	if cfg.Port != "first:1666" || cfg.Client != "child-client" || cfg.User != "toml-user" {
		t.Fatalf("TOML precedence failed: %+v", cfg)
	}
}

func TestThemeFileOverridesConfigTheme(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("config directory comes from XDG_CONFIG_HOME on Linux only")
	}
	if _, err := exec.LookPath("p4"); err != nil {
		t.Skip("loading the config requires p4 in PATH")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.MkdirAll(filepath.Join(dir, "lazyp4"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, "lazyp4", name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("lazyp4.toml", "[theme]\naccent = \"4\"\nadd = \"#00ff00\"\n")
	write("theme.toml", "[theme]\naccent = \"#abcdef\"\n[ui]\nnerd_font_icons = true\n")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Accent != "#abcdef" || cfg.Theme.Add != "#00ff00" || cfg.UI.NerdFontIcons {
		t.Fatalf("theme.toml must override only [theme]: %+v, icons %v", cfg.Theme, cfg.UI.NerdFontIcons)
	}
	write("theme.toml", "[theme]\naccent = \"blue\"\n")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "theme.accent") {
		t.Fatalf("invalid color was accepted: %v", err)
	}
}

func TestThemeValidation(t *testing.T) {
	for value, ok := range map[string]bool{"#a1b2c3": true, "#abc": true, "0": true, "255": true, "256": false, "#12345": false, "red": false} {
		if err := (ThemeConfig{Border: value}).Validate(); (err == nil) != ok {
			t.Fatalf("%q: err = %v, want ok %v", value, err, ok)
		}
	}
}
