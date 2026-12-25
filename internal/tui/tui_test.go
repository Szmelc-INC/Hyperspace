package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
)

// sandbox installs the repo configs into a temp $HOME and returns a model.
func sandbox(t *testing.T) *model {
	t.Helper()
	initStyles()
	root, _ := filepath.Abs("../..")
	opt := core.DefaultOptions()
	opt.Root, opt.Home = root, t.TempDir()
	opt.Verify, opt.AutoReload = false, false
	env, err := core.Resolve(opt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Apply(env.Plan(env.RepoSource(), core.Modules, false), false, "test"); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(env, "", false)
	if err != nil {
		t.Fatal(err)
	}
	m.loadOrErr(m.tab)
	send(m, tea.WindowSizeMsg{Width: 140, Height: 40})
	return m
}

// send delivers msg and runs the resulting commands synchronously.
func send(m *model, msg tea.Msg) {
	queue := []tea.Msg{msg}
	for n := 0; len(queue) > 0 && n < 50; n++ {
		msg, queue = queue[0], queue[1:]
		_, cmd := m.Update(msg)
		queue = append(queue, run(cmd)...)
	}
}

// run executes cmd; timers (cursor blink) are dropped instead of waited for.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	var res tea.Msg
	select {
	case res = <-ch:
	case <-time.After(50 * time.Millisecond):
		return nil
	}
	switch msg := res.(type) {
	case tea.BatchMsg:
		var out []tea.Msg
		for _, c := range msg {
			out = append(out, run(c)...)
		}
		return out
	case actionMsg, infoMsg, execDoneMsg:
		return []tea.Msg{msg}
	}
	return nil
}

func keys(m *model, ks ...string) {
	for _, k := range ks {
		switch k {
		case "enter":
			send(m, tea.KeyMsg{Type: tea.KeyEnter})
		case "tab":
			send(m, tea.KeyMsg{Type: tea.KeyTab})
		case "esc":
			send(m, tea.KeyMsg{Type: tea.KeyEsc})
		case "ctrl+s":
			send(m, tea.KeyMsg{Type: tea.KeyCtrlS})
		case "space":
			send(m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
		case "f1":
			send(m, tea.KeyMsg{Type: tea.KeyF1})
		default:
			send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		}
	}
}

func typeText(m *model, s string) {
	for _, r := range s {
		send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func read(t *testing.T, m *model, file string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(m.env.HyprDir(), "hyperspace", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRenderTabs(t *testing.T) {
	m := sandbox(t)
	for tab := range tabCount {
		if tab < 10 {
			keys(m, string("1234567890"[tab]))
		} else {
			run(m.switchTab(tab)) // History has no digit key
		}
		v := m.View()
		if !strings.Contains(v, tabTitles[tab]) || !strings.Contains(v, "LIVE") {
			t.Fatalf("tab %s did not render:\n%s", tabTitles[tab], v)
		}
		if m.errs[tab] != "" {
			t.Fatalf("tab %s: %s", tabTitles[tab], m.errs[tab])
		}
	}
	keys(m, "3")
	if !strings.Contains(m.View(), "$mainMod + Q") {
		t.Fatal("binds tab does not list $mainMod + Q")
	}
	send(m, tea.WindowSizeMsg{Width: 60, Height: 20}) // narrow layout
	if !strings.Contains(m.View(), "Binds") {
		t.Fatal("narrow view broke")
	}
}

func TestToggleBind(t *testing.T) {
	m := sandbox(t)
	keys(m, "3", "space")
	if !strings.Contains(read(t, m, "binds.lua"), ", skip = true") {
		t.Fatal("space did not switch the bind off")
	}
	keys(m, "space")
	if strings.Contains(read(t, m, "binds.lua"), ", skip = true") {
		t.Fatal("second space did not switch it back on")
	}
	snaps := m.env.Snapshots()
	if len(snaps) < 1 || !strings.Contains(snaps[len(snaps)-1].Reason, "tui") {
		t.Fatalf("no tui snapshot: %+v", snaps)
	}
}

func TestAddEnvViaForm(t *testing.T) {
	m := sandbox(t)
	keys(m, "6", "a")
	if _, ok := m.modal.(*chooseModal); !ok {
		t.Fatalf("expected a chooser, got %T", m.modal)
	}
	keys(m, "2") // env
	typeText(m, "HS_TEST")
	keys(m, "tab")
	typeText(m, "hello world")
	keys(m, "ctrl+s")
	if m.modal != nil {
		t.Fatalf("form still open: %s", m.modal.(*formModal).err)
	}
	if !strings.Contains(read(t, m, "env.lua"), `{ name = "HS_TEST", value = "hello world" }`) {
		t.Fatalf("env.lua:\n%s", read(t, m, "env.lua"))
	}
}

func TestEditSetting(t *testing.T) {
	m := sandbox(t)
	keys(m, "4", "/")
	typeText(m, "gaps_in")
	keys(m, "enter", "enter")
	f, ok := m.modal.(*formModal)
	if !ok {
		t.Fatalf("expected the value form, got %T", m.modal)
	}
	f.fields[0].input.SetValue("7")
	keys(m, "ctrl+s")
	cfg, err := hypr.Load(m.env.HyprDir())
	if err != nil {
		t.Fatal(err)
	}
	if v := cfg.GetSetting("general.gaps_in"); v == nil || v.N != "7" {
		t.Fatalf("gaps_in = %v", v)
	}
}

func TestFormRejectsUnknownDispatcher(t *testing.T) {
	m := sandbox(t)
	keys(m, "3", "a")
	typeText(m, "SUPER + Z")
	keys(m, "tab")
	typeText(m, "nope.nothing")
	keys(m, "ctrl+s")
	f, ok := m.modal.(*formModal)
	if !ok || !strings.Contains(f.err, "unknown dispatcher") {
		t.Fatalf("expected an unknown dispatcher error, modal=%T", m.modal)
	}
}

func TestProfileEditContext(t *testing.T) {
	m := sandbox(t)
	keys(m, ":")
	typeText(m, "save-profile work")
	keys(m, "enter")
	keys(m, "9")
	if r := m.selected(); r == nil || r.prof == nil || r.prof.Name != "work" {
		t.Fatalf("profile row not selected: %+v", r)
	}
	keys(m, "e")
	if m.hc.Profile != "work" || !strings.Contains(m.View(), "PROFILE WORK") {
		t.Fatal("e did not switch to editing the profile")
	}
	keys(m, "space") // first bind, in the profile
	prof := filepath.Join(m.env.ProfileDir("work"), "files", "hypr", "hyperspace", "binds.lua")
	b, _ := os.ReadFile(prof)
	if !strings.Contains(string(b), ", skip = true") {
		t.Fatal("toggle did not land in the profile")
	}
	if strings.Contains(read(t, m, "binds.lua"), ", skip = true") {
		t.Fatal("toggle leaked into the live config")
	}
	keys(m, "L")
	if !m.hc.Live {
		t.Fatal("L did not return to live")
	}
}

func TestModalsAndHelp(t *testing.T) {
	m := sandbox(t)
	keys(m, "f1")
	if _, ok := m.modal.(*textModal); !ok {
		t.Fatal("F1 did not open help")
	}
	keys(m, "esc", "?")
	if !strings.Contains(m.View(), "Keys") {
		t.Fatal("? did not show keys")
	}
	keys(m, "esc", ":")
	typeText(m, "set")
	if !strings.Contains(m.View(), "set a Hyprland option") {
		t.Fatal("palette does not filter")
	}
}

func TestPaletteTheme(t *testing.T) {
	m := sandbox(t)
	keys(m, ":")
	typeText(m, "theme szmelc")
	keys(m, "enter")
	css := filepath.Join(m.env.CfgBase, "waybar", "colors.css")
	b, err := os.ReadFile(css)
	if err != nil || !strings.Contains(string(b), `theme "szmelc"`) {
		t.Fatalf("waybar colors not rendered: %v %.120s", err, b)
	}
	if s := read(t, m, "settings.lua"); !strings.Contains(s, "rgba(1f8a8aee)") {
		t.Fatal("Hyprland borders not themed")
	}
	keys(m, ":")
	typeText(m, "bar nope")
	keys(m, "enter")
	if !strings.Contains(m.View(), "unknown bar layout") {
		t.Fatal("bad layout not reported")
	}
}
