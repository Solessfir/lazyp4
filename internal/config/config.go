package config

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config holds all lazyp4 configuration.
type Config struct {
	P4    P4Config    `toml:"p4"`
	Auth  AuthConfig  `toml:"auth"`
	UI    UIConfig    `toml:"ui"`
	Theme ThemeConfig `toml:"theme"`
	Linux LinuxConfig `toml:"linux"`
}

// ThemeConfig overrides palette colors. Each value is "#rrggbb", "#rgb" or an
// ANSI index 0-255; empty keeps the default.
type ThemeConfig struct {
	Accent    string `toml:"accent"`
	Secondary string `toml:"secondary"`
	Border    string `toml:"border"`
	CursorBg  string `toml:"cursor_bg"`
	Add       string `toml:"add"`
	Edit      string `toml:"edit"`
	Delete    string `toml:"delete"`
	Conflict  string `toml:"conflict"`
	Info      string `toml:"info"`
	Marked    string `toml:"marked"`
	Filter    string `toml:"filter"`
}

var themeColorPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3}|[0-9]{1,3})$`)

// Validate reports the first value that is not a usable color.
func (t ThemeConfig) Validate() error {
	for _, f := range []struct{ name, value string }{
		{"accent", t.Accent}, {"secondary", t.Secondary}, {"border", t.Border}, {"cursor_bg", t.CursorBg},
		{"add", t.Add}, {"edit", t.Edit}, {"delete", t.Delete}, {"conflict", t.Conflict},
		{"info", t.Info}, {"marked", t.Marked}, {"filter", t.Filter},
	} {
		if f.value == "" {
			continue
		}
		if !themeColorPattern.MatchString(f.value) {
			return fmt.Errorf("theme.%s: %q is not a color (use #rrggbb or an ANSI index)", f.name, f.value)
		}
		if f.value[0] != '#' {
			var n int
			fmt.Sscan(f.value, &n)
			if n > 255 {
				return fmt.Errorf("theme.%s: ANSI index %d is above 255", f.name, n)
			}
		}
	}
	return nil
}

// LinuxConfig holds Linux-specific settings.
type LinuxConfig struct {
	FileManager string `toml:"file_manager"` // e.g. "nemo", "nautilus". Auto-detected if empty.
}

// P4Config holds Perforce connection settings.
type P4Config struct {
	Port        string `toml:"port"`
	Client      string `toml:"client"`
	User        string `toml:"user"`
	EnvOverTOML bool   `toml:"env_over_toml"` // Native settings override TOML; P4CONFIG always wins.
}

// AuthConfig controls authentication behaviour.
type AuthConfig struct {
	StorePassword bool `toml:"store_password"`
}

// UIConfig holds display preferences.
type UIConfig struct {
	FetchInterval   string `toml:"fetch_interval"`    // e.g. "10m", "30s". Empty = disabled.
	PendingTreeView bool   `toml:"pending_tree_view"` // Start pending pane in tree view (default: true).
	NerdFontIcons   bool   `toml:"nerd_font_icons"`   // Show file and folder icons; needs a Nerd Fonts v3 font.
	HistoryAuthor   string `toml:"history_author"`    // "user" (default) or "workspace", for teams that share one account.
	PendingPosition string `toml:"pending_position"`  // "left" (side column, default) or "right" (above the main view).
}

// Load combines TOML preferences with effective native Perforce settings.
func Load() (*Config, error) {
	cfg := &Config{
		P4:   P4Config{EnvOverTOML: true},
		Auth: AuthConfig{StorePassword: false},
		UI:   UIConfig{FetchInterval: "10m", PendingTreeView: true, PendingPosition: "left", HistoryAuthor: "user"},
	}

	// Read TOML first so its preferences control native fallbacks.
	if path, err := configPath(); err == nil {
		if _, err := os.Stat(path); err == nil {
			if _, err := toml.DecodeFile(path, cfg); err != nil {
				return nil, err
			}
		}
		// A generated theme.toml (e.g. from matugen) overrides [theme] so the
		// main config can stay hand-written.
		themePath := filepath.Join(filepath.Dir(path), "theme.toml")
		if _, err := os.Stat(themePath); err == nil {
			var generated struct {
				Theme ThemeConfig `toml:"theme"`
			}
			if _, err := toml.DecodeFile(themePath, &generated); err != nil {
				return nil, fmt.Errorf("%s: %w", themePath, err)
			}
			cfg.Theme = cfg.Theme.merge(generated.Theme)
		}
	}
	if err := cfg.Theme.Validate(); err != nil {
		return nil, err
	}
	if h := cfg.UI.HistoryAuthor; h != "user" && h != "workspace" {
		return nil, fmt.Errorf("ui.history_author: %q must be \"user\" or \"workspace\"", h)
	}
	if p := cfg.UI.PendingPosition; p != "left" && p != "right" {
		return nil, fmt.Errorf("ui.pending_position: %q must be \"left\" or \"right\"", p)
	}

	settings, err := nativeSettings()
	if err != nil {
		return nil, err
	}
	applyNativeSettings(&cfg.P4, settings)

	return cfg, nil
}

// configPath returns the platform-appropriate path for lazyp4.toml.
//
//	Linux  : ~/.config/lazyp4/lazyp4.toml
//	macOS  : ~/Library/Application Support/lazyp4/lazyp4.toml
//	Windows: <dir of lazyp4.exe>/lazyp4.toml
//
// Path is where lazyp4.toml is read from, whether or not it exists.
func Path() string {
	p, _ := configPath()
	return p
}

func configPath() (string, error) {
	if runtime.GOOS == "windows" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.Join(filepath.Dir(exe), "lazyp4.toml"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazyp4", "lazyp4.toml"), nil
}

type nativeSetting struct {
	value  string
	config bool
}

var nativeSourceSuffix = regexp.MustCompile(` \((config(?: '.*')?|enviro|set(?: -s)?)\)$`)

func nativeSettings() (map[string]nativeSetting, error) {
	// Let p4 handle ancestor inheritance, P4ENVIRO and platform registry settings.
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("p4", "-d", cwd, "set", "P4PORT", "P4USER", "P4CLIENT")
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("cannot read native Perforce settings (install p4 in PATH): %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return parseNativeSettings(&stdout), nil
}

func parseNativeSettings(r io.Reader) map[string]nativeSetting {
	settings := make(map[string]nativeSetting)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		key, value, ok := strings.Cut(strings.TrimRight(scanner.Text(), "\r"), "=")
		if !ok || (key != "P4PORT" && key != "P4USER" && key != "P4CLIENT") {
			continue
		}
		setting := nativeSetting{value: value}
		if suffix := nativeSourceSuffix.FindStringSubmatchIndex(value); suffix != nil {
			source := value[suffix[2]:suffix[3]]
			setting.value = value[:suffix[0]]
			setting.config = source == "config" || strings.HasPrefix(source, "config '")
		}
		settings[key] = setting
	}
	return settings
}

func applyNativeSettings(cfg *P4Config, settings map[string]nativeSetting) {
	for key, target := range map[string]*string{"P4PORT": &cfg.Port, "P4USER": &cfg.User, "P4CLIENT": &cfg.Client} {
		setting, ok := settings[key]
		if ok && (setting.value != "" || setting.config) && (setting.config || cfg.EnvOverTOML || *target == "") {
			*target = setting.value
		}
	}
}

// merge returns t with every non-empty value of over applied.
func (t ThemeConfig) merge(over ThemeConfig) ThemeConfig {
	pick := func(base, v string) string {
		if v != "" {
			return v
		}
		return base
	}
	return ThemeConfig{
		Accent: pick(t.Accent, over.Accent), Secondary: pick(t.Secondary, over.Secondary),
		Border: pick(t.Border, over.Border), CursorBg: pick(t.CursorBg, over.CursorBg),
		Add: pick(t.Add, over.Add), Edit: pick(t.Edit, over.Edit), Delete: pick(t.Delete, over.Delete),
		Conflict: pick(t.Conflict, over.Conflict), Info: pick(t.Info, over.Info),
		Marked: pick(t.Marked, over.Marked), Filter: pick(t.Filter, over.Filter),
	}
}
