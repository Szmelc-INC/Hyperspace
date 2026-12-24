package hypr

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

var fallbackDispatchers = []string{
	"exec_cmd", "exec_raw", "exit", "focus", "layout", "pass", "submap", "dpms", "global", "reload_config",
	"send_shortcut", "force_renderer_reload", "no_op",
	"window.close", "window.kill", "window.float", "window.fullscreen", "window.move", "window.pin",
	"window.pseudo", "window.resize", "window.drag", "window.swap", "window.center", "window.cycle_next",
	"window.tag", "window.signal", "window.set_prop", "window.bring_to_top",
	"workspace.toggle_special", "workspace.move", "workspace.rename", "workspace.swap_monitors", "workspace.change_id",
	"group.toggle", "group.next", "group.prev", "group.lock", "group.lock_active", "group.move_window", "group.active",
	"cursor.move", "cursor.move_to_corner",
}

var dispatchers []string

// Dispatchers lists hl.dsp functions (from the stubs, or a built-in list).
func Dispatchers() []string {
	if dispatchers != nil {
		return dispatchers
	}
	f, err := os.Open(StubsPath)
	if err != nil {
		dispatchers = fallbackDispatchers
		return dispatchers
	}
	defer f.Close()
	nsRe := regexp.MustCompile(`^---@class HL\.Dsp(\w*)Namespace`)
	fnRe := regexp.MustCompile(`^---@field (\w+) fun\(`)
	prefix, in := "", false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if m := nsRe.FindStringSubmatch(l); m != nil {
			in = true
			prefix = ""
			if m[1] != "" {
				prefix = strings.ToLower(m[1]) + "."
			}
			continue
		}
		if !strings.HasPrefix(l, "---@") {
			in = false
			continue
		}
		if m := fnRe.FindStringSubmatch(l); in && m != nil {
			dispatchers = append(dispatchers, prefix+m[1])
		}
	}
	if len(dispatchers) == 0 {
		dispatchers = fallbackDispatchers
	}
	sort.Strings(dispatchers)
	return dispatchers
}

// KnownDispatcher reports whether name is a hl.dsp function.
func KnownDispatcher(name string) bool {
	for _, d := range Dispatchers() {
		if d == name {
			return true
		}
	}
	return false
}

// DispatchExpr is the Lua expression for a bind's dispatcher, with variables expanded.
func DispatchExpr(b *L.Tab, vars map[string]string) string {
	args := ""
	if a := b.Get("args"); a != nil && a.Kind == L.Table {
		var parts []string
		for _, v := range a.T.List() {
			parts = append(parts, L.Inline(ExpandValue(v, vars)))
		}
		args = strings.Join(parts, ", ")
	} else if a := b.Get("arg"); a != nil {
		args = L.Inline(ExpandValue(a, vars))
	}
	return "hl.dsp." + b.Get("dsp").Text() + "(" + args + ")"
}

// Running reports whether a Hyprland instance answers hyprctl.
func Running() bool {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return false
	}
	return exec.Command("hyprctl", "version").Run() == nil
}

// Dispatch runs a Lua dispatcher expression in the running Hyprland.
func Dispatch(expr string) (string, error) {
	if !Running() {
		return "", fmt.Errorf("Hyprland is not running here")
	}
	out, err := exec.Command("hyprctl", "dispatch", expr).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil || (s != "ok" && s != "") {
		if s == "" {
			s = err.Error()
		}
		return s, fmt.Errorf("hyprctl dispatch: %s", s)
	}
	return s, nil
}

// Reload asks the running Hyprland to re-read its config.
func Reload() error {
	if !Running() {
		return nil
	}
	return exec.Command("hyprctl", "reload").Run()
}

// LiveBind is a bind as Hyprland reports it.
type LiveBind struct {
	Modmask     int    `json:"modmask"`
	Key         string `json:"key"`
	Description string `json:"description"`
	Dispatcher  string `json:"dispatcher"`
	Arg         string `json:"arg"`
}

// LiveBinds returns `hyprctl binds -j` (nil when Hyprland is not running).
func LiveBinds() []LiveBind {
	if !Running() {
		return nil
	}
	out, err := exec.Command("hyprctl", "binds", "-j").Output()
	if err != nil {
		return nil
	}
	var b []LiveBind
	json.Unmarshal(out, &b)
	return b
}

var modAlias = map[string]string{"CTRL": "CTRL", "CONTROL": "CTRL", "SUPER": "SUPER", "WIN": "SUPER", "LOGO": "SUPER",
	"MOD4": "SUPER", "ALT": "ALT", "MOD1": "ALT", "SHIFT": "SHIFT", "CAPS": "CAPS", "MOD2": "MOD2", "MOD3": "MOD3", "MOD5": "MOD5"}

// NormalizeKeys makes "$mainMod + shift + q" and "SHIFT+SUPER+Q" compare equal.
func NormalizeKeys(keys string, vars map[string]string) string {
	parts := strings.Split(Expand(keys, vars), "+")
	var mods []string
	key := ""
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if m, ok := modAlias[strings.ToUpper(p)]; ok {
			mods = append(mods, m)
		} else {
			key = strings.ToLower(p)
		}
	}
	sort.Strings(mods)
	return strings.Join(append(mods, key), "+")
}

// Conflicts maps normalized keys used by more than one active bind to their indexes.
func (c *Config) Conflicts() map[int][]int {
	vars := c.Vars()
	seen := map[string][]int{}
	for i, b := range c.Entries(mustCollection("binds")) {
		if !Active(b) {
			continue
		}
		k := NormalizeKeys(b.Get("keys").Text(), vars)
		if s := b.Get("submap"); s != nil {
			k = s.Text() + ":" + k
		}
		seen[k] = append(seen[k], i)
	}
	out := map[int][]int{}
	for _, idx := range seen {
		if len(idx) > 1 {
			for _, i := range idx {
				out[i] = idx
			}
		}
	}
	return out
}

// Client is a window from `hyprctl clients -j`.
type Client struct {
	Address      string `json:"address"`
	Class        string `json:"class"`
	Title        string `json:"title"`
	InitialClass string `json:"initialClass"`
	PID          int    `json:"pid"`
	Floating     bool   `json:"floating"`
	Fullscreen   int    `json:"fullscreen"`
	Pinned       bool   `json:"pinned"`
	At           [2]int `json:"at"`
	Size         [2]int `json:"size"`
	Monitor      int    `json:"monitor"`
	Mapped       bool   `json:"mapped"`
	Hidden       bool   `json:"hidden"`
	Workspace    struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"workspace"`
}

// Clients lists open windows.
func Clients() ([]Client, error) {
	if !Running() {
		return nil, fmt.Errorf("Hyprland is not running here")
	}
	out, err := exec.Command("hyprctl", "clients", "-j").Output()
	if err != nil {
		return nil, err
	}
	var cs []Client
	return cs, json.Unmarshal(out, &cs)
}
