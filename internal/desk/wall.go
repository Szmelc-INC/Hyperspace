package desk

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// Media kinds.
const (
	KindImage = "image"
	KindVideo = "video"
	KindDir   = "dir"
)

var (
	imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".jxl": true, ".bmp": true}
	videoExt = map[string]bool{".mp4": true, ".webm": true, ".mkv": true, ".mov": true, ".avi": true, ".m4v": true, ".gif": true}
	// wall.<x> keys that are settings, not monitors
	wallSettings = map[string]bool{"dirs": true, "mpv": true, "autopause": true, "layer": true, "splash": true}
	// Fits hyprpaper understands.
	Fits = []string{"cover", "contain", "tile", "fill"}
	// Orders for directory slideshows.
	Orders = []string{"default", "random", "random-shuffle", "ascending", "descending", "newest", "oldest"}
)

// MediaKind classifies a path by extension ("" = not a wallpaper).
func MediaKind(p string) string {
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return KindDir
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch {
	case imageExt[ext]:
		return KindImage
	case videoExt[ext]:
		return KindVideo
	}
	return ""
}

// Wall is one assignment: monitor "*" is every monitor without its own.
type Wall struct {
	Monitor string `json:"monitor"`
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Fit     string `json:"fit,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
	Order   string `json:"order,omitempty"`
	Mpv     string `json:"mpv,omitempty"`
}

// Walls lists assignments ("*" first, then by monitor name).
func (d *Desk) Walls() []Wall {
	mons := map[string]bool{}
	for k := range d.allKeys("wall.") {
		rest := strings.TrimPrefix(k, "wall.")
		mon, _, _ := strings.Cut(rest, ".")
		if !wallSettings[mon] && mon != "" {
			mons[mon] = true
		}
	}
	names := sortedKeys(mons)
	sort.SliceStable(names, func(i, j int) bool { return names[i] == "*" && names[j] != "*" })
	var out []Wall
	for _, m := range names {
		p := d.Get("wall." + m)
		if p == "" {
			continue
		}
		w := Wall{Monitor: m, Path: p, Kind: MediaKind(d.Expand(p)),
			Fit: d.Get("wall." + m + ".fit"), Order: d.Get("wall." + m + ".order"), Mpv: d.Get("wall." + m + ".mpv")}
		w.Timeout, _ = strconv.Atoi(d.Get("wall." + m + ".timeout"))
		out = append(out, w)
	}
	return out
}

// allKeys merges state keys and defaults with a prefix.
func (d *Desk) allKeys(prefix string) map[string]bool {
	out := map[string]bool{}
	for k := range Defaults {
		if strings.HasPrefix(k, prefix) {
			out[k] = true
		}
	}
	for _, k := range d.KV.Prefix(prefix) {
		out[k] = true
	}
	return out
}

// WallFor resolves the wallpaper of a monitor (its own, else "*").
func (d *Desk) WallFor(mon string) (Wall, bool) {
	var def *Wall
	for _, w := range d.Walls() {
		w := w
		if w.Monitor == mon {
			return w, true
		}
		if w.Monitor == "*" {
			def = &w
		}
	}
	if def != nil {
		return *def, true
	}
	return Wall{}, false
}

// SetWall assigns a path to a monitor ("" or "all" = "*"), clearing the
// per-monitor options that do not apply to the new kind.
func (d *Desk) SetWall(mon, path string) error {
	if mon == "" || mon == "all" {
		mon = "*"
	}
	if strings.Contains(mon, ".") || wallSettings[mon] {
		return fmt.Errorf("invalid monitor name '%s'", mon)
	}
	abs := d.Expand(path)
	if strings.ContainsAny(abs, ",\n") {
		return fmt.Errorf("%s: commas and newlines in wallpaper paths break hyprpaper (rename the file)", path)
	}
	kind := MediaKind(abs)
	if kind == "" {
		return fmt.Errorf("%s: not an image, video, gif or folder", path)
	}
	if !exists(abs) {
		return fmt.Errorf("%s: no such file", path)
	}
	d.Set("wall."+mon, d.Env.Tilde(abs))
	if kind != KindDir {
		d.Unset("wall." + mon + ".timeout")
		d.Unset("wall." + mon + ".order")
	}
	return nil
}

// ClearWall removes a monitor's assignment and its options.
func (d *Desk) ClearWall(mon string) bool {
	if mon == "" || mon == "all" {
		mon = "*"
	}
	changed := false
	for _, k := range d.KV.Prefix("wall." + mon) {
		if k == "wall."+mon || strings.HasPrefix(k, "wall."+mon+".") {
			changed = d.Unset(k) || changed
		}
	}
	return changed
}

// RenderHyprpaper writes the image and slideshow assignments; videos are
// played by mpvpaper on top, so they get no hyprpaper block.
func (d *Desk) RenderHyprpaper() string {
	var b strings.Builder
	b.WriteString(header("#", "the wall.* keys of the desktop state") + "# Set with: hyperspace wall set <file|folder> [--monitor NAME]\n\n")
	b.WriteString("ipc = true\n")
	fmt.Fprintf(&b, "splash = %v\n", d.KV.Bool("wall.splash", Defaults["wall.splash"] == "yes"))
	for _, w := range d.Walls() {
		if w.Kind != KindImage && w.Kind != KindDir {
			continue
		}
		mon := w.Monitor
		if mon == "*" {
			mon = ""
		}
		fmt.Fprintf(&b, "\nwallpaper {\n    monitor = %s\n    path = %s\n", mon, w.Path)
		if w.Fit != "" {
			fmt.Fprintf(&b, "    fit_mode = %s\n", w.Fit)
		}
		if w.Kind == KindDir {
			if w.Timeout > 0 {
				fmt.Fprintf(&b, "    timeout = %d\n", w.Timeout)
			}
			if w.Order != "" {
				fmt.Fprintf(&b, "    order = %s\n", w.Order)
			}
		}
		b.WriteString("}\n")
	}
	return b.String()
}

// ── monitors ──────────────────────────────────────────────────────────────

// Monitor is a connected output.
type Monitor struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Focused     bool   `json:"focused"`
}

// Monitors asks Hyprland (none in a sandbox or without Hyprland).
func Monitors(e *core.Env) []Monitor {
	if e.Sandbox {
		if v := os.Getenv("HYPERSPACE_MONITORS"); v != "" { // tests
			var out []Monitor
			for _, n := range strings.Split(v, ",") {
				out = append(out, Monitor{Name: n, Width: 1920, Height: 1080})
			}
			return out
		}
		return nil
	}
	b, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return nil
	}
	var out []Monitor
	if json.Unmarshal(b, &out) != nil {
		return nil
	}
	return out
}

// ── library ───────────────────────────────────────────────────────────────

// Dirs are the folders the picker scans.
func (d *Desk) Dirs() []string {
	var out []string
	for _, p := range strings.Split(d.Get("wall.dirs"), ":") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, d.Expand(p))
		}
	}
	return out
}

// Library lists wallpaper files under the dirs (no recursion into the
// "_files" folders saved web pages leave behind), newest first.
func (d *Desk) Library(kind string) []string {
	type item struct {
		p string
		t time.Time
	}
	var items []item
	seen := map[string]bool{}
	for _, dir := range d.Dirs() {
		filepath.WalkDir(dir, func(p string, de fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if de.IsDir() {
				if p != dir && (strings.HasPrefix(de.Name(), ".") || strings.HasSuffix(de.Name(), "_files")) {
					return filepath.SkipDir
				}
				return nil
			}
			k := MediaKind(p)
			if k == "" || (kind != "" && k != kind) || seen[p] {
				return nil
			}
			seen[p] = true
			info, _ := de.Info()
			var t time.Time
			if info != nil {
				t = info.ModTime()
			}
			items = append(items, item{p, t})
			return nil
		})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].t.After(items[j].t) })
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.p
	}
	return out
}

// Thumb returns an icon path for the picker: the image itself, or a cached
// ffmpeg frame for videos ("" when it cannot be made).
func (d *Desk) Thumb(p string) string {
	if MediaKind(p) == KindImage {
		return p
	}
	st, err := os.Stat(p)
	if err != nil {
		return ""
	}
	sum := sha1.Sum([]byte(p + st.ModTime().String()))
	out := filepath.Join(d.Env.CacheDir(), "thumbs", hex.EncodeToString(sum[:8])+".png")
	if exists(out) {
		return out
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return ""
	}
	os.MkdirAll(filepath.Dir(out), 0o755)
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-ss", "1", "-i", p, "-frames:v", "1", "-vf", "scale=320:-1", out)
	if cmd.Run() != nil {
		// clips shorter than a second
		exec.Command("ffmpeg", "-loglevel", "error", "-y", "-i", p, "-frames:v", "1", "-vf", "scale=320:-1", out).Run()
	}
	if exists(out) {
		return out
	}
	return ""
}

// ── live apply ────────────────────────────────────────────────────────────

func (d *Desk) pidFile(mon string) string {
	return filepath.Join(d.Env.State, "mpvpaper", mon+".pid")
}

// ownPid returns the pid of the mpvpaper we started for mon (0 if none alive).
func (d *Desk) ownPid(mon string) int {
	b, err := os.ReadFile(d.pidFile(mon))
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if pid <= 0 {
		return 0
	}
	comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil || strings.TrimSpace(string(comm)) != "mpvpaper" {
		return 0
	}
	return pid
}

// Players lists monitors with a running mpvpaper started by Hyperspace.
func (d *Desk) Players() map[string]int {
	out := map[string]int{}
	files, _ := filepath.Glob(filepath.Join(d.Env.State, "mpvpaper", "*.pid"))
	for _, f := range files {
		mon := strings.TrimSuffix(filepath.Base(f), ".pid")
		if pid := d.ownPid(mon); pid > 0 {
			out[mon] = pid
		}
	}
	return out
}

func (d *Desk) stopPlayer(mon string) {
	if pid := d.ownPid(mon); pid > 0 {
		syscall.Kill(pid, syscall.SIGTERM)
	}
	os.Remove(d.pidFile(mon))
}

func (d *Desk) startPlayer(mon string, w Wall) error {
	args := []string{}
	if d.KV.Bool("wall.autopause", Defaults["wall.autopause"] == "yes") {
		args = append(args, "-p")
	}
	if l := d.Get("wall.layer"); l != "" {
		args = append(args, "-l", l)
	}
	opts := strings.TrimSpace(d.Get("wall.mpv") + " " + w.Mpv)
	if opts != "" {
		args = append(args, "-o", opts)
	}
	args = append(args, mon, d.Expand(w.Path))
	cmd := exec.Command("mpvpaper", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(d.pidFile(mon)), 0o755)
	os.WriteFile(d.pidFile(mon), []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644)
	go cmd.Wait()
	return nil
}

func running(name string) bool { return exec.Command("pgrep", "-x", name).Run() == nil }

func startDetached(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// ApplyWalls makes the running session show the state: hyprpaper via IPC
// (restarted when IPC fails or a folder slideshow is involved), one mpvpaper
// per video monitor. It returns one line per action. hyprpaperChanged tells
// whether the rendered hyprpaper.conf differs from before.
func (d *Desk) ApplyWalls(hyprpaperChanged bool) ([]string, error) {
	if d.Env.Sandbox {
		return []string{"skipped (sandbox)"}, nil
	}
	var log []string
	do := func(f string, a ...any) { log = append(log, fmt.Sprintf(f, a...)) }
	mons := Monitors(d.Env)
	if len(mons) == 0 {
		return nil, fmt.Errorf("no monitors from hyprctl (is Hyprland running?)")
	}
	needPaper, needRestart := false, false
	for _, m := range mons {
		w, ok := d.WallFor(m.Name)
		if !ok {
			continue
		}
		if w.Kind == KindImage || w.Kind == KindDir {
			needPaper = true
			if w.Kind == KindDir && hyprpaperChanged {
				needRestart = true
			}
		}
	}
	if d.Env.Opt.DryRun {
		for _, m := range mons {
			if w, ok := d.WallFor(m.Name); ok {
				core.Would("%s on %s (%s)", d.Env.Tilde(d.Expand(w.Path)), m.Name, w.Kind)
			}
		}
		return log, nil
	}
	paperUp := running("hyprpaper")
	switch {
	case needPaper && (!paperUp || needRestart):
		if paperUp {
			exec.Command("pkill", "-x", "hyprpaper").Run()
			time.Sleep(300 * time.Millisecond)
		}
		if err := startDetached("hyprpaper"); err != nil {
			return log, fmt.Errorf("start hyprpaper: %w", err)
		}
		do("hyprpaper started")
		time.Sleep(400 * time.Millisecond)
	case needPaper:
		for _, m := range mons {
			w, ok := d.WallFor(m.Name)
			if !ok || w.Kind != KindImage {
				continue
			}
			fit := w.Fit
			if fit == "" {
				fit = "cover"
			}
			arg := fmt.Sprintf("%s,%s,%s", m.Name, d.Expand(w.Path), fit)
			out, err := exec.Command("hyprctl", "hyprpaper", "wallpaper", arg).CombinedOutput()
			msg := strings.TrimSpace(string(out))
			if err != nil && strings.Contains(msg, "bad path") {
				return log, fmt.Errorf("hyprpaper: %s", msg)
			}
			if err != nil {
				// IPC unavailable: restart from the rendered config
				exec.Command("pkill", "-x", "hyprpaper").Run()
				time.Sleep(300 * time.Millisecond)
				if err := startDetached("hyprpaper"); err != nil {
					return log, fmt.Errorf("start hyprpaper: %w", err)
				}
				do("hyprpaper restarted (IPC: %s)", strings.TrimSpace(string(out)))
				break
			}
			do("%s → %s", m.Name, d.Env.Tilde(d.Expand(w.Path)))
		}
	}
	for _, m := range mons {
		w, ok := d.WallFor(m.Name)
		isVideo := ok && w.Kind == KindVideo
		pid := d.ownPid(m.Name)
		if !isVideo {
			if pid > 0 {
				d.stopPlayer(m.Name)
				do("%s: video stopped", m.Name)
			}
			continue
		}
		d.stopPlayer(m.Name)
		if _, err := exec.LookPath("mpvpaper"); err != nil {
			return log, fmt.Errorf("mpvpaper is not installed (needed for %s)", w.Path)
		}
		if err := d.startPlayer(m.Name, w); err != nil {
			return log, fmt.Errorf("mpvpaper on %s: %w", m.Name, err)
		}
		do("%s → %s (mpvpaper)", m.Name, d.Env.Tilde(d.Expand(w.Path)))
	}
	return log, nil
}

// StopPlayers ends every mpvpaper Hyperspace started.
func (d *Desk) StopPlayers() []string {
	var out []string
	for mon := range d.Players() {
		d.stopPlayer(mon)
		out = append(out, mon)
	}
	sort.Strings(out)
	return out
}
