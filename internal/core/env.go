// Package core is the Hyperspace engine: paths, modules, file state,
// install/sync/diff, snapshots, profiles, packages and the wizard.
package core

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

// Version is set by main (ldflags) and reported by `hyperspace version`.
var Version = "0.2.0"

// Options are the global settings: config file values overridden by flags.
type Options struct {
	Root, Target, Home, ConfigFile string
	Mode                           string // copy | link
	Backup                         bool
	Color                          string // auto | always | never
	DryRun, Quiet, Yes, JSON       bool
	Verify                         bool // run Hyprland --verify-config before writing hypr data
	AutoReload                     bool // hyprctl reload after hypr data changes
	Editor                         string
	TUITab                         string
	// history: newest versions per file always kept, days before older ones
	// may be pruned, store size (MiB) that triggers the alert
	HistoryKeep, HistoryDays, HistoryAlertMB int
}

// Env is the resolved environment every command works in.
type Env struct {
	Opt      Options
	Home     string // $HOME (or --home sandbox)
	Root     string // Hyperspace tree with config/ (repo checkout or /usr/share/hyperspace)
	CfgBase  string // ~/.config
	BinBase  string // ~/.local/bin
	WallBase string // ~/Pictures/Wallpapers
	State    string // ~/.local/state/hyperspace (snapshots)
	Data     string // ~/.local/share/hyperspace (profiles, sessions, packages list)
	Sandbox  bool   // --home given: never touch the running session
}

// DefaultOptions are used before the config file and flags are applied.
func DefaultOptions() Options {
	return Options{Mode: "copy", Backup: true, Color: "auto", Verify: true, AutoReload: true,
		HistoryKeep: 10, HistoryDays: 30, HistoryAlertMB: 256}
}

// ConfigPath is the config file location for the given options.
func ConfigPath(o Options) string {
	if o.ConfigFile != "" {
		return o.ConfigFile
	}
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "hyperspace", "config")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config", "hyperspace", "config")
}

// LoadConfig reads plain "key = value" lines (never sourced) into o.
// Unknown keys produce warnings; color keys go to the palette.
func LoadConfig(o *Options) error {
	f := ConfigPath(*o)
	fh, err := os.Open(f)
	if err != nil {
		if o.ConfigFile != "" {
			return fmt.Errorf("config file not found: %s", f)
		}
		return nil
	}
	defer fh.Close()
	home, _ := os.UserHomeDir()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		// a trailing comment needs whitespace before '#', so "#rrggbb" values survive
		if i := strings.IndexAny(v, " \t"); i >= 0 {
			if j := strings.Index(v[i:], "#"); j >= 0 && strings.TrimSpace(v[i:i+j]) == "" {
				v = strings.TrimSpace(v[:i])
			}
		}
		v = strings.Trim(v, `"`)
		if strings.HasPrefix(v, "~/") {
			v = filepath.Join(home, v[2:])
		}
		switch k {
		case "root":
			o.Root = v
		case "target":
			o.Target = v
		case "mode":
			o.Mode = v
		case "backup":
			o.Backup = truthy(v)
		case "color":
			o.Color = v
		case "verify":
			o.Verify = truthy(v)
		case "autoreload":
			o.AutoReload = truthy(v)
		case "editor":
			o.Editor = v
		case "tui_tab":
			o.TUITab = v
		case "history_keep", "history_days", "history_alert_mb":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				ui.Warn("%s must be a whole number >= 1 in %s (got %q)", k, f, v)
				continue
			}
			switch k {
			case "history_keep":
				o.HistoryKeep = n
			case "history_days":
				o.HistoryDays = n
			default:
				o.HistoryAlertMB = n
			}
		default:
			if p, ok := ui.ColorKeys[strings.TrimPrefix(k, "color.")]; ok && strings.HasPrefix(k, "color.") {
				if ui.ValidHex(v) {
					*p = v
				} else {
					ui.Warn("invalid color %q for %s in %s (want #rrggbb)", v, k, f)
				}
				continue
			}
			ui.Warn("unknown config key '%s' in %s", k, f)
		}
	}
	return sc.Err()
}

func truthy(v string) bool {
	switch strings.ToLower(v) {
	case "true", "yes", "1", "on":
		return true
	}
	return false
}

// Resolve builds the Env from options and the environment.
func Resolve(o Options) (*Env, error) {
	e := &Env{Opt: o}
	home := o.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	} else {
		e.Sandbox = true
		if abs, err := filepath.Abs(home); err == nil {
			home = abs
		}
	}
	e.Home = home

	root, err := findRoot(o.Root)
	if err != nil {
		return nil, err
	}
	e.Root = root

	if o.Home != "" {
		e.CfgBase = home + "/.config"
		e.State = home + "/.local/state/hyperspace"
		e.Data = home + "/.local/share/hyperspace"
	} else {
		e.CfgBase = xdg("XDG_CONFIG_HOME", home+"/.config")
		e.State = xdg("XDG_STATE_HOME", home+"/.local/state") + "/hyperspace"
		e.Data = xdg("XDG_DATA_HOME", home+"/.local/share") + "/hyperspace"
	}
	if o.Target != "" {
		e.CfgBase = o.Target
	}
	e.BinBase = home + "/.local/bin"
	e.WallBase = home + "/Pictures/Wallpapers"
	if o.Mode != "copy" && o.Mode != "link" {
		return nil, fmt.Errorf("invalid mode '%s' (copy|link)", o.Mode)
	}
	return e, nil
}

func xdg(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func findRoot(flag string) (string, error) {
	var cands []string
	if flag != "" {
		cands = append(cands, flag)
	} else if v := os.Getenv("HYPERSPACE_ROOT"); v != "" {
		cands = append(cands, v)
	} else {
		if exe, err := os.Executable(); err == nil {
			if r, err := filepath.EvalSymlinks(exe); err == nil {
				exe = r
			}
			d := filepath.Dir(exe)
			cands = append(cands, filepath.Join(d, ".."), filepath.Join(d, "..", "share", "hyperspace"))
		}
		if wd, err := os.Getwd(); err == nil {
			cands = append(cands, wd)
		}
		cands = append(cands, "/usr/share/hyperspace")
		for _, c := range cands {
			if isDir(filepath.Join(c, "config", "hypr")) {
				abs, _ := filepath.Abs(c)
				return abs, nil
			}
		}
		return "", errors.New("cannot locate the Hyperspace tree; set --root or HYPERSPACE_ROOT")
	}
	c := cands[0]
	if !isDir(filepath.Join(c, "config")) {
		return "", fmt.Errorf("not a Hyperspace tree: %s", c)
	}
	abs, _ := filepath.Abs(c)
	return abs, nil
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// Tilde shortens paths under $HOME to ~/…
func (e *Env) Tilde(p string) string {
	if p == e.Home {
		return "~"
	}
	if strings.HasPrefix(p, e.Home+"/") {
		return "~" + p[len(e.Home):]
	}
	return p
}

// Expand turns ~/… into an absolute path under Home.
func (e *Env) Expand(p string) string {
	if p == "~" {
		return e.Home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(e.Home, p[2:])
	}
	return p
}

// HyprDir is the live Hyprland config dir.
func (e *Env) HyprDir() string { return filepath.Join(e.CfgBase, "hypr") }
