package core

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Package is a program the environment uses.
type Package struct {
	Name     string   `json:"name"`
	Bins     []string `json:"bins"`
	Repo     string   `json:"repo"` // repo | aur | local (no package) | user
	UsedBy   string   `json:"used_by"`
	Desc     string   `json:"description"`
	Required bool     `json:"required"`
}

// Catalog is what the shipped configs call.
var Catalog = []Package{
	{"hyprland", []string{"Hyprland", "hyprctl"}, "repo", "hypr", "Compositor (Lua config needs >= 0.57)", true},
	{"hyprpaper", []string{"hyprpaper"}, "repo", "hypr", "Wallpaper daemon (images, slideshows)", true},
	{"mpvpaper", []string{"mpvpaper"}, "aur", "wall", "Video and gif wallpapers", false},
	{"ffmpeg", []string{"ffmpeg"}, "repo", "wall", "Video thumbnails in the wallpaper picker", false},
	{"matugen", []string{"matugen"}, "repo", "theme", "Themes generated from images (theme from-image)", false},
	{"hyprlock", []string{"hyprlock"}, "repo", "hypr", "Lock screen", false},
	{"waybar", []string{"waybar"}, "repo", "waybar", "Status bar", true},
	{"dunst", []string{"dunst", "dunstctl"}, "repo", "dunst", "Notification daemon", true},
	{"rofi", []string{"rofi"}, "repo", "rofi", "Launcher and menus", true},
	{"wlogout", []string{"wlogout"}, "aur", "wlogout", "Logout / power menu", false},
	{"fuzzel", []string{"fuzzel"}, "repo", "fuzzel", "Launcher used by clip", false},
	{"cliphist", []string{"cliphist"}, "repo", "clip", "Clipboard history store", false},
	{"wl-clipboard", []string{"wl-copy"}, "repo", "clip", "Wayland clipboard tools", true},
	{"grim", []string{"grim"}, "repo", "hypr", "Screenshots", false},
	{"slurp", []string{"slurp"}, "repo", "hypr", "Region selection", false},
	{"playerctl", []string{"playerctl"}, "repo", "hypr,waybar", "Media keys", false},
	{"wireplumber", []string{"wpctl"}, "repo", "hypr", "Volume keys (wpctl)", false},
	{"brightnessctl", []string{"brightnessctl"}, "repo", "hypr", "Brightness keys", false},
	{"jq", []string{"jq"}, "repo", "hypr", "JSON in bind scripts", false},
	{"libnotify", []string{"notify-send"}, "repo", "hypr", "notify-send", false},
	{"ocr", []string{"ocr"}, "local", "hypr", "OCR script bound to ALT+F1 (not packaged)", false},
	{"kitty", []string{"kitty"}, "repo", "hypr,kitty", "Terminal ($terminal)", false},
	{"thunar", []string{"thunar"}, "repo", "hypr,thunar,gtk3", "File manager ($fileManager)", false},
	{"thorium-browser-bin", []string{"thorium"}, "aur", "hypr", "Browser ($browser)", false},
	{"featherpad", []string{"featherpad"}, "repo", "hypr,featherpad,qt6ct", "Editor ($editor)", false},
	{"qt6ct", []string{"qt6ct"}, "repo", "qt6ct", "Qt 6 colors (QT_QPA_PLATFORMTHEME=qt6ct)", false},
	{"tmux", []string{"tmux"}, "repo", "tmux", "Terminal multiplexer", false},
	{"mpv", []string{"mpv"}, "repo", "mpv", "Video player", false},
	{"btop", []string{"btop"}, "repo", "btop", "System monitor", false},
	{"cava", []string{"cava"}, "repo", "cava", "Audio visualizer", false},
	{"polkit-gnome", nil, "repo", "hypr", "Polkit agent (autostart)", false},
}

// PkgState is a package with its install state.
type PkgState struct {
	Package
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	BinsOK    bool   `json:"bins_ok"`
}

// UserPackagesFile lists extra packages tracked by the user.
func (e *Env) UserPackagesFile() string { return filepath.Join(e.Data, "packages") }

// UserPackages reads the user's extra packages ("name  # note" per line).
func (e *Env) UserPackages() []Package {
	f, err := os.Open(e.UserPackagesFile())
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Package
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		name, note, _ := strings.Cut(line, "#")
		out = append(out, Package{Name: strings.TrimSpace(name), Repo: "user", UsedBy: "you", Desc: strings.TrimSpace(note)})
	}
	return out
}

// SetUserPackage adds (or with remove, drops) a package from the user list.
func (e *Env) SetUserPackage(name, note string, remove bool) error {
	if name == "" || strings.ContainsAny(name, " \t#/") {
		return fmt.Errorf("invalid package name %q", name)
	}
	cur := e.UserPackages()
	var lines []string
	found := false
	for _, p := range cur {
		if p.Name == name {
			found = true
			if remove {
				continue
			}
			p.Desc = note
		}
		lines = append(lines, pkgLine(p))
	}
	if remove && !found {
		return fmt.Errorf("%s is not in your package list", name)
	}
	if !found && !remove {
		for _, c := range Catalog {
			if c.Name == name {
				return fmt.Errorf("%s is already tracked by Hyperspace", name)
			}
		}
		lines = append(lines, pkgLine(Package{Name: name, Desc: note}))
	}
	if err := os.MkdirAll(e.Data, 0o755); err != nil {
		return err
	}
	return os.WriteFile(e.UserPackagesFile(), []byte("# extra packages for this environment (hyperspace pkg add/forget)\n"+strings.Join(lines, "\n")+"\n"), 0o644)
}

func pkgLine(p Package) string {
	if p.Desc != "" {
		return p.Name + "  # " + p.Desc
	}
	return p.Name
}

// installedPackages maps package name → version (empty map without pacman).
func installedPackages() map[string]string {
	out := map[string]string{}
	b, err := exec.Command("pacman", "-Q").Output()
	if err != nil {
		return out
	}
	for _, l := range strings.Split(string(b), "\n") {
		if n, v, ok := strings.Cut(l, " "); ok {
			out[n] = v
		}
	}
	return out
}

// HasBin reports whether a program is on PATH.
func HasBin(b string) bool { _, err := exec.LookPath(b); return err == nil }

// Packages returns catalog + user packages with their state.
func (e *Env) Packages() []PkgState {
	inst := installedPackages()
	var out []PkgState
	for _, p := range append(append([]Package{}, Catalog...), e.UserPackages()...) {
		st := PkgState{Package: p, BinsOK: true}
		st.Version, st.Installed = inst[p.Name]
		for _, b := range p.Bins {
			if !HasBin(b) {
				st.BinsOK = false
			}
		}
		if p.Name == "polkit-gnome" {
			_, err := os.Stat("/usr/lib/polkit-gnome/polkit-gnome-authentication-agent-1")
			st.BinsOK = err == nil
		}
		if !st.Installed && p.Repo == "local" && st.BinsOK && len(p.Bins) > 0 {
			st.Installed = true
		}
		if !st.Installed && len(inst) == 0 && st.BinsOK && len(p.Bins) > 0 {
			st.Installed = true // no pacman (Nix, other distros): trust PATH
		}
		out = append(out, st)
	}
	return out
}

// AURHelper returns paru or yay when installed.
func AURHelper() string {
	for _, h := range []string{"paru", "yay"} {
		if HasBin(h) {
			return h
		}
	}
	return ""
}

// InstallCommand builds the command that installs names. Repo packages go
// through pkexec pacman (graphical password prompt, never sudo); AUR ones
// through paru/yay with pkexec as the privilege tool.
func InstallCommand(pkgs []Package) (*exec.Cmd, error) {
	var repo, aur []string
	for _, p := range pkgs {
		switch p.Repo {
		case "local":
			return nil, fmt.Errorf("%s is a local script, not a package — install it by hand", p.Name)
		case "aur":
			aur = append(aur, p.Name)
		default:
			repo = append(repo, p.Name)
		}
	}
	if len(aur) > 0 {
		h := AURHelper()
		if h == "" {
			return nil, fmt.Errorf("%s need an AUR helper (paru or yay)", strings.Join(aur, ", "))
		}
		return exec.Command(h, append([]string{"-S", "--needed", "--sudo", "pkexec"}, append(repo, aur...)...)...), nil
	}
	return exec.Command("pkexec", append([]string{"pacman", "-S", "--needed"}, repo...)...), nil
}

// CanRun reports why an install/remove command can't run here (nil = it can).
func CanRun(cmd *exec.Cmd) error {
	for _, b := range cmd.Args[:min(2, len(cmd.Args))] {
		if (b == "pacman" || b == "pkexec") && !HasBin(b) {
			return fmt.Errorf("%s not found — install the packages with your package manager", b)
		}
	}
	return nil
}

// RemoveCommand builds the command that removes names (pkexec pacman -Rns).
func RemoveCommand(names []string) *exec.Cmd {
	return exec.Command("pkexec", append([]string{"pacman", "-Rns"}, names...)...)
}

// FindPackages resolves names against catalog + user list (unknown names
// are treated as repo packages).
func (e *Env) FindPackages(names []string) []Package {
	all := append(append([]Package{}, Catalog...), e.UserPackages()...)
	var out []Package
	for _, n := range names {
		found := false
		for _, p := range all {
			if p.Name == n {
				out = append(out, p)
				found = true
				break
			}
		}
		if !found {
			out = append(out, Package{Name: n, Repo: "repo"})
		}
	}
	return out
}

// PackageInfo returns `pacman -Qi` (or -Si) output for a package.
func PackageInfo(name string) string {
	if b, err := exec.Command("pacman", "-Qi", name).Output(); err == nil {
		return string(b)
	}
	if b, err := exec.Command("pacman", "-Si", name).Output(); err == nil {
		return string(b)
	}
	return "not found in the local database or sync repos (AUR or not packaged)"
}

// MissingPackages lists packages whose programs are not available.
func (e *Env) MissingPackages() []PkgState {
	var out []PkgState
	for _, p := range e.Packages() {
		if !p.Installed || !p.BinsOK {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Required && !out[j].Required })
	return out
}
