// Package hypr is the modular Hyprland config: data files under
// <hypr>/hyperspace/*.lua read by loader.lua, edited here as collections.
package hypr

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

//go:embed assets/loader.lua
var LoaderLua string

// FieldKind tells forms how to read input.
type FieldKind int

const (
	FText FieldKind = iota // plain string
	FLua                   // literal: number, bool, table, or plain text → string
)

// Field is a known entry field shown in forms.
type Field struct {
	Key, Label, Hint string
	Kind             FieldKind
	Required         bool
}

// Collection is a list of entries inside a data file.
type Collection struct {
	ID     string // binds, monitors, …
	Title  string // singular, for forms
	File   string // data file name
	Path   string // key in the file's root table ("" = the root is the list)
	Key    []string
	Fields []Field
	Help   string
}

var (
	fDesc = Field{"desc", "Description", "optional note", FText, false}
)

// Collections are every list the loader understands.
var Collections = []*Collection{
	{ID: "binds", Title: "bind", File: "binds.lua", Key: []string{"keys"}, Fields: []Field{
		{"keys", "Keys", "MODS + KEY, e.g. $mainMod + SHIFT + Q, XF86AudioMute, $mainMod + mouse:272", FText, true},
		{"dsp", "Dispatcher", "exec_cmd, window.close, focus, window.move, layout, workspace.toggle_special …", FText, true},
		{"arg", "Argument", `text, number or table: "kitty", 3, { workspace = 2 }`, FLua, false},
		{"opts", "Options", "{ locked = true, repeating = true, release = true, mouse = true }", FLua, false},
		fDesc,
	}, Help: "Key bindings: `hl.bind(keys, hl.dsp.<dispatcher>(arg), opts)`."},
	{ID: "monitors", Title: "monitor", File: "monitors.lua", Key: []string{"output"}, Fields: []Field{
		{"output", "Output", "DP-1, HDMI-A-1 … (hyprctl monitors); empty string = fallback rule", FText, true},
		{"mode", "Mode", "1920x1080, 2560x1440@144, preferred, highres", FText, false},
		{"position", "Position", "0x0, auto, auto-right", FText, false},
		{"scale", "Scale", "1, 1.25, auto", FLua, false},
		fDesc,
	}, Help: "Outputs: hl.monitor(spec). Other fields: transform, vrr, bitdepth, mirror, disabled, cm …"},
	{ID: "vars", Title: "variable", File: "vars.lua", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "used as $name in other files", FText, true},
		{"value", "Value", "text it expands to", FText, true},
		fDesc,
	}, Help: "Variables: `$name` in any string of the other data files expands to the value."},
	{ID: "env", Title: "environment variable", File: "env.lua", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "UPPER_CASE", FText, true},
		{"value", "Value", "", FText, true},
		fDesc,
	}, Help: "Environment for Hyprland and everything it starts: hl.env(name, value)."},
	{ID: "autostart", Title: "autostart command", File: "autostart.lua", Key: []string{"cmd"}, Fields: []Field{
		{"cmd", "Command", "shell command run once at login", FText, true},
		fDesc,
	}, Help: "Commands run once when Hyprland starts (hl.on(\"hyprland.start\") → hl.exec_cmd)."},
	{ID: "curves", Title: "curve", File: "look.lua", Path: "curves", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "used as bezier = name in animations", FText, true},
		{"points", "Points", "{ { 0.23, 1 }, { 0.32, 1 } }", FLua, true},
		fDesc,
	}, Help: "Bezier curves: hl.curve(name, { type = \"bezier\", points = … })."},
	{ID: "animations", Title: "animation", File: "look.lua", Path: "animations", Key: []string{"leaf"}, Fields: []Field{
		{"leaf", "Leaf", "global, windows, windowsIn, fade, workspaces, layers, border …", FText, true},
		{"enabled", "Enabled", "true / false", FLua, false},
		{"speed", "Speed", "ds per frame, e.g. 4.79", FLua, false},
		{"bezier", "Curve", "default or a curve name", FText, false},
		{"style", "Style", "popin 87%, slide, fade …", FText, false},
		fDesc,
	}, Help: "Animations: hl.animation(spec)."},
	{ID: "devices", Title: "device", File: "input.lua", Path: "devices", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "device name from hyprctl devices", FText, true},
		{"sensitivity", "Sensitivity", "-1 … 1", FLua, false},
		fDesc,
	}, Help: "Per-device input settings: hl.device(spec). Other fields: accel_profile, natural_scroll, kb_layout …"},
	{ID: "gestures", Title: "gesture", File: "input.lua", Path: "gestures", Key: []string{"fingers", "direction"}, Fields: []Field{
		{"fingers", "Fingers", "3, 4", FLua, true},
		{"direction", "Direction", "horizontal, vertical, swipe, left, right, up, down, pinch …", FText, true},
		{"action", "Action", "workspace, move, resize, close, fullscreen, float, special …", FText, true},
		fDesc,
	}, Help: "Touchpad gestures: hl.gesture(spec)."},
	{ID: "window-rules", Title: "window rule", File: "rules.lua", Path: "window", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "unique rule name", FText, true},
		{"match", "Match", `{ class = "^kitty$", float = true }`, FLua, true},
		fDesc,
	}, Help: "Window rules: hl.window_rule(spec). Effects go in Other: float = true, opacity = 0.9, workspace = \"3 silent\" …"},
	{ID: "workspace-rules", Title: "workspace rule", File: "rules.lua", Path: "workspace", Key: []string{"workspace"}, Fields: []Field{
		{"workspace", "Workspace", `"1", "special:magic", "w[tv1]"`, FText, true},
		{"monitor", "Monitor", "output name", FText, false},
		fDesc,
	}, Help: "Workspace rules: hl.workspace_rule(spec). Other fields: gaps_in, gaps_out, layout, persistent, default …"},
	{ID: "layer-rules", Title: "layer rule", File: "rules.lua", Path: "layer", Key: []string{"name"}, Fields: []Field{
		{"name", "Name", "unique rule name", FText, true},
		{"match", "Match", `{ namespace = "^waybar$" }`, FLua, true},
		fDesc,
	}, Help: "Layer rules: hl.layer_rule(spec). Effects: blur = true, no_anim = true, ignore_alpha = 0.5 …"},
}

// DataFiles are the files under hyperspace/ in load order.
var DataFiles = []string{"vars.lua", "monitors.lua", "env.lua", "autostart.lua", "settings.lua", "look.lua", "input.lua", "binds.lua", "rules.lua"}

var fileHeaders = map[string]string{
	"vars.lua":      "Variables: \"$name\" in any string of the other data files expands to value.",
	"monitors.lua":  "Monitors: each entry is hl.monitor(entry). See `hyprctl monitors`.",
	"env.lua":       "Environment variables: hl.env(name, value).",
	"autostart.lua": "Commands run once at login (hl.on(\"hyprland.start\")).",
	"settings.lua":  "Options for hl.config(); `hyperspace options` lists every key.",
	"look.lua":      "Bezier curves and animations.",
	"input.lua":     "Per-device input settings and touchpad gestures.",
	"binds.lua":     "Key bindings: keys, dsp (hl.dsp.<dsp>), arg/args, opts, desc.",
	"rules.lua":     "Window, workspace and layer rules (match + effects).",
}

const commonHeader = "Hyperspace data file — plain Lua values, read by loader.lua.\n" +
	"Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:\n" +
	"use desc = \"…\". skip = true switches an entry off. Free-form Lua: ../user.lua\n"

// Header is the comment block written at the top of a data file.
func Header(file string) string { return fileHeaders[file] + "\n\n" + commonHeader }

// GetCollection finds a collection by id.
func GetCollection(id string) (*Collection, error) {
	for _, c := range Collections {
		if c.ID == id {
			return c, nil
		}
	}
	var ids []string
	for _, c := range Collections {
		ids = append(ids, c.ID)
	}
	return nil, fmt.Errorf("unknown collection '%s' (%s)", id, strings.Join(ids, ", "))
}

// Config is the loaded set of data files of one hypr dir.
type Config struct {
	Dir   string // hypr dir (with hyprland.lua)
	files map[string]*L.Value
	Errs  map[string]error
	dirty map[string]bool
}

// DataDir is <hypr>/hyperspace.
func (c *Config) DataDir() string { return filepath.Join(c.Dir, "hyperspace") }

// IsModular reports whether dir has the Hyperspace loader.
func IsModular(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "hyperspace", "loader.lua"))
	return err == nil
}

// Load reads every data file in dir. Missing files are empty; parse errors
// are kept in Errs (that file stays read-only until fixed).
func Load(dir string) (*Config, error) {
	if !IsModular(dir) {
		return nil, fmt.Errorf("%s is not a Hyperspace hypr config (no hyperspace/loader.lua) — 'hyperspace install hypr' deploys the modular layout (your files are snapshotted)", dir)
	}
	c := &Config{Dir: dir, files: map[string]*L.Value{}, Errs: map[string]error{}, dirty: map[string]bool{}}
	for _, f := range DataFiles {
		b, err := os.ReadFile(filepath.Join(c.DataDir(), f))
		if err != nil {
			c.files[f] = defaultRoot(f)
			continue
		}
		v, err := L.ParseFile(string(b))
		if err != nil {
			c.Errs[f] = err
			c.files[f] = defaultRoot(f)
			continue
		}
		if v.Kind != L.Table {
			c.Errs[f] = fmt.Errorf("must return a table")
			c.files[f] = defaultRoot(f)
			continue
		}
		c.files[f] = v
	}
	return c, nil
}

func defaultRoot(f string) *L.Value {
	v := L.NewTab()
	switch f {
	case "look.lua":
		v.T.Set("curves", L.NewTab())
		v.T.Set("animations", L.NewTab())
	case "input.lua":
		v.T.Set("devices", L.NewTab())
		v.T.Set("gestures", L.NewTab())
	case "rules.lua":
		v.T.Set("window", L.NewTab())
		v.T.Set("workspace", L.NewTab())
		v.T.Set("layer", L.NewTab())
	}
	return v
}

// Root returns the parsed root of a data file.
func (c *Config) Root(file string) *L.Value { return c.files[file] }

func (c *Config) list(col *Collection) (*L.Tab, error) {
	if err := c.Errs[col.File]; err != nil {
		return nil, fmt.Errorf("%s: %v (fix the file first)", col.File, err)
	}
	root := c.files[col.File]
	if col.Path == "" {
		return root.T, nil
	}
	v := root.T.Get(col.Path)
	if v == nil || v.Kind != L.Table {
		v = L.NewTab()
		root.T.Set(col.Path, v)
	}
	return v.T, nil
}

// Entries returns the entries of a collection (tables only).
func (c *Config) Entries(col *Collection) []*L.Tab {
	t, err := c.list(col)
	if err != nil {
		return nil
	}
	var out []*L.Tab
	for _, v := range t.List() {
		if v.Kind == L.Table {
			out = append(out, v.T)
		}
	}
	return out
}

// EntryKey is the identity of an entry ("fingers direction" for composite keys).
func EntryKey(col *Collection, e *L.Tab) string {
	var parts []string
	for _, k := range col.Key {
		parts = append(parts, e.Get(k).Text())
	}
	return strings.Join(parts, " ")
}

// Find returns the index of the entry with key (-1 if none).
func (c *Config) Find(col *Collection, key string) int {
	for i, e := range c.Entries(col) {
		if EntryKey(col, e) == key {
			return i
		}
	}
	return -1
}

// Lookup finds an entry by key, or by 1-based index ("#3").
func (c *Config) Lookup(col *Collection, key string) (int, *L.Tab, error) {
	ents := c.Entries(col)
	if strings.HasPrefix(key, "#") {
		var n int
		if _, err := fmt.Sscanf(key, "#%d", &n); err == nil && n >= 1 && n <= len(ents) {
			return n - 1, ents[n-1], nil
		}
	}
	if i := c.Find(col, key); i >= 0 {
		return i, ents[i], nil
	}
	return -1, nil, fmt.Errorf("no %s '%s'", col.Title, key)
}

// Put replaces entry idx (or appends when idx < 0). Keys must stay unique.
func (c *Config) Put(col *Collection, idx int, e *L.Tab) error {
	t, err := c.list(col)
	if err != nil {
		return err
	}
	for _, f := range col.Fields {
		if f.Required && e.Get(f.Key) == nil {
			return fmt.Errorf("%s is required", strings.ToLower(f.Label))
		}
	}
	key := EntryKey(col, e)
	if j := c.Find(col, key); j >= 0 && j != idx && col.ID != "binds" && col.ID != "autostart" {
		return fmt.Errorf("%s '%s' already exists", col.Title, key)
	}
	v := &L.Value{Kind: L.Table, T: e}
	if idx < 0 {
		t.Append(v)
	} else {
		pos := c.position(t, idx)
		if pos < 0 {
			return fmt.Errorf("entry %d out of range", idx+1)
		}
		t.Fields[pos].Val = v
	}
	c.dirty[col.File] = true
	return nil
}

// position maps an entry index to the field index in t.
func (c *Config) position(t *L.Tab, idx int) int {
	n := -1
	for i, f := range t.Fields {
		if f.Key == "" && f.Val.Kind == L.Table {
			n++
			if n == idx {
				return i
			}
		}
	}
	return -1
}

// Remove deletes entry idx.
func (c *Config) Remove(col *Collection, idx int) error {
	t, err := c.list(col)
	if err != nil {
		return err
	}
	pos := c.position(t, idx)
	if pos < 0 {
		return fmt.Errorf("entry %d out of range", idx+1)
	}
	t.Fields = append(t.Fields[:pos], t.Fields[pos+1:]...)
	c.dirty[col.File] = true
	return nil
}

// Move shifts entry idx by delta (order matters for binds and rules).
func (c *Config) Move(col *Collection, idx, delta int) (int, error) {
	t, err := c.list(col)
	if err != nil {
		return idx, err
	}
	to := idx + delta
	a, b := c.position(t, idx), c.position(t, to)
	if a < 0 || b < 0 {
		return idx, nil
	}
	t.Fields[a], t.Fields[b] = t.Fields[b], t.Fields[a]
	c.dirty[col.File] = true
	return to, nil
}

// Toggle flips skip on entry idx and returns whether it is now active.
func (c *Config) Toggle(col *Collection, idx int) (bool, error) {
	ents := c.Entries(col)
	if idx < 0 || idx >= len(ents) {
		return false, fmt.Errorf("entry %d out of range", idx+1)
	}
	e := ents[idx]
	if e.Get("skip").Truthy() {
		e.Delete("skip")
		c.dirty[col.File] = true
		return true, nil
	}
	e.Set("skip", L.Boolean(true))
	c.dirty[col.File] = true
	return false, nil
}

// Active reports whether an entry is used by the loader.
func Active(e *L.Tab) bool { return !e.Get("skip").Truthy() }

// MarkDirty flags a file for saving (used after settings edits).
func (c *Config) MarkDirty(file string) { c.dirty[file] = true }

// Dirty lists files with unsaved changes.
func (c *Config) Dirty() []string {
	var out []string
	for f := range c.dirty {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// Render returns the text of a data file as it would be saved.
func (c *Config) Render(file string) string { return L.Format(Header(file), c.files[file]) }

// Vars returns the variables (active ones) for expansion.
func (c *Config) Vars() map[string]string {
	out := map[string]string{}
	for _, e := range c.Entries(mustCollection("vars")) {
		if Active(e) {
			out[e.Get("name").Text()] = e.Get("value").Text()
		}
	}
	return out
}

func mustCollection(id string) *Collection {
	col, err := GetCollection(id)
	if err != nil {
		panic(err)
	}
	return col
}

// Expand replaces $name with known variables (unknown ones stay).
func Expand(s string, vars map[string]string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '$' && i+1 < len(s) && (s[i+1] == '_' || isAlpha(s[i+1])) {
			j := i + 1
			for j < len(s) && (s[j] == '_' || isAlpha(s[j]) || s[j] >= '0' && s[j] <= '9') {
				j++
			}
			if v, ok := vars[s[i+1:j]]; ok {
				b.WriteString(v)
				i = j - 1
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isAlpha(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// ExpandValue expands variables in every string of v (copy).
func ExpandValue(v *L.Value, vars map[string]string) *L.Value {
	c := v.Clone()
	var walk func(*L.Value)
	walk = func(x *L.Value) {
		switch x.Kind {
		case L.String:
			x.S = Expand(x.S, vars)
		case L.Table:
			for _, f := range x.T.Fields {
				walk(f.Val)
			}
		}
	}
	if c != nil {
		walk(c)
	}
	return c
}
