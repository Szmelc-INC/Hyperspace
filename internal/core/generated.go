package core

import (
	"os"
	"path/filepath"
	"strings"
)

// Generated lists module files that `hyperspace` renders from the desktop
// state (theme, wallpapers, bar layout, notification settings). The repo
// ships default renders so a fresh tree works on its own, but once a file
// exists live it belongs to the renderer: status/diff/sync ignore it and
// install only creates it when it is missing.
var Generated = map[string][]string{
	"hypr":       {"hyprpaper.conf", "hyprlock/colors.conf"},
	"waybar":     {"colors.css", "layout.jsonc"},
	"rofi":       {"colors.rasi"},
	"dunst":      {"dunstrc.d/10-hyperspace-colors.conf", "dunstrc.d/20-hyperspace.conf"},
	"wlogout":    {"colors.css"},
	"fuzzel":     {"fuzzel_theme.ini"},
	"kitty":      {"colors.conf", "diff.conf"},
	"tmux":       {"colors.conf"},
	"mpv":        {"colors.conf", "script-opts/osc.conf", "script-opts/console.conf"},
	"featherpad": {"fp_dark_syntax_colors.conf"},
	"gtk3":       {"hyperspace.css"},
	"gtk4":       {"hyperspace.css"},
	"qt5ct":      {"colors/hyperspace.conf"},
	"qt6ct":      {"colors/hyperspace.conf"},
	"btop":       {"themes/hyperspace.theme"},
	"cava":       {"themes/hyperspace"},
	"dircolors":  {"hyperspace"},
}

// ignored are live paths of a config module that are neither shipped nor
// worth capturing: VCS data and plugin checkouts managed by other tools.
var ignored = map[string][]string{
	"tmux":       {"plugins/"},
	"featherpad": {"fp.conf"}, // window state, sessions and recent files
}

// IsIgnored reports whether a live file is outside Hyperspace's business
// (skipped by profile capture and the untracked list).
func IsIgnored(m Module, rel string) bool {
	if rel == ".git" || strings.HasPrefix(rel, ".git/") || strings.Contains(rel, "/.git/") {
		return true
	}
	for _, p := range ignored[m.Name] {
		if strings.HasPrefix(rel, p) {
			return true
		}
	}
	return false
}

// IsGenerated reports whether rel (relative to the module) is rendered.
func IsGenerated(m Module, rel string) bool {
	for _, g := range Generated[m.Name] {
		if g == rel {
			return true
		}
	}
	return false
}

// GeneratedPath is the live location of a rendered file.
func (e *Env) GeneratedPath(module, rel string) string {
	m, err := GetModule(module)
	if err != nil {
		return ""
	}
	return filepath.Join(e.Target(m), rel)
}

// DeskDir holds the desktop state, user themes and presets.
func (e *Env) DeskDir() string { return filepath.Join(e.CfgBase, "hyperspace") }

// CacheDir is for thumbnails and other throwaway data.
func (e *Env) CacheDir() string {
	if e.Sandbox {
		return filepath.Join(e.Home, ".cache", "hyperspace")
	}
	return filepath.Join(xdg("XDG_CACHE_HOME", filepath.Join(e.Home, ".cache")), "hyperspace")
}

// skipGenerated: a rendered file that exists live is not the source's business.
func skipGenerated(m Module, rel, dst string) bool {
	if !IsGenerated(m, rel) {
		return false
	}
	_, err := os.Lstat(dst)
	return err == nil
}
