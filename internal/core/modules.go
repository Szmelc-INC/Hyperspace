package core

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Module is one component of the environment.
type Module struct {
	Name string
	Src  string // path in the repo tree
	Base string // cfg | bin | wall
	Dst  string // name under the base dir
	Desc string
	// Reload is how a running component picks up changes ("" = nothing to do).
	Reload string
	// Main is the file `edit` opens, relative to the module.
	Main string
}

// Modules is the fixed list of components, in display order.
var Modules = []Module{
	{"hypr", "config/hypr", "cfg", "hypr", "Hyprland (modular Lua config), hyprlock, hyprpaper, scripts", "hyprctl reload", "hyprland.lua"},
	{"waybar", "config/waybar", "cfg", "waybar", "Status bar, styles and helper scripts", "SIGUSR2", "config"},
	{"dunst", "config/dunst", "cfg", "dunst", "Notification daemon", "dunstctl reload", "dunstrc"},
	{"rofi", "config/rofi", "cfg", "rofi", "Launcher, themes, power/wifi/bluetooth menus", "", "config.rasi"},
	{"wlogout", "config/wlogout", "cfg", "wlogout", "Logout / power menu", "", "layout"},
	{"fuzzel", "config/fuzzel", "cfg", "fuzzel", "Fuzzy launcher (used by clip)", "", "fuzzel.ini"},
	{"kitty", "config/kitty", "cfg", "kitty", "Terminal: config, kittens (search, diff colors), menu scripts", "SIGUSR1", "kitty.conf"},
	{"tmux", "config/tmux", "cfg", "tmux", "tmux look (status, borders); loaded after ~/.tmux.conf", "tmux source-file", "tmux.conf"},
	{"mpv", "config/mpv", "cfg", "mpv", "Video player: config, keys, OSD/OSC colors", "", "mpv.conf"},
	{"featherpad", "config/featherpad", "cfg", "featherpad", "Editor syntax colors (window colors come from qt6ct)", "", "fp_dark_syntax_colors.conf"},
	{"thunar", "config/Thunar", "cfg", "Thunar", "File manager custom actions (colors come from gtk3)", "", "uca.xml"},
	{"gtk3", "config/gtk-3.0", "cfg", "gtk-3.0", "GTK 3 colors (Thunar and other GTK 3 apps)", "", "gtk.css"},
	{"gtk4", "config/gtk-4.0", "cfg", "gtk-4.0", "GTK 4 / libadwaita colors", "", "gtk.css"},
	{"qt5ct", "config/qt5ct", "cfg", "qt5ct", "Qt 5 color scheme (qt5ct)", "", "colors/hyperspace.conf"},
	{"qt6ct", "config/qt6ct", "cfg", "qt6ct", "Qt 6 color scheme (qt6ct: FeatherPad and other Qt apps)", "", "colors/hyperspace.conf"},
	{"btop", "config/btop", "cfg", "btop", "System monitor theme", "", "themes/hyperspace.theme"},
	{"cava", "config/cava", "cfg", "cava", "Audio visualizer colors (theme)", "SIGUSR2", "themes/hyperspace"},
	{"dircolors", "config/dircolors", "cfg", "dircolors", "ls/eza file colors (LS_COLORS, read by msh)", "", "hyperspace"},
	{"clip", "bin/clip", "bin", "clip", "Clipboard history picker (cliphist + fuzzel)", "", "."},
	{"wallpapers", "assets/wallpapers", "wall", ".", "Wallpapers referenced by hyprpaper", "", ""},
}

// ModuleNames lists module names in order.
func ModuleNames() []string {
	out := make([]string, len(Modules))
	for i, m := range Modules {
		out[i] = m.Name
	}
	return out
}

// GetModule finds a module by name.
func GetModule(name string) (Module, error) {
	for _, m := range Modules {
		if m.Name == name {
			return m, nil
		}
	}
	return Module{}, fmt.Errorf("unknown module '%s' (see 'hyperspace list')", name)
}

// SelectModules returns the named modules, or all of them when names is empty.
func SelectModules(names []string) ([]Module, error) {
	if len(names) == 0 {
		return Modules, nil
	}
	var out []Module
	for _, n := range names {
		m, err := GetModule(n)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// Target is where the module lives on the system.
func (e *Env) Target(m Module) string {
	switch m.Base {
	case "bin":
		return filepath.Join(e.BinBase, m.Dst)
	case "wall":
		return e.WallBase
	}
	return filepath.Join(e.CfgBase, m.Dst)
}

// Source is where module files come from: the repo tree or a profile.
type Source struct {
	Name    string // "repo" or "profile:<name>"
	Dir     string
	Profile bool
}

// RepoSource is the Hyperspace tree.
func (e *Env) RepoSource() Source { return Source{Name: "repo", Dir: e.Root} }

// Path is the module's location inside the source.
func (s Source) Path(m Module) string {
	if s.Profile {
		return filepath.Join(s.Dir, "files", m.Name)
	}
	return filepath.Join(s.Dir, m.Src)
}

// junk is skipped when scanning live dirs (editor backups, archives, old copies).
func junk(name string) bool {
	switch {
	case strings.HasSuffix(name, "~"), strings.Contains(name, ".bak"), strings.HasSuffix(name, ".zip"),
		name == "nohup.out", strings.Contains(name, "BACK"), strings.HasSuffix(name, ".old"),
		strings.Contains(name, ".pre-"), strings.Contains(name, ".autogen-"), strings.HasSuffix(name, ".swp"):
		return true
	}
	return false
}

// ListFiles returns files under p relative to it ("." when p is a file), sorted.
// With skipJunk, backup/archive leftovers are ignored.
func ListFiles(p string, skipJunk bool) []string {
	st, err := os.Stat(p)
	if err != nil {
		return nil
	}
	if !st.IsDir() {
		return []string{"."}
	}
	var out []string
	filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), "~") || (skipJunk && junk(d.Name())) {
			return nil
		}
		rel, _ := filepath.Rel(p, path)
		out = append(out, rel)
		return nil
	})
	sort.Strings(out)
	return out
}

// Pair is the source and destination of one module file.
func Pair(srcBase, dstBase, rel string) (string, string) {
	if rel == "." {
		return srcBase, dstBase
	}
	return filepath.Join(srcBase, rel), filepath.Join(dstBase, rel)
}

// File states.
const (
	StOK       = "ok"
	StModified = "modified"
	StMissing  = "missing"
	StLinked   = "linked"
)

// FileState compares a source file with its destination.
func FileState(src, dst string) string {
	if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		a, e1 := filepath.EvalSymlinks(dst)
		b, e2 := filepath.EvalSymlinks(src)
		if e1 == nil && e2 == nil && a == b {
			return StLinked
		}
	}
	if _, err := os.Stat(dst); err != nil {
		return StMissing
	}
	if sameContent(src, dst) {
		return StOK
	}
	return StModified
}

func sameContent(a, b string) bool {
	x, err1 := os.ReadFile(a)
	y, err2 := os.ReadFile(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// Change is one file that differs.
type Change struct {
	File  string `json:"file"`
	State string `json:"state"`
}

// ModStatus summarizes a module.
type ModStatus struct {
	Name     string   `json:"name"`
	OK       int      `json:"ok"`
	Modified int      `json:"modified"`
	Missing  int      `json:"missing"`
	Linked   int      `json:"linked"`
	Changes  []Change `json:"changes"`
}

// Dirty reports whether anything differs.
func (s ModStatus) Dirty() bool { return s.Modified+s.Missing > 0 }

// Status compares a module in src with the live system.
func (e *Env) Status(src Source, m Module) ModStatus {
	st := ModStatus{Name: m.Name, Changes: []Change{}}
	base, dst := src.Path(m), e.Target(m)
	for _, rel := range ListFiles(base, false) {
		s, d := Pair(base, dst, rel)
		if skipGenerated(m, rel, d) {
			st.OK++
			continue
		}
		switch FileState(s, d) {
		case StOK:
			st.OK++
		case StLinked:
			st.Linked++
		case StMissing:
			st.Missing++
			st.Changes = append(st.Changes, Change{rel, StMissing})
		case StModified:
			st.Modified++
			st.Changes = append(st.Changes, Change{rel, StModified})
		}
	}
	return st
}

// Untracked lists live files of a config module that the source does not have.
func (e *Env) Untracked(src Source, m Module) []string {
	if m.Base != "cfg" {
		return nil
	}
	base := src.Path(m)
	var out []string
	for _, rel := range ListFiles(e.Target(m), true) {
		if IsGenerated(m, rel) || IsIgnored(m, rel) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(base, rel)); err != nil {
			out = append(out, rel)
		}
	}
	return out
}
