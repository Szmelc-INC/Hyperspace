package desk

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// WaybarSignal refreshes the bar's custom/notifications module
// (pkill -RTMIN+8 waybar); layouts use "signal": 8.
const WaybarSignal = 8

// NotifyStatus is dunst's current state.
type NotifyStatus struct {
	Running   bool `json:"running"`
	Paused    bool `json:"paused"`
	Level     int  `json:"pause_level"`
	Displayed int  `json:"displayed"`
	Waiting   int  `json:"waiting"`
	History   int  `json:"history"`
}

func dunstctl(args ...string) (string, error) {
	out, err := exec.Command("dunstctl", args...).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		if s == "" {
			s = err.Error()
		}
		return s, fmt.Errorf("dunstctl %s: %s", strings.Join(args, " "), s)
	}
	return s, nil
}

// DunstUp reports whether dunst and dunstctl are available.
func DunstUp(e *core.Env) bool {
	if e.Sandbox {
		return false
	}
	if _, err := exec.LookPath("dunstctl"); err != nil {
		return false
	}
	return running("dunst")
}

// Status reads dunst (zero value when it does not run).
func Status(e *core.Env) NotifyStatus {
	st := NotifyStatus{}
	if !DunstUp(e) {
		return st
	}
	st.Running = true
	if v, err := dunstctl("is-paused"); err == nil {
		st.Paused = v == "true"
	}
	if v, err := dunstctl("get-pause-level"); err == nil {
		st.Level, _ = strconv.Atoi(v)
	}
	for _, c := range []struct {
		k string
		p *int
	}{{"displayed", &st.Displayed}, {"waiting", &st.Waiting}, {"history", &st.History}} {
		if v, err := dunstctl("count", c.k); err == nil {
			*c.p, _ = strconv.Atoi(v)
		}
	}
	return st
}

// Ctl runs a dunstctl command (refused in a sandbox) and refreshes the bar.
func Ctl(e *core.Env, args ...string) (string, error) {
	if e.Sandbox {
		return "", fmt.Errorf("dunst is not touched in a --home sandbox")
	}
	if e.Opt.DryRun {
		core.Would("dunstctl %s", strings.Join(args, " "))
		return "", nil
	}
	out, err := dunstctl(args...)
	RefreshBar(e)
	return out, err
}

// RefreshBar pokes waybar's notification module.
func RefreshBar(e *core.Env) {
	if e.Sandbox || e.Opt.DryRun {
		return
	}
	exec.Command("pkill", fmt.Sprintf("-RTMIN+%d", WaybarSignal), "-x", "waybar").Run()
}

// Notification is one history entry.
type Notification struct {
	ID      int       `json:"id"`
	App     string    `json:"app"`
	Summary string    `json:"summary"`
	Body    string    `json:"body"`
	Urgency string    `json:"urgency"`
	When    time.Time `json:"time"`
}

// History parses `dunstctl history` (newest first).
func History(e *core.Env) ([]Notification, error) {
	if !DunstUp(e) {
		return nil, fmt.Errorf("dunst is not running")
	}
	out, err := dunstctl("history")
	if err != nil {
		return nil, err
	}
	var raw struct {
		Data [][]map[string]struct {
			Data any `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil, fmt.Errorf("dunstctl history: %w", err)
	}
	// timestamps are microseconds of CLOCK_MONOTONIC (boot time)
	boot := time.Now().Add(-uptime())
	var list []Notification
	for _, group := range raw.Data {
		for _, n := range group {
			s := func(k string) string { v, _ := n[k].Data.(string); return v }
			f := func(k string) float64 { v, _ := n[k].Data.(float64); return v }
			list = append(list, Notification{
				ID: int(f("id")), App: s("appname"), Summary: s("summary"), Body: s("body"),
				Urgency: strings.ToLower(s("urgency")), When: boot.Add(time.Duration(f("timestamp")) * time.Microsecond),
			})
		}
	}
	return list, nil
}

func uptime() time.Duration {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	f, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
	return time.Duration(f * float64(time.Second))
}

// Rule is a dunst rule.
type Rule struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// Rules lists dunst's rules.
func Rules(e *core.Env) ([]Rule, error) {
	if !DunstUp(e) {
		return nil, fmt.Errorf("dunst is not running")
	}
	out, err := dunstctl("rules", "--json")
	if err != nil {
		return nil, err
	}
	var raw struct {
		Data [][]map[string]struct {
			Data any `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil, fmt.Errorf("dunstctl rules: %w", err)
	}
	var list []Rule
	for _, group := range raw.Data {
		for _, r := range group {
			name, _ := r["name"].Data.(string)
			en, _ := r["enabled"].Data.(bool)
			list = append(list, Rule{name, en})
		}
	}
	return list, nil
}

// WaybarJSON is the custom/notifications module output.
func WaybarJSON(e *core.Env) string {
	st := Status(e)
	type out struct {
		Text    string `json:"text"`
		Tooltip string `json:"tooltip"`
		Class   string `json:"class"`
		Alt     string `json:"alt"`
	}
	o := out{Text: "\uf0f3", Class: "active", Alt: "active"}
	switch {
	case !st.Running:
		o = out{Text: "\uf1f6", Tooltip: "dunst is not running", Class: "off", Alt: "off"}
	case st.Paused:
		o.Text, o.Class, o.Alt = "\uf1f6", "paused", "paused"
		if st.Waiting > 0 {
			o.Text = fmt.Sprintf("\uf1f6 %d", st.Waiting)
		}
		o.Tooltip = fmt.Sprintf("Do not disturb — %d waiting\nclick: resume · right: history · middle: clear", st.Waiting)
	default:
		if st.History > 0 {
			o.Text = fmt.Sprintf("\uf0f3 %d", st.History)
		}
		o.Tooltip = fmt.Sprintf("Notifications: %d in history\nclick: do not disturb · right: history · middle: clear", st.History)
	}
	b, _ := json.Marshal(o)
	return string(b)
}

// Test sends sample notifications (preview of the theme).
func Test(e *core.Env, urgencies []string) error {
	if e.Sandbox {
		return fmt.Errorf("no notifications from a --home sandbox")
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return fmt.Errorf("notify-send is not installed (libnotify)")
	}
	body := map[string]string{
		"low":      "Low urgency: background info, short timeout.",
		"normal":   "Normal urgency: <b>bold</b>, <i>italic</i> and a progress bar.",
		"critical": "Critical: stays until dismissed.",
	}
	for _, u := range urgencies {
		args := []string{"-a", "hyperspace", "-u", u, "Hyperspace · " + u, body[u]}
		if u == "normal" {
			args = append([]string{"-h", "int:value:60"}, args...)
		}
		if e.Opt.DryRun {
			core.Would("notify-send %s", strings.Join(args, " "))
			continue
		}
		if err := exec.Command("notify-send", args...).Run(); err != nil {
			return err
		}
	}
	return nil
}
