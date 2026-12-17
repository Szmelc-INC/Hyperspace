package desk

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsURLAndNames(t *testing.T) {
	for s, want := range map[string]bool{
		"https://youtu.be/x": true, "http://a.b/c.gif": true, " https://a.b ": true,
		"file:///etc/passwd": false, "~/a.png": false, "https://": false, "-o https://x": false,
	} {
		if IsURL(s) != want {
			t.Errorf("IsURL(%q) != %v", s, want)
		}
	}
	for in, want := range map[string]string{
		"a b,c.PNG": "a_b_c.png", "ünï.gif": "n.gif", ",,.mp4": "wallpaper.mp4", "ok-1.webm": "ok-1.webm",
	} {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
	if mediaExtOf("https://x/a/b.GIF?x=1") != ".gif" || mediaExtOf("https://youtube.com/watch?v=1") != "" {
		t.Error("mediaExtOf")
	}
}

func TestImportFileAndDirs(t *testing.T) {
	e := sandboxEnv(t)
	d, _ := Open(e)
	pics := filepath.Join(e.Home, "Pictures", "Wallpapers")
	vids := filepath.Join(e.Home, "Videos", "Wallpapers")
	if dir, _ := d.ImportDir(KindImage); dir != pics {
		t.Errorf("image dir %s", dir)
	}
	if dir, _ := d.ImportDir(KindVideo); dir != vids {
		t.Errorf("video dir %s", dir)
	}
	src := filepath.Join(e.Home, "Downloads")
	os.MkdirAll(src, 0o755)
	for _, f := range []string{"my wall,1.png", "loop.gif", "notes.txt"} {
		os.WriteFile(filepath.Join(src, f), []byte("x"), 0o644)
	}
	p, err := d.ImportFile(filepath.Join(src, "my wall,1.png"))
	if err != nil || p != filepath.Join(pics, "my_wall_1.png") {
		t.Fatalf("image import: %s %v", p, err)
	}
	if err := d.SetWall("", p); err != nil {
		t.Errorf("imported file rejected: %v", err)
	}
	p2, _ := d.ImportFile(filepath.Join(src, "my wall,1.png"))
	if p2 != filepath.Join(pics, "my_wall_1-1.png") {
		t.Errorf("second import: %s", p2)
	}
	if g, err := d.ImportFile(filepath.Join(src, "loop.gif")); err != nil || filepath.Dir(g) != vids {
		t.Errorf("gif import: %s %v", g, err)
	}
	if again, _ := d.ImportFile(p); again != p {
		t.Errorf("library file copied again: %s", again)
	}
	if _, err := d.ImportFile(filepath.Join(src, "notes.txt")); err == nil {
		t.Error("text file imported")
	}
	if _, err := d.ImportURL("https://example.com/a.png"); err == nil {
		t.Error("download from sandbox")
	}
	if len(d.Library("")) != 3 {
		t.Errorf("library: %v", d.Library(""))
	}
}

func TestDownloadDirect(t *testing.T) {
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/media/abc": // no extension, typed by content
			w.Write(gif)
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html></html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	e := sandboxEnv(t)
	d, _ := Open(e)
	p, err := d.downloadDirect(srv.URL + "/media/abc")
	if err != nil || filepath.Base(p) != "abc.gif" || !strings.Contains(p, "Videos") {
		t.Fatalf("gif download: %s %v", p, err)
	}
	if b, _ := os.ReadFile(p); string(b) != string(gif) {
		t.Error("content changed")
	}
	if _, err := d.downloadDirect(srv.URL + "/page"); err == nil {
		t.Error("html accepted")
	}
	if _, err := d.downloadDirect(srv.URL + "/missing.png"); err == nil {
		t.Error("404 accepted")
	}
	left, _ := filepath.Glob(filepath.Join(e.Home, "*", "Wallpapers", "*.part"))
	if len(left) != 0 {
		t.Errorf("partial files left: %v", left)
	}
}
