package history

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newStore(t *testing.T) (*Store, string, *clock) {
	t.Helper()
	dir := t.TempDir()
	s := Open(filepath.Join(dir, "history"))
	c := &clock{time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)}
	s.Now = c.now
	return s, dir, c
}

func write(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureDedupeGoneResolve(t *testing.T) {
	s, dir, c := newStore(t)
	f := filepath.Join(dir, "cfg", "kitty.conf")
	write(t, f, "font_size 11\n")
	if _, changed, err := s.Capture(f, "snap", ""); err != nil || !changed {
		t.Fatalf("first capture: %v %v", changed, err)
	}
	if _, changed, _ := s.Capture(f, "watch", ""); changed {
		t.Fatal("same content stored twice")
	}
	c.t = c.t.Add(time.Minute)
	write(t, f, "font_size 12\n")
	if _, changed, _ := s.Capture(f, "watch", ""); !changed {
		t.Fatal("edit not stored")
	}
	os.Remove(f)
	if v, changed, _ := s.Capture(f, "watch", ""); !changed || !v.Gone {
		t.Fatalf("deletion not recorded: %+v", v)
	}
	if _, changed, _ := s.Capture(f, "watch", ""); changed {
		t.Fatal("gone recorded twice")
	}
	vs, _ := s.Versions(f)
	if len(vs) != 3 || !vs[0].Gone {
		t.Fatalf("versions: %+v", vs)
	}
	v, err := s.Resolve(f, "2")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := s.Read(v); string(b) != "font_size 12\n" {
		t.Fatalf("version 2 = %q", b)
	}
	if v2, err := s.Resolve(f, v.SHA[:8]); err != nil || v2.SHA != v.SHA {
		t.Fatalf("sha prefix: %v", err)
	}
	for _, bad := range []string{"0", "4", "zz", "../x"} {
		if _, err := s.Resolve(f, bad); err == nil {
			t.Errorf("ref %q accepted", bad)
		}
	}
}

func TestSkips(t *testing.T) {
	s, dir, _ := newStore(t)
	bin := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(bin, []byte{1, 0, 2}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Capture(bin, "snap", ""); err == nil {
		t.Fatal("binary versioned")
	}
	big := filepath.Join(dir, "big.conf")
	write(t, big, strings.Repeat("x", int(s.MaxFile)+1))
	if _, _, err := s.Capture(big, "snap", ""); err == nil {
		t.Fatal("big file versioned")
	}
	for _, n := range []string{".git", "foo.log", "x.swp", "kitty.conf~", ".#lock", "Cache", "watch_later", "state.sqlite"} {
		if !Skip(n) {
			t.Errorf("%s not skipped", n)
		}
	}
	for _, n := range []string{"hyprland.lua", "config", "style.css", "mimeapps.list"} {
		if Skip(n) {
			t.Errorf("%s skipped", n)
		}
	}
}

func TestRestoreIsUndoable(t *testing.T) {
	s, dir, c := newStore(t)
	f := filepath.Join(dir, "waybar", "config")
	write(t, f, "v1")
	s.Capture(f, "snap", "")
	c.t = c.t.Add(time.Minute)
	write(t, f, "v2")
	s.Capture(f, "watch", "")
	c.t = c.t.Add(time.Minute)
	write(t, f, "v3 unsaved") // edited, not captured yet
	v1, _ := s.Resolve(f, "2")
	if err := s.Restore(v1, ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); string(b) != "v1" {
		t.Fatalf("restored %q", b)
	}
	vs, _ := s.Versions(f)
	// v1, v2, pre-restore (v3 unsaved), restore (v1 again)
	if len(vs) != 4 || vs[1].Source != "pre-restore" || vs[0].Source != "restore" {
		t.Fatalf("versions after restore: %+v", vs)
	}
	if b, _ := s.Read(vs[1]); string(b) != "v3 unsaved" {
		t.Fatal("the state before the restore was lost")
	}
}

func TestPruneRules(t *testing.T) {
	s, dir, c := newStore(t)
	f := filepath.Join(dir, "rofi", "config.rasi")
	start := c.t
	for i := 0; i < 15; i++ { // 15 versions, one a day
		c.t = start.Add(time.Duration(i) * 24 * time.Hour)
		write(t, f, "v"+string(rune('a'+i)))
		s.Capture(f, "watch", "")
	}
	other := filepath.Join(dir, "dunst", "dunstrc")
	write(t, other, "only")
	s.Capture(other, "snap", "")

	c.t = start.Add(20 * 24 * time.Hour) // the oldest is 20 days old
	if cs, _ := s.Candidates(); len(cs) != 0 {
		t.Fatalf("young versions are candidates: %d", len(cs))
	}
	c.t = start.Add(33 * 24 * time.Hour) // versions 0-3 are > 30 days old; 5 are beyond the newest 10
	cs, _ := s.Candidates()
	if len(cs) != 3 || cs[0].Path != f {
		t.Fatalf("candidates: %d %+v", len(cs), cs)
	}
	c.t = start.Add(100 * 24 * time.Hour)
	cs, _ = s.Candidates()
	if len(cs) != 5 {
		t.Fatalf("old candidates: %d (want 5: never the newest 10, never the only version)", len(cs))
	}
	freed, err := s.Delete(cs)
	if err != nil || freed <= 0 {
		t.Fatalf("delete: %d %v", freed, err)
	}
	vs, _ := s.Versions(f)
	if len(vs) != 10 {
		t.Fatalf("kept %d", len(vs))
	}
	for _, v := range vs {
		if _, err := s.Read(v); err != nil {
			t.Fatalf("kept version unreadable: %v", err)
		}
	}
	if _, us, _ := s.Usage(); len(us) != 2 {
		t.Fatalf("usage rows: %d", len(us))
	}
}

func TestExportImport(t *testing.T) {
	s, dir, c := newStore(t)
	a := filepath.Join(dir, "a.conf")
	b := filepath.Join(dir, "sub", "b.conf")
	write(t, a, "A1")
	write(t, b, "B1")
	s.Snap([]string{dir}, "snap", "")
	c.t = c.t.Add(time.Hour)
	write(t, a, "A2")
	s.Capture(a, "watch", "")

	var buf bytes.Buffer
	n, err := s.Export(&buf, []string{a})
	if err != nil || n != 2 {
		t.Fatalf("export: %d %v", n, err)
	}
	s2 := Open(filepath.Join(t.TempDir(), "h2"))
	got, err := s2.Import(bytes.NewReader(buf.Bytes()))
	if err != nil || got != 2 {
		t.Fatalf("import: %d %v", got, err)
	}
	if again, _ := s2.Import(bytes.NewReader(buf.Bytes())); again != 0 {
		t.Fatalf("re-import added %d", again)
	}
	v, _ := s2.Resolve(a, "2")
	if data, _ := s2.Read(v); string(data) != "A1" {
		t.Fatalf("imported content %q", data)
	}

	// a tampered object is refused
	var evil bytes.Buffer
	gz := gzip.NewWriter(&evil)
	tw := tar.NewWriter(gz)
	var obj bytes.Buffer
	zw := gzip.NewWriter(&obj)
	zw.Write([]byte("not what the name says"))
	zw.Close()
	name := "objects/" + v.SHA[:2] + "/" + v.SHA + ".gz"
	tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(obj.Len())})
	tw.Write(obj.Bytes())
	tw.Close()
	gz.Close()
	if _, err := Open(filepath.Join(t.TempDir(), "h3")).Import(&evil); err == nil {
		t.Fatal("tampered object accepted")
	}
}

func TestTrackAndFiles(t *testing.T) {
	s, dir, _ := newStore(t)
	cfg := filepath.Join(dir, "cfg")
	write(t, filepath.Join(cfg, "hypr", "hyprland.lua"), "x")
	write(t, filepath.Join(cfg, "hypr", ".git", "HEAD"), "ref")
	write(t, filepath.Join(cfg, "hypr", "hyprland.lua~"), "old")
	write(t, filepath.Join(cfg, "mpv", "watch_later", "abc"), "pos")
	extra := filepath.Join(dir, "bashrc")
	write(t, extra, "alias x=y")
	if err := s.Track([]string{extra}, false); err != nil {
		t.Fatal(err)
	}
	if err := s.Track([]string{filepath.Join(cfg, "mpv")}, true); err != nil {
		t.Fatal(err)
	}
	roots := s.Tracked([]string{filepath.Join(cfg, "hypr"), filepath.Join(cfg, "mpv")})
	if len(roots) != 2 || roots[0] != extra {
		t.Fatalf("roots %v", roots)
	}
	files := s.Files(roots)
	if len(files) != 2 || !strings.HasSuffix(files[1], "hyprland.lua") {
		t.Fatalf("files %v", files)
	}
}

func TestWatch(t *testing.T) {
	s, dir, _ := newStore(t)
	s.Now = time.Now
	cfg := filepath.Join(dir, "cfg")
	f := filepath.Join(cfg, "kitty", "kitty.conf")
	write(t, f, "v1")
	single := filepath.Join(dir, "zshrc")
	write(t, single, "z1")
	got := make(chan Version, 32)
	ready := make(chan bool, 1)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- s.Watch(ctx, WatchOpts{
			Debounce:  100 * time.Millisecond,
			Roots:     func() []string { return []string{cfg, single} },
			OnVersion: func(v Version) { got <- v },
			OnError:   func(err error) { t.Log(err) },
			Ready:     func(int) { ready <- true },
		})
	}()
	<-ready
	wait := func(what string, ok func(Version) bool) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case v := <-got:
				if ok(v) {
					return
				}
			case <-deadline:
				t.Fatalf("no version for %s", what)
			}
		}
	}
	wait("baseline", func(v Version) bool { return v.Path == single && v.Source == "snap" })

	write(t, f, "v2 edited") // plain write
	wait("edit", func(v Version) bool { return v.Path == f && v.Source == "watch" && v.Size == 9 })

	tmp := f + ".tmp-save" // editor-style atomic save
	write(t, tmp, "v3 atomic")
	if err := os.Rename(tmp, f); err != nil {
		t.Fatal(err)
	}
	wait("atomic save", func(v Version) bool { return v.Path == f && v.Size == 9 && v.Source == "watch" && !v.Gone })

	nf := filepath.Join(cfg, "newdir", "new.conf") // a directory created later
	write(t, nf, "fresh")
	wait("new directory", func(v Version) bool { return v.Path == nf })

	write(t, single, "z2") // a single tracked file
	wait("single file", func(v Version) bool { return v.Path == single && v.Source == "watch" })

	os.Remove(nf)
	wait("deletion", func(v Version) bool { return v.Path == nf && v.Gone })

	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestWatchPicksUpTrackedRoots(t *testing.T) {
	s, dir, _ := newStore(t)
	s.Now = time.Now
	old := filepath.Join(dir, "old.conf")
	write(t, old, "o1")
	got := make(chan Version, 32)
	ready := make(chan bool, 1)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- s.Watch(ctx, WatchOpts{
			Debounce:  100 * time.Millisecond,
			Rescan:    time.Hour, // only the tracked-list watch can find the new root in time
			Roots:     func() []string { return s.Tracked([]string{old}) },
			OnVersion: func(v Version) { got <- v },
			OnError:   func(err error) { t.Log(err) },
			Ready:     func(int) { ready <- true },
		})
	}()
	<-ready
	wait := func(what string, ok func(Version) bool) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case v := <-got:
				if ok(v) {
					return
				}
			case <-deadline:
				t.Fatalf("no version for %s", what)
			}
		}
	}
	wait("baseline", func(v Version) bool { return v.Path == old })

	root := filepath.Join(dir, "later")
	f := filepath.Join(root, "app", "app.conf")
	write(t, f, "a1")
	if err := s.Track([]string{root}, false); err != nil { // Track itself does not snap
		t.Fatal(err)
	}
	wait("newly tracked root", func(v Version) bool { return v.Path == f && v.Source == "snap" && v.Note == "track" })

	write(t, f, "a2 edited") // and its files are watched from now on
	wait("edit under the new root", func(v Version) bool { return v.Path == f && v.Source == "watch" && v.Size == 9 })

	if vs, _ := s.Versions(filepath.Join(s.Dir, "index.jsonl")); len(vs) != 0 {
		t.Fatalf("the store versioned itself: %v", vs)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestFilesSkipForeignCheckouts(t *testing.T) {
	s, dir, _ := newStore(t)
	tmux := filepath.Join(dir, "tmux")
	write(t, filepath.Join(tmux, "tmux.conf"), "set -g mouse on")
	plugin := filepath.Join(tmux, "plugins", "catppuccin")
	write(t, filepath.Join(plugin, ".git", "HEAD"), "ref")
	write(t, filepath.Join(plugin, "theme.conf"), "x")
	submodule := filepath.Join(tmux, "plugins", "tpm")
	write(t, filepath.Join(submodule, ".git"), "gitdir: ../../.git/modules/tpm") // a .git file counts too
	write(t, filepath.Join(submodule, "tpm"), "y")
	files := s.Files([]string{tmux})
	if len(files) != 1 || !strings.HasSuffix(files[0], "tmux.conf") {
		t.Fatalf("files %v", files)
	}
	// tracked on its own, a checkout is versioned after all
	if files := s.Files([]string{plugin}); len(files) != 1 || !strings.HasSuffix(files[0], "theme.conf") {
		t.Fatalf("checkout as a root: %v", files)
	}
	if !inCheckout(tmux, filepath.Join(plugin, "theme.conf")) || inCheckout(tmux, filepath.Join(tmux, "tmux.conf")) || inCheckout(plugin, filepath.Join(plugin, "theme.conf")) {
		t.Fatal("inCheckout")
	}
}
