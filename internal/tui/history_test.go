package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
)

func TestHistoryTab(t *testing.T) {
	m := sandbox(t)
	s := cli.HistoryStore(m.env)
	f := filepath.Join(m.env.HyprDir(), "hyperspace", "binds.lua")
	orig, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Capture(f, "snap", "first"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond) // distinct version times
	if err := os.WriteFile(f, append(append([]byte{}, orig...), "-- edited by the test\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Capture(f, "watch", ""); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, append(append([]byte{}, orig...), "-- edited by the test\n-- not versioned yet\n"...), 0o644); err != nil {
		t.Fatal(err)
	}

	run(m.switchTab(tabHistory))
	v := stripANSI(m.View())
	if m.errs[tabHistory] != "" || !strings.Contains(v, "binds.lua") || !strings.Contains(v, "2 versions") || !strings.Contains(v, "sandbox") {
		t.Fatalf("history tab did not render (%s):\n%s", m.errs[tabHistory], v)
	}

	keys(m, "enter") // the versions of binds.lua
	if m.histFile != f || len(m.visible()) != 2 {
		t.Fatalf("versions not listed: file %q, %d rows", m.histFile, len(m.visible()))
	}
	keys(m, "j") // #2: the original
	r := m.selected()
	if r == nil || r.hnum != 2 || r.hver.Note != "first" {
		t.Fatalf("selected %+v", r)
	}
	if d := m.historyDiff(*r.hver, 2); !strings.Contains(d, "+-- edited by the test") {
		t.Fatalf("diff against live:\n%s", d)
	}
	m.info[r.key] = m.historyDiff(*r.hver, 2) // the async load, done synchronously
	m.detailKey = ""
	if v := stripANSI(m.View()); !strings.Contains(v, "edited by the test") || !strings.Contains(v, "restore") {
		t.Fatalf("diff pane:\n%s", v)
	}

	keys(m, "r")
	if _, ok := m.modal.(*confirmModal); !ok {
		t.Fatalf("no confirmation, modal %T", m.modal)
	}
	keys(m, "y")
	if got, _ := os.ReadFile(f); string(got) != string(orig) {
		t.Fatal("restore did not write version #2")
	}
	vs, _ := s.Versions(f)
	if len(vs) != 4 || vs[1].Source != "pre-restore" || vs[0].Source != "restore" {
		t.Fatalf("versions after restore: %+v", vs)
	}
	if m.histFile != f || len(m.visible()) != 4 || m.cursor[tabHistory] != 0 {
		t.Fatalf("list not refreshed: %d rows, cursor %d", len(m.visible()), m.cursor[tabHistory])
	}

	keys(m, "esc") // back to the files, binds.lua still selected
	if m.histFile != "" || m.selected() == nil || m.selected().hpath != f {
		t.Fatal("esc did not return to the file list")
	}

	run(m.switchTab(tabComponents)) // :history and `hyperspace tui history` reach the tab
	keys(m, ":")
	typeText(m, "history")
	keys(m, "enter")
	if ht, ok := tabByName("history"); m.tab != tabHistory || !ok || ht != tabHistory {
		t.Fatalf("palette/tab name: tab %d", m.tab)
	}

	extra := filepath.Join(m.env.Home, "notes.conf")
	if err := os.WriteFile(extra, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	keys(m, "a")
	typeText(m, "~/notes.conf")
	keys(m, "enter")
	if !strings.Contains(strings.Join(s.Tracked(nil), " "), extra) {
		t.Fatalf("not tracked: %v (status %q)", s.Tracked(nil), m.status)
	}
	if vs, _ := s.Versions(extra); len(vs) != 1 {
		t.Fatalf("track did not snap: %v", vs)
	}
	keys(m, "/")
	typeText(m, "notes")
	keys(m, "enter")
	if n := len(m.visible()); n != 1 || m.selected().hpath != extra {
		t.Fatalf("filter: %d rows", n)
	}
}
