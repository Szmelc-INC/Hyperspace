package desk

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// Role is one semantic color every renderer understands. The list is the
// contract between theme files and renderers: renderers only ask for roles,
// theme files only define roles.
type Role struct {
	Name, Desc string
	Fallback   string // another role, or a literal "#…" / number
}

// Roles in display order. Fallbacks chain, so a theme needs only bg, fg
// and accent; "auto" picks black or white for contrast with the role named
// after "on_".
var Roles = []Role{
	{"bg", "Main background (bars, menus, notifications)", ""},
	{"bg_alt", "Inputs, low urgency, secondary panels", "bg"},
	{"surface", "Raised elements, hover, selection", "bg_alt"},
	{"line", "Borders, separators", "surface"},
	{"fg", "Main text", ""},
	{"fg_dim", "Secondary text, placeholders", "fg"},
	{"accent", "Fills: active workspace, selected row", ""},
	{"on_accent", "Text on accent fills", "auto"},
	{"accent_text", "Accent as text and frames on dark", "accent"},
	{"accent_alt", "Second accent", "accent_text"},
	{"highlight", "Rare strong highlight (one or two per screen)", "accent_alt"},
	{"on_highlight", "Text on highlight", "auto"},
	{"danger", "Critical / destructive fill", "#b83a3a"},
	{"on_danger", "Text on danger fills", "auto"},
	{"danger_text", "Danger as text", "danger"},
	{"warn", "Warnings", "#d7a54a"},
	{"ok", "Success", "#5fae6e"},
	{"border_a", "Hyprland active border, gradient start", "accent_text"},
	{"border_b", "Hyprland active border, gradient end", "border_a"},
	{"border_inactive", "Hyprland inactive border", "line"},
	{"shadow", "Hyprland window shadow (unset: left alone)", ""},
	{"term_cursor", "Terminal cursor", "accent_text"},
	{"term_selection", "Terminal selection background", "surface"},
	{"term_black", "Terminal color 0", "bg_alt"},
	{"term_red", "Terminal color 1", "danger_text"},
	{"term_green", "Terminal color 2", "ok"},
	{"term_yellow", "Terminal color 3", "warn"},
	{"term_blue", "Terminal color 4", "accent_text"},
	{"term_magenta", "Terminal color 5", "accent_alt"},
	{"term_cyan", "Terminal color 6", "highlight"},
	{"term_white", "Terminal color 7", "fg"},
	{"term_bright_black", "Terminal color 8 (comments, autosuggestions)", "fg_dim"},
	{"term_bright_red", "Terminal color 9", "term_red"},
	{"term_bright_green", "Terminal color 10", "term_green"},
	{"term_bright_yellow", "Terminal color 11", "term_yellow"},
	{"term_bright_blue", "Terminal color 12", "term_blue"},
	{"term_bright_magenta", "Terminal color 13", "term_magenta"},
	{"term_bright_cyan", "Terminal color 14", "term_cyan"},
	{"term_bright_white", "Terminal color 15", "fg"},
	{"opacity", "Background opacity of menus and notifications (0–1)", "0.95"},
	{"bar_opacity", "Background opacity of the bar (0–1)", "opacity"},
	{"border_angle", "Hyprland gradient angle in degrees", "75"},
}

// Theme is a resolved palette.
type Theme struct {
	Name   string            `json:"name"`
	Desc   string            `json:"desc"`
	Origin string            `json:"origin"` // builtin | user
	Path   string            `json:"path"`
	Raw    map[string]string `json:"colors"`
}

func roleByName(n string) (Role, bool) {
	for _, r := range Roles {
		if r.Name == n {
			return r, true
		}
	}
	return Role{}, false
}

// Get resolves a role through its fallbacks ("" when unset without fallback).
func (t *Theme) Get(name string) string { return t.get(name, 0) }

func (t *Theme) get(name string, depth int) string {
	if depth > len(Roles) {
		return ""
	}
	if v := t.Raw[name]; v != "" {
		return v
	}
	r, ok := roleByName(name)
	if !ok || r.Fallback == "" {
		return ""
	}
	if r.Fallback == "auto" {
		base := t.get(strings.TrimPrefix(name, "on_"), depth+1)
		if base == "" {
			return "#ffffff"
		}
		if Luminance(base) > 0.45 {
			return "#000000"
		}
		return "#ffffff"
	}
	if strings.HasPrefix(r.Fallback, "#") || isNum(r.Fallback) {
		return r.Fallback
	}
	return t.get(r.Fallback, depth+1)
}

// Float reads a numeric role.
func (t *Theme) Float(name string) float64 {
	f, _ := strconv.ParseFloat(t.Get(name), 64)
	return f
}

func isNum(s string) bool { _, err := strconv.ParseFloat(s, 64); return err == nil }

// Validate checks required roles and color syntax.
func (t *Theme) Validate() error {
	for _, req := range []string{"bg", "fg", "accent"} {
		if t.Raw[req] == "" {
			return fmt.Errorf("theme %s: missing required color '%s'", t.Name, req)
		}
	}
	for k, v := range t.Raw {
		r, ok := roleByName(k)
		if !ok {
			return fmt.Errorf("theme %s: unknown role '%s' (see 'hyperspace theme roles')", t.Name, k)
		}
		if r.Fallback != "" && isNum(r.Fallback) || k == "opacity" || k == "bar_opacity" {
			if !isNum(v) {
				return fmt.Errorf("theme %s: %s must be a number, got %q", t.Name, k, v)
			}
			continue
		}
		if !ValidColor(v) {
			return fmt.Errorf("theme %s: %s = %q is not #rrggbb or #rrggbbaa", t.Name, k, v)
		}
	}
	return nil
}

// ── loading ───────────────────────────────────────────────────────────────

// BuiltinThemeDir ships with Hyperspace.
func BuiltinThemeDir(e *core.Env) string { return filepath.Join(e.Root, "assets", "themes") }

// UserThemeDir holds user themes (they shadow builtins of the same name).
func UserThemeDir(e *core.Env) string { return filepath.Join(e.DeskDir(), "themes") }

// ParseTheme reads a theme file ("key = value"; name/desc are metadata).
func ParseTheme(path, origin string) (*Theme, error) {
	kv, err := ReadKV(path)
	if err != nil {
		return nil, err
	}
	if len(kv.Keys()) == 0 {
		return nil, fmt.Errorf("theme file %s is empty or missing", path)
	}
	name := strings.TrimSuffix(filepath.Base(path), ".conf")
	t := &Theme{Name: name, Origin: origin, Path: path, Raw: map[string]string{}}
	for _, k := range kv.Keys() {
		v, _ := kv.Get(k)
		switch k {
		case "name":
		case "desc":
			t.Desc = v
		default:
			t.Raw[k] = strings.ToLower(v)
		}
	}
	return t, t.Validate()
}

// Themes lists builtin and user themes by name (user wins on clashes).
func Themes(e *core.Env) []*Theme {
	byName := map[string]*Theme{}
	for _, src := range []struct{ dir, origin string }{{BuiltinThemeDir(e), "builtin"}, {UserThemeDir(e), "user"}} {
		files, _ := filepath.Glob(filepath.Join(src.dir, "*.conf"))
		for _, f := range files {
			t, err := ParseTheme(f, src.origin)
			if err != nil {
				continue
			}
			byName[t.Name] = t
		}
	}
	out := make([]*Theme, 0, len(byName))
	for _, n := range sortedKeys(byName) {
		out = append(out, byName[n])
	}
	return out
}

// LoadTheme finds a theme by name or path.
func LoadTheme(e *core.Env, name string) (*Theme, error) {
	if strings.Contains(name, "/") {
		return ParseTheme(e.Expand(name), "user")
	}
	for _, dir := range []struct{ d, o string }{{UserThemeDir(e), "user"}, {BuiltinThemeDir(e), "builtin"}} {
		p := filepath.Join(dir.d, name+".conf")
		if _, err := os.Stat(p); err == nil {
			return ParseTheme(p, dir.o)
		}
	}
	var names []string
	for _, t := range Themes(e) {
		names = append(names, t.Name)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("unknown theme '%s' (available: %s)", name, strings.Join(names, ", "))
}

// FormatTheme writes a theme file with every role (resolved values commented
// when they come from a fallback), ready for hand editing.
func FormatTheme(t *Theme, name, desc string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Hyperspace theme. Colors: #rrggbb or #rrggbbaa. Unset roles fall back\n")
	fmt.Fprintf(&b, "# (see 'hyperspace theme roles'). Apply: hyperspace theme use %s\n", name)
	fmt.Fprintf(&b, "name = %s\n", name)
	if desc != "" {
		fmt.Fprintf(&b, "desc = %s\n", desc)
	}
	for _, r := range Roles {
		v := t.Raw[r.Name]
		if v != "" {
			fmt.Fprintf(&b, "%-16s = %s\n", r.Name, v)
		} else if g := t.Get(r.Name); g != "" {
			fmt.Fprintf(&b, "# %-14s = %s\n", r.Name, g)
		} else {
			fmt.Fprintf(&b, "# %-14s =\n", r.Name)
		}
	}
	return b.String()
}

// ── colors ────────────────────────────────────────────────────────────────

// ValidColor accepts #rgb, #rrggbb and #rrggbbaa.
func ValidColor(s string) bool {
	if !strings.HasPrefix(s, "#") {
		return false
	}
	h := s[1:]
	if len(h) != 3 && len(h) != 6 && len(h) != 8 {
		return false
	}
	_, err := strconv.ParseUint(h, 16, 64)
	return err == nil
}

// RGBA splits a color into 0–255 channels and alpha 0–1.
func RGBA(s string) (r, g, b int, a float64) {
	h := strings.TrimPrefix(strings.ToLower(s), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) < 6 {
		return 0, 0, 0, 1
	}
	p := func(x string) int { v, _ := strconv.ParseUint(x, 16, 8); return int(v) }
	r, g, b, a = p(h[0:2]), p(h[2:4]), p(h[4:6]), 1
	if len(h) == 8 {
		a = float64(p(h[6:8])) / 255
	}
	return
}

// Hex6 is "#rrggbb" (alpha dropped).
func Hex6(s string) string {
	r, g, b, _ := RGBA(s)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// Hex8 is "rrggbbaa" with the color's own alpha times mul.
func Hex8(s string, mul float64) string {
	r, g, b, a := RGBA(s)
	return fmt.Sprintf("%02x%02x%02x%02x", r, g, b, alphaByte(a*mul))
}

func alphaByte(a float64) int {
	return int(math.Round(math.Max(0, math.Min(1, a)) * 255))
}

// CSS is #rrggbb for opaque colors, rgba(r, g, b, a) otherwise.
func CSS(s string, mul float64) string {
	r, g, b, a := RGBA(s)
	a *= mul
	if a >= 0.999 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", r, g, b, strconv.FormatFloat(math.Round(a*100)/100, 'f', -1, 64))
}

// HyprRGBA is Hyprland's "rgba(rrggbbaa)".
func HyprRGBA(s string) string { return "rgba(" + Hex8(s, 1) + ")" }

// HyprARGB is Hyprland's numeric 0xAARRGGBB.
func HyprARGB(s string) string {
	r, g, b, a := RGBA(s)
	return fmt.Sprintf("0x%02x%02x%02x%02x", alphaByte(a), r, g, b)
}

// Luminance is the relative luminance 0–1.
func Luminance(s string) float64 {
	r, g, b, _ := RGBA(s)
	lin := func(c int) float64 {
		v := float64(c) / 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// Swatch is a truecolor block for terminals ("" without color).
func Swatch(s string, color bool) string {
	if !color || !ValidColor(s) {
		return ""
	}
	r, g, b, _ := RGBA(s)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm    \x1b[0m", r, g, b)
}
