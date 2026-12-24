// Package session saves the open windows of a Hyprland desktop (app command,
// workspace, floating geometry) and relaunches missing apps where they were.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

// Window is one saved app window.
type Window struct {
	Class     string `json:"class"`
	Title     string `json:"title"`
	Cmd       string `json:"cmd"`
	Cwd       string `json:"cwd,omitempty"`
	PID       int    `json:"pid"`
	Workspace string `json:"workspace"`
	Floating  bool   `json:"floating,omitempty"`
	At        [2]int `json:"at,omitempty"`
	Size      [2]int `json:"size,omitempty"`
	Pinned    bool   `json:"pinned,omitempty"`
}

// Session is a saved desktop.
type Session struct {
	Name    string   `json:"name"`
	Note    string   `json:"note,omitempty"`
	Created string   `json:"created"`
	Windows []Window `json:"windows"`
	Path    string   `json:"-"`
}

// Dir is where sessions are stored.
func Dir(e *core.Env) string { return filepath.Join(e.Data, "sessions") }

func file(e *core.Env, name string) (string, error) {
	if err := core.ValidName(name); err != nil {
		return "", err
	}
	return filepath.Join(Dir(e), name+".json"), nil
}

// List returns saved sessions, newest first.
func List(e *core.Env) []Session {
	ents, _ := os.ReadDir(Dir(e))
	var out []Session
	for _, d := range ents {
		if !strings.HasSuffix(d.Name(), ".json") {
			continue
		}
		if s, err := Get(e, strings.TrimSuffix(d.Name(), ".json")); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created > out[j].Created })
	return out
}

// Get reads one session.
func Get(e *core.Env, name string) (Session, error) {
	p, err := file(e, name)
	if err != nil {
		return Session{}, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return Session{}, fmt.Errorf("no session '%s' (see 'hyperspace session list')", name)
	}
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return Session{}, fmt.Errorf("%s: %v", p, err)
	}
	s.Name, s.Path = name, p
	return s, nil
}

// skipClass filters helper windows that are not apps.
func skipClass(c string) bool {
	c = strings.ToLower(c)
	return c == "" || strings.Contains(c, "xdg-desktop-portal") || strings.Contains(c, "polkit")
}

// shellQuote quotes argv for sh -c.
func shellQuote(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		if a != "" && strings.IndexFunc(a, func(r rune) bool {
			return !(r == '-' || r == '_' || r == '.' || r == '/' || r == '=' || r == ':' || r == ',' || r == '+' || r == '@' ||
				r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		}) < 0 {
			q[i] = a
		} else {
			q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(q, " ")
}

// Capture turns the running clients into session windows.
func Capture(clients []hypr.Client) []Window {
	var out []Window
	for _, c := range clients {
		if !c.Mapped || c.Hidden || skipClass(c.Class) {
			continue
		}
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", c.PID))
		if err != nil || len(raw) == 0 {
			continue
		}
		argv := strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00")
		cwd, _ := os.Readlink(fmt.Sprintf("/proc/%d/cwd", c.PID))
		ws := c.Workspace.Name
		if ws == "" {
			ws = fmt.Sprint(c.Workspace.ID)
		}
		w := Window{Class: c.Class, Title: c.Title, Cmd: shellQuote(argv), Cwd: cwd, PID: c.PID, Workspace: ws,
			Floating: c.Floating, Pinned: c.Pinned}
		if c.Floating {
			w.At, w.Size = c.At, c.Size
		}
		out = append(out, w)
	}
	return out
}

// Save captures the desktop into a named session (same name replaces).
func Save(e *core.Env, name, note string) (Session, error) {
	if name == "" {
		name = time.Now().Format("20060102-150405")
	}
	p, err := file(e, name)
	if err != nil {
		return Session{}, err
	}
	clients, err := hypr.Clients()
	if err != nil {
		return Session{}, err
	}
	s := Session{Name: name, Note: note, Created: time.Now().Format(time.RFC3339), Windows: Capture(clients)}
	if e.Opt.DryRun {
		core.Would("save %d window(s) as session %s", len(s.Windows), name)
		return s, nil
	}
	if err := os.MkdirAll(Dir(e), 0o755); err != nil {
		return s, err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	s.Path = p
	return s, os.WriteFile(p, b, 0o644)
}

// Delete removes a session.
func Delete(e *core.Env, name string) error {
	p, err := file(e, name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err != nil {
		return fmt.Errorf("no session '%s'", name)
	}
	return os.Remove(p)
}

// Launch is one app to start on restore.
type Launch struct {
	Window Window
	Expr   string // hl.dsp.exec_cmd(...) for hyprctl dispatch
	Reason string // why it is skipped ("" = launch)
}

// LaunchExpr builds the dispatcher that starts w on its workspace without
// stealing focus; floating windows get their position and size back.
func LaunchExpr(w Window) string {
	cmd := w.Cmd
	if w.Cwd != "" {
		cmd = "cd " + shellQuote([]string{w.Cwd}) + " && exec " + cmd
	}
	rules := L.NewTab()
	rules.T.Set("workspace", L.Str(w.Workspace+" silent"))
	if w.Floating {
		rules.T.Set("float", L.Boolean(true))
		if w.Size != [2]int{} {
			rules.T.Set("size", L.Str(fmt.Sprintf("%d %d", w.Size[0], w.Size[1])))
			rules.T.Set("move", L.Str(fmt.Sprintf("%d %d", w.At[0], w.At[1])))
		}
	}
	if w.Pinned {
		rules.T.Set("pin", L.Boolean(true))
	}
	return "hl.dsp.exec_cmd(" + L.Quote(cmd) + ", " + L.Inline(rules) + ")"
}

// Plan decides what restore does given the open clients: one launch per
// saved process, skipped when an app of that class is already open.
func Plan(s Session, open []hypr.Client) []Launch {
	openClass := map[string]bool{}
	for _, c := range open {
		openClass[strings.ToLower(c.Class)] = true
	}
	seenPID := map[int]bool{}
	var out []Launch
	for _, w := range s.Windows {
		l := Launch{Window: w, Expr: LaunchExpr(w)}
		switch {
		case seenPID[w.PID]:
			l.Reason = "same process as another window"
		case openClass[strings.ToLower(w.Class)]:
			l.Reason = "already open"
		}
		seenPID[w.PID] = true
		out = append(out, l)
	}
	return out
}

// Restore launches the session's missing apps.
func Restore(e *core.Env, name string) ([]Launch, error) {
	s, err := Get(e, name)
	if err != nil {
		return nil, err
	}
	open, err := hypr.Clients()
	if err != nil {
		return nil, err
	}
	plan := Plan(s, open)
	for i, l := range plan {
		if l.Reason != "" {
			continue
		}
		if e.Opt.DryRun || e.Sandbox {
			core.Would("hyprctl dispatch %s", l.Expr)
			continue
		}
		if _, err := hypr.Dispatch(l.Expr); err != nil {
			plan[i].Reason = "failed: " + err.Error()
		}
	}
	return plan, nil
}
