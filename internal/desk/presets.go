package desk

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// Categories are the parts of the state a preset can carry.
var Categories = []string{"theme", "bar", "wall", "dunst"}

func inCategory(key, cat string) bool {
	switch cat {
	case "theme", "bar":
		return key == cat
	}
	return strings.HasPrefix(key, cat+".")
}

// partOf maps a category to its render part.
func partOf(cat string) string {
	switch cat {
	case "theme":
		return PartTheme
	case "bar":
		return PartBar
	case "wall":
		return PartWall
	}
	return PartDunst
}

// Preset is a saved slice of the desktop state.
type Preset struct {
	Name   string            `json:"name"`
	Desc   string            `json:"desc"`
	Origin string            `json:"origin"`
	Path   string            `json:"path"`
	Values map[string]string `json:"values"`
	Keys   []string          `json:"-"`
}

// Cats lists the categories a preset sets.
func (p *Preset) Cats() []string {
	var out []string
	for _, c := range Categories {
		for _, k := range p.Keys {
			if inCategory(k, c) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func presetDirs(e *core.Env) []struct{ dir, origin string } {
	return []struct{ dir, origin string }{
		{filepath.Join(e.DeskDir(), "presets"), "user"},
		{filepath.Join(e.Root, "assets", "presets"), "builtin"},
	}
}

func readPreset(path, origin string) (*Preset, error) {
	kv, err := ReadKV(path)
	if err != nil {
		return nil, err
	}
	p := &Preset{Name: strings.TrimSuffix(filepath.Base(path), ".conf"), Origin: origin, Path: path, Values: map[string]string{}}
	for _, k := range kv.Keys() {
		v, _ := kv.Get(k)
		if k == "desc" {
			p.Desc = v
			continue
		}
		if ValidKey(k) != nil || strings.HasPrefix(k, "fav.") {
			continue
		}
		p.Keys = append(p.Keys, k)
		p.Values[k] = v
	}
	return p, nil
}

// Presets lists user and builtin presets (user wins on clashes).
func Presets(e *core.Env) []*Preset {
	by := map[string]*Preset{}
	for _, d := range presetDirs(e) {
		files, _ := filepath.Glob(filepath.Join(d.dir, "*.conf"))
		for _, f := range files {
			p, err := readPreset(f, d.origin)
			if err == nil && by[p.Name] == nil {
				by[p.Name] = p
			}
		}
	}
	out := make([]*Preset, 0, len(by))
	for _, n := range sortedKeys(by) {
		out = append(out, by[n])
	}
	return out
}

// GetPreset finds a preset.
func GetPreset(e *core.Env, name string) (*Preset, error) {
	for _, p := range Presets(e) {
		if p.Name == name {
			return p, nil
		}
	}
	return nil, fmt.Errorf("unknown preset '%s' (see 'hyperspace preset list')", name)
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidName checks preset/theme/favorite names.
func ValidName(n string) error {
	if !nameRe.MatchString(n) {
		return fmt.Errorf("invalid name %q (letters, digits, . _ -)", n)
	}
	return nil
}

// SavePreset stores the chosen categories of the current state (all when
// cats is empty). Theme, bar and wallpapers include their defaults.
func (d *Desk) SavePreset(name, desc string, cats []string, overwrite bool) (string, error) {
	if err := ValidName(name); err != nil {
		return "", err
	}
	if len(cats) == 0 {
		cats = Categories
	}
	for _, c := range cats {
		if !contains(Categories, c) {
			return "", fmt.Errorf("unknown category '%s' (%s)", c, strings.Join(Categories, ", "))
		}
	}
	path := filepath.Join(d.Env.DeskDir(), "presets", name+".conf")
	if exists(path) && !overwrite {
		return "", fmt.Errorf("preset '%s' exists (use -y to overwrite)", name)
	}
	kv := ParseKV(path, "# Hyperspace preset: hyperspace preset apply "+name)
	if desc != "" {
		kv.Set("desc", desc)
	}
	for _, kvp := range d.Effective() {
		for _, c := range cats {
			if inCategory(kvp[0], c) {
				kv.Set(kvp[0], kvp[1])
			}
		}
	}
	if d.Env.Opt.DryRun {
		core.Would("write %s", d.Env.Tilde(path))
		return path, nil
	}
	return path, kv.Save()
}

// ApplyPreset replaces the preset's categories in the state. It returns the
// render parts that changed.
func (d *Desk) ApplyPreset(p *Preset) []string {
	var parts []string
	for _, c := range p.Cats() {
		before := d.categorySnapshot(c)
		for _, k := range d.KV.Keys() {
			if inCategory(k, c) {
				d.Unset(k)
			}
		}
		for _, k := range p.Keys {
			if inCategory(k, c) {
				d.Set(k, p.Values[k])
			}
		}
		if d.categorySnapshot(c) != before {
			parts = append(parts, partOf(c))
		}
	}
	return parts
}

func (d *Desk) categorySnapshot(c string) string {
	var b strings.Builder
	for _, kv := range d.Effective() {
		if inCategory(kv[0], c) {
			b.WriteString(kv[0] + "=" + kv[1] + "\n")
		}
	}
	return b.String()
}

// DeletePreset removes a user preset.
func DeletePreset(e *core.Env, name string) error {
	p, err := GetPreset(e, name)
	if err != nil {
		return err
	}
	if p.Origin != "user" {
		return fmt.Errorf("'%s' is a built-in preset", name)
	}
	if e.Opt.DryRun {
		core.Would("rm %s", e.Tilde(p.Path))
		return nil
	}
	return os.Remove(p.Path)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ── favorites ─────────────────────────────────────────────────────────────

// Fav is a command pinned to the rofi panel.
type Fav struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Cmd   string `json:"cmd"`
	Icon  string `json:"icon,omitempty"`
}

// DefaultFavs are shown until the user adds their own.
var DefaultFavs = []Fav{
	{"terminal", "Terminal", "kitty", "utilities-terminal"},
	{"files", "Files", "thunar", "system-file-manager"},
	{"tui", "Hyperspace TUI", "kitty -e hyperspace", "preferences-desktop"},
	{"clipboard", "Clipboard history", "clip", "edit-paste"},
	{"lock", "Lock screen", "hyprlock", "system-lock-screen"},
}

// Favs lists favorites in state order (defaults when none are set).
func (d *Desk) Favs() []Fav {
	var ids []string
	seen := map[string]bool{}
	for _, k := range d.KV.Prefix("fav.") {
		id := strings.SplitN(strings.TrimPrefix(k, "fav."), ".", 2)[0]
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return DefaultFavs
	}
	var out []Fav
	for _, id := range ids {
		f := Fav{ID: id, Label: d.Get("fav." + id + ".label"), Cmd: d.Get("fav." + id + ".cmd"), Icon: d.Get("fav." + id + ".icon")}
		if f.Cmd == "" {
			continue
		}
		if f.Label == "" {
			f.Label = id
		}
		out = append(out, f)
	}
	return out
}

// materializeFavs copies the defaults into the state before the first edit,
// so they do not vanish when the user adds or removes one.
func (d *Desk) materializeFavs(except string) {
	if len(d.KV.Prefix("fav.")) > 0 {
		return
	}
	for _, df := range DefaultFavs {
		if df.ID != except {
			d.putFav(df)
		}
	}
}

// AddFav adds or replaces a favorite.
func (d *Desk) AddFav(f Fav) error {
	if err := ValidName(f.ID); err != nil {
		return err
	}
	if strings.TrimSpace(f.Cmd) == "" {
		return fmt.Errorf("favorite needs a command")
	}
	d.materializeFavs(f.ID)
	d.putFav(f)
	return nil
}

func (d *Desk) putFav(f Fav) {
	if f.Label == "" {
		f.Label = f.ID
	}
	d.Set("fav."+f.ID+".label", f.Label)
	d.Set("fav."+f.ID+".cmd", f.Cmd)
	if f.Icon != "" {
		d.Set("fav."+f.ID+".icon", f.Icon)
	} else {
		d.Unset("fav." + f.ID + ".icon")
	}
}

// RemoveFav deletes a favorite.
func (d *Desk) RemoveFav(id string) error {
	d.materializeFavs("")
	found := false
	for _, k := range d.KV.Prefix("fav." + id + ".") {
		found = d.Unset(k) || found
	}
	if !found {
		var ids []string
		for _, f := range d.Favs() {
			ids = append(ids, f.ID)
		}
		sort.Strings(ids)
		return fmt.Errorf("no favorite '%s' (have: %s)", id, strings.Join(ids, ", "))
	}
	return nil
}

// RunDetached starts a shell command outside our process group.
func RunDetached(e *core.Env, cmd string) error {
	if e.Sandbox {
		return fmt.Errorf("nothing is started from a --home sandbox")
	}
	if e.Opt.DryRun {
		core.Would("sh -c %q", cmd)
		return nil
	}
	return startDetached("sh", "-c", cmd)
}
