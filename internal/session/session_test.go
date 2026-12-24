package session

import (
	"strings"
	"testing"

	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
)

func TestShellQuote(t *testing.T) {
	got := shellQuote([]string{"/usr/bin/kitty", "--title", "it's me", "a b"})
	if got != `/usr/bin/kitty --title 'it'\''s me' 'a b'` {
		t.Fatal(got)
	}
}

func TestLaunchExpr(t *testing.T) {
	w := Window{Class: "mpv", Cmd: "mpv song.wav", Cwd: "/home/u/Music", Workspace: "3", Floating: true, At: [2]int{10, 20}, Size: [2]int{800, 600}}
	got := LaunchExpr(w)
	for _, want := range []string{`hl.dsp.exec_cmd("cd /home/u/Music && exec mpv song.wav"`, `workspace = "3 silent"`, `float = true`, `size = "800 600"`, `move = "10 20"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("%s\nmissing %s", got, want)
		}
	}
}

func TestPlan(t *testing.T) {
	s := Session{Windows: []Window{
		{Class: "kitty", PID: 1, Workspace: "1"},
		{Class: "thorium", PID: 2, Workspace: "2"},
		{Class: "thorium", PID: 2, Workspace: "2"},
		{Class: "mpv", PID: 3, Workspace: "3"},
	}}
	open := []hypr.Client{{Class: "Kitty"}}
	plan := Plan(s, open)
	reasons := []string{plan[0].Reason, plan[1].Reason, plan[2].Reason, plan[3].Reason}
	if reasons[0] != "already open" || reasons[1] != "" || reasons[2] == "" || reasons[3] != "" {
		t.Fatalf("plan: %q", reasons)
	}
}
