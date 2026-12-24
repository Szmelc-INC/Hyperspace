package hypr

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

// Setting is one leaf of settings.lua, e.g. general.gaps_in = 2.
type Setting struct {
	Path  string
	Value *L.Value
}

// Option is a known hl.config key from Hyprland's API stubs.
type Option struct {
	Path string
	Type string
	Desc string
}

// StubsPath is where Hyprland ships its Lua API definitions
// (HYPERSPACE_STUBS overrides it).
var StubsPath = firstSet(os.Getenv("HYPERSPACE_STUBS"), "/usr/share/hypr/stubs/hl.meta.lua")

func firstSet(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var catalog []Option
var catalogLoaded bool

// Options returns every hl.config key known to the installed Hyprland.
func Options() []Option {
	if catalogLoaded {
		return catalog
	}
	catalogLoaded = true
	f, err := os.Open(StubsPath)
	if err != nil {
		return nil
	}
	defer f.Close()
	classes := map[string][][2]string{}
	cur := ""
	classRe := regexp.MustCompile(`^---@class (\S+)`)
	fieldRe := regexp.MustCompile(`^---@field (\w+)\??\s+(.+)$`)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		if m := classRe.FindStringSubmatch(l); m != nil {
			cur = m[1]
			continue
		}
		if !strings.HasPrefix(l, "---@") {
			cur = ""
			continue
		}
		if m := fieldRe.FindStringSubmatch(l); m != nil && strings.HasPrefix(cur, "HL.ConfigOpt") {
			classes[cur] = append(classes[cur], [2]string{m[1], strings.TrimSpace(m[2])})
		}
	}
	var walk func(class, prefix string)
	walk = func(class, prefix string) {
		for _, fld := range classes[class] {
			p := fld[0]
			if prefix != "" {
				p = prefix + "." + fld[0]
			}
			if _, ok := classes[fld[1]]; ok {
				walk(fld[1], p)
				continue
			}
			catalog = append(catalog, Option{Path: p, Type: fld[1], Desc: optionDocs[p]})
		}
	}
	walk("HL.ConfigOpt", "")
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].Path < catalog[j].Path })
	return catalog
}

// FindOption returns the catalog entry for a path.
func FindOption(path string) (Option, bool) {
	for _, o := range Options() {
		if o.Path == path {
			return o, true
		}
	}
	return Option{Path: path, Desc: optionDocs[path]}, false
}

// isLeafTable decides whether a table in settings.lua is a value (gradient,
// gap box, list) rather than a nested section.
func isLeafTable(path string, v *L.Value) bool {
	if _, ok := FindOption(path); ok && len(Options()) > 0 {
		return true
	}
	if v.T.IsList() || v.T.Get("colors") != nil {
		return true
	}
	for _, k := range []string{"top", "right", "bottom", "left"} {
		if v.T.Get(k) != nil {
			return true
		}
	}
	return false
}

// Settings flattens settings.lua into leaves in file order.
func (c *Config) Settings() []Setting {
	var out []Setting
	var walk func(t *L.Tab, prefix string)
	walk = func(t *L.Tab, prefix string) {
		for _, f := range t.Fields {
			if f.Key == "" {
				continue
			}
			p := f.Key
			if prefix != "" {
				p = prefix + "." + f.Key
			}
			if f.Val.Kind == L.Table && !isLeafTable(p, f.Val) {
				walk(f.Val.T, p)
				continue
			}
			out = append(out, Setting{p, f.Val})
		}
	}
	if root := c.files["settings.lua"]; root != nil && c.Errs["settings.lua"] == nil {
		walk(root.T, "")
	}
	return out
}

// GetSetting returns the value at path (nil when unset).
func (c *Config) GetSetting(path string) *L.Value {
	t := c.files["settings.lua"].T
	parts := strings.Split(path, ".")
	for i, p := range parts {
		v := t.Get(p)
		if v == nil {
			return nil
		}
		if i == len(parts)-1 {
			return v
		}
		if v.Kind != L.Table {
			return nil
		}
		t = v.T
	}
	return nil
}

func validPath(path string) error {
	if path == "" {
		return fmt.Errorf("empty option name")
	}
	for _, p := range strings.Split(path, ".") {
		if !L.IsIdent(p) {
			return fmt.Errorf("invalid option name %q", path)
		}
	}
	return nil
}

// SetSetting stores value at path, creating sections as needed.
func (c *Config) SetSetting(path string, v *L.Value) error {
	if err := c.Errs["settings.lua"]; err != nil {
		return fmt.Errorf("settings.lua: %v (fix the file first)", err)
	}
	if err := validPath(path); err != nil {
		return err
	}
	t := c.files["settings.lua"].T
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		next := t.Get(p)
		if next == nil || next.Kind != L.Table {
			next = L.NewTab()
			t.Set(p, next)
		}
		t = next.T
	}
	t.Set(parts[len(parts)-1], v)
	c.dirty["settings.lua"] = true
	return nil
}

// UnsetSetting removes path and empty parent sections.
func (c *Config) UnsetSetting(path string) error {
	if err := c.Errs["settings.lua"]; err != nil {
		return fmt.Errorf("settings.lua: %v (fix the file first)", err)
	}
	parts := strings.Split(path, ".")
	var chain []*L.Tab
	t := c.files["settings.lua"].T
	for _, p := range parts[:len(parts)-1] {
		v := t.Get(p)
		if v == nil || v.Kind != L.Table {
			return fmt.Errorf("%s is not set", path)
		}
		chain = append(chain, t)
		t = v.T
	}
	if !t.Delete(parts[len(parts)-1]) {
		return fmt.Errorf("%s is not set", path)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		child := chain[i].Get(parts[i])
		if child != nil && child.Kind == L.Table && len(child.T.Fields) == 0 {
			chain[i].Delete(parts[i])
		}
	}
	c.dirty["settings.lua"] = true
	return nil
}

// ParseInput turns what a user typed into a value. Literals (numbers,
// true/false, "quoted", { tables }) are parsed; anything else is a string.
// typ (from the option catalog) steers booleans and numbers.
func ParseInput(s, typ string) (*L.Value, error) {
	t := strings.TrimSpace(s)
	switch strings.ToLower(t) {
	case "true", "yes", "on":
		if typ == "" || strings.Contains(typ, "boolean") {
			return L.Boolean(true), nil
		}
	case "false", "no", "off":
		if typ == "" || strings.Contains(typ, "boolean") {
			return L.Boolean(false), nil
		}
	}
	if t == "" {
		return L.Str(""), nil
	}
	if t[0] == '{' || t[0] == '"' || t[0] == '\'' || strings.HasPrefix(t, "[[") {
		return L.ParseValue(t)
	}
	if _, err := strconv.ParseFloat(t, 64); err == nil && typ != "string" {
		return L.Num(t), nil
	}
	if strings.HasPrefix(strings.ToLower(t), "0x") {
		if _, err := strconv.ParseUint(t[2:], 16, 64); err == nil {
			return L.Num(t), nil
		}
	}
	return L.Str(s), nil
}

// optionDocs are short descriptions of the most used options.
var optionDocs = map[string]string{
	"general.gaps_in":                "Gaps between windows (px)",
	"general.gaps_out":               "Gaps between windows and monitor edges (px)",
	"general.border_size":            "Window border width (px)",
	"general.col.active_border":      "Border color of the focused window (color or gradient)",
	"general.col.inactive_border":    "Border color of other windows",
	"general.layout":                 "Tiling layout: dwindle, master, scrolling",
	"general.resize_on_border":       "Resize windows by dragging their border",
	"general.allow_tearing":          "Allow tearing for games (needs a window rule too)",
	"decoration.rounding":            "Corner radius (px)",
	"decoration.rounding_power":      "Curve of the rounded corners (2 = circle)",
	"decoration.active_opacity":      "Opacity of the focused window",
	"decoration.inactive_opacity":    "Opacity of unfocused windows",
	"decoration.dim_inactive":        "Dim unfocused windows",
	"decoration.shadow.enabled":      "Draw window shadows",
	"decoration.shadow.range":        "Shadow size (px)",
	"decoration.shadow.color":        "Shadow color (0xAARRGGBB or rgba())",
	"decoration.blur.enabled":        "Blur behind transparent windows",
	"decoration.blur.size":           "Blur radius",
	"decoration.blur.passes":         "Blur passes (quality vs. cost)",
	"decoration.blur.vibrancy":       "Color saturation of the blur",
	"animations.enabled":             "Master switch for animations",
	"input.kb_layout":                "Keyboard layout(s), e.g. pl or us,pl",
	"input.kb_variant":               "Layout variant",
	"input.kb_options":               "XKB options, e.g. grp:alt_shift_toggle,caps:escape",
	"input.follow_mouse":             "Focus follows mouse: 0 off, 1 always, 2 click, 3 separate",
	"input.sensitivity":              "Mouse sensitivity, -1 … 1",
	"input.accel_profile":            "adaptive, flat or custom",
	"input.repeat_rate":              "Key repeat rate (per second)",
	"input.repeat_delay":             "Key repeat delay (ms)",
	"input.touchpad.natural_scroll":  "Natural (reversed) touchpad scrolling",
	"input.touchpad.tap-to-click":    "Tap to click",
	"dwindle.preserve_split":         "Keep split direction when windows move",
	"dwindle.pseudotile":             "Enable pseudo-tiling",
	"master.new_status":              "Where new windows go: master, slave, inherit",
	"misc.force_default_wallpaper":   "-1 random, 0/1/2 a Hyprland wallpaper",
	"misc.disable_hyprland_logo":     "Hide the Hyprland logo/anime girl background",
	"misc.disable_splash_rendering":  "Hide the splash text",
	"misc.vfr":                       "Variable frame rate (saves power)",
	"cursor.no_hardware_cursors":     "Software cursors (fixes some GPUs)",
	"cursor.inactive_timeout":        "Hide the cursor after N seconds idle",
	"xwayland.force_zero_scaling":    "Let XWayland apps scale themselves",
	"render.direct_scanout":          "Direct scanout for fullscreen apps",
	"binds.workspace_back_and_forth": "Pressing the current workspace key returns to the previous one",
	"group.groupbar.enabled":         "Show the group tab bar",
	"ecosystem.no_update_news":       "Do not show the update news window",
	"ecosystem.no_donation_nag":      "Do not show the donation popup",
}
