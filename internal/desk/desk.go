package desk

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// Desk is the desktop state: ~/.config/hyperspace/desktop.conf.
//
// Keys (flat, "key = value"):
//
//	theme                  active theme name
//	bar                    waybar layout (~/.config/waybar/layouts/<bar>.jsonc)
//	wall.<monitor>         image, directory (slideshow), video or gif; "*" = all
//	wall.<monitor>.fit     cover|contain|tile|fill (images)
//	wall.<monitor>.timeout seconds between slides (directories)
//	wall.<monitor>.order   default|random|random-shuffle|ascending|…
//	wall.<monitor>.mpv     extra mpv options for this monitor (videos)
//	wall.dirs              colon-separated folders the picker scans
//	wall.mpv               mpv options for videos
//	wall.autopause         pause videos when hidden (mpvpaper -p)
//	wall.layer             layer for videos (background|bottom)
//	wall.splash            hyprpaper splash text
//	dunst.<section>.<key>  dunst settings (rendered into a dunstrc.d drop-in)
//	fav.<id>.label|cmd|icon favorites shown in the rofi panel
type Desk struct {
	Env *core.Env
	KV  *KV
}

// Defaults are used for keys the state file does not set. They reproduce
// the look Hyperspace shipped with.
var Defaults = map[string]string{
	"theme":          "midnight",
	"bar":            "full",
	"wall.*":         "~/Pictures/Wallpapers/snakes.png",
	"wall.*.fit":     "cover",
	"wall.dirs":      "~/Pictures/Wallpapers:~/Videos/Wallpapers",
	"wall.mpv":       "no-audio loop panscan=1.0 hwdec=auto",
	"wall.autopause": "yes",
	"wall.layer":     "bottom",
	"wall.splash":    "no",
}

// StatePath is the desktop state file.
func StatePath(e *core.Env) string { return filepath.Join(e.DeskDir(), "desktop.conf") }

// Open reads the state (missing file = defaults only).
func Open(e *core.Env) (*Desk, error) {
	kv, err := ReadKV(StatePath(e))
	if err != nil {
		return nil, err
	}
	if len(kv.Keys()) == 0 && len(kv.lines) == 0 {
		kv = ParseKV(kv.Path, stateHeader)
	}
	return &Desk{Env: e, KV: kv}, nil
}

const stateHeader = `# Hyperspace desktop state: theme, wallpapers, bar layout, notification
# settings and favorites. Written by 'hyperspace theme/wall/bar/notify/fav'
# (comments are kept). Unset keys use built-in defaults ('hyperspace desk show').
`

// Get returns the value or its default.
func (d *Desk) Get(key string) string {
	if v, ok := d.KV.Get(key); ok {
		return v
	}
	return Defaults[key]
}

// Set changes a key; it reports a change.
func (d *Desk) Set(key, val string) bool { return d.KV.Set(key, val) }

// Unset removes a key (its default applies again).
func (d *Desk) Unset(key string) bool { return d.KV.Unset(key) }

// Save writes the state file (dry-run: prints).
func (d *Desk) Save() error {
	if d.Env.Opt.DryRun {
		core.Would("write %s", d.Env.Tilde(d.KV.Path))
		return nil
	}
	return d.KV.Save()
}

// Effective is every key with defaults filled in, sorted.
func (d *Desk) Effective() [][2]string {
	m := map[string]string{}
	for k, v := range Defaults {
		m[k] = v
	}
	for k, v := range d.KV.Map() {
		m[k] = v
	}
	var out [][2]string
	for _, k := range sortedKeys(m) {
		out = append(out, [2]string{k, m[k]})
	}
	return out
}

// Theme loads the active theme.
func (d *Desk) Theme() (*Theme, error) { return LoadTheme(d.Env, d.Get("theme")) }

// ValidKey checks a state key's shape.
func ValidKey(k string) error {
	if k == "" || strings.ContainsAny(k, " \t=#\n") {
		return fmt.Errorf("invalid key %q", k)
	}
	switch {
	case k == "theme", k == "bar":
	case strings.HasPrefix(k, "wall."), strings.HasPrefix(k, "dunst."), strings.HasPrefix(k, "fav."):
		if strings.Count(k, ".") < 1 || strings.HasSuffix(k, ".") {
			return fmt.Errorf("invalid key %q", k)
		}
	default:
		return fmt.Errorf("unknown key %q (theme, bar, wall.*, dunst.*, fav.*)", k)
	}
	return nil
}

// Expand resolves ~ in a path value.
func (d *Desk) Expand(p string) string { return d.Env.Expand(strings.TrimSpace(p)) }

// exists reports whether a path exists.
func exists(p string) bool { _, err := os.Stat(p); return err == nil }
