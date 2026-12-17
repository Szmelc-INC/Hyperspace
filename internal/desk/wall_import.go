package desk

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Importing puts files and downloads into the wallpaper library (the
// wall.dirs folders), so they show up in the picker and survive offline
// restores. Images go to the first folder that is not a video folder,
// videos and gifs to the first folder named like one ("video" in its path).

// IsURL tells whether s is an http(s) URL with a host.
func IsURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// ImportDir is the library folder for a media kind.
func (d *Desk) ImportDir(kind string) (string, error) {
	dirs := d.Dirs()
	if len(dirs) == 0 {
		return "", fmt.Errorf("wall.dirs is empty (set it: hyperspace desk set wall.dirs ~/Pictures/Wallpapers)")
	}
	isVideoDir := func(p string) bool { return strings.Contains(strings.ToLower(p), "video") }
	for _, p := range dirs {
		if isVideoDir(p) == (kind == KindVideo) {
			return p, nil
		}
	}
	return dirs[0], nil
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._+-]+`)

// SafeName makes a file name hyprpaper and the state accept (no commas,
// newlines or spaces), keeping the extension.
func SafeName(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	base := strings.TrimSuffix(name, filepath.Ext(name))
	base = strings.Trim(unsafeName.ReplaceAllString(base, "_"), "_.")
	if len(base) > 80 {
		base = base[:80]
	}
	if base == "" {
		base = "wallpaper"
	}
	return base + unsafeName.ReplaceAllString(ext, "")
}

// freePath returns dir/name, or dir/name-N when that is taken.
func freePath(dir, name string) string {
	p := filepath.Join(dir, name)
	ext := filepath.Ext(name)
	for i := 1; exists(p); i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s-%d%s", strings.TrimSuffix(name, ext), i, ext))
	}
	return p
}

// inLibrary tells whether p already lies in one of the wall.dirs.
func (d *Desk) inLibrary(p string) bool {
	for _, dir := range d.Dirs() {
		if rel, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(rel, "..") {
			return true
		}
	}
	return false
}

// ImportFile copies an image, video or gif into the library and returns
// the new path (files already in the library are returned as they are).
func (d *Desk) ImportFile(src string) (string, error) {
	abs, err := filepath.Abs(d.Expand(src))
	if err != nil {
		return "", err
	}
	if !exists(abs) {
		return "", fmt.Errorf("%s: no such file", src)
	}
	kind := MediaKind(abs)
	if kind != KindImage && kind != KindVideo {
		return "", fmt.Errorf("%s: not an image, video or gif", src)
	}
	if d.inLibrary(abs) && !strings.ContainsAny(abs, ",\n") {
		return abs, nil
	}
	dir, err := d.ImportDir(kind)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := freePath(dir, SafeName(filepath.Base(abs)))
	if err := copyFile(abs, dst); err != nil {
		os.Remove(dst)
		return "", err
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// mediaExtOf is the extension of a URL path when it names a wallpaper file.
func mediaExtOf(u string) string {
	pu, err := url.Parse(u)
	if err != nil {
		return ""
	}
	ext := strings.ToLower(path.Ext(pu.Path))
	if imageExt[ext] || videoExt[ext] {
		return ext
	}
	return ""
}

// sniffExt maps a content type (header or sniffed) to a wallpaper extension.
func sniffExt(contentType string, head []byte) string {
	types := []string{strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0])), http.DetectContentType(head)}
	known := map[string]string{
		"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/jxl": ".jxl",
		"image/bmp": ".bmp", "image/gif": ".gif", "video/mp4": ".mp4", "video/webm": ".webm",
		"video/x-matroska": ".mkv", "video/quicktime": ".mov", "video/x-msvideo": ".avi",
	}
	for _, t := range types {
		if e := known[t]; e != "" {
			return e
		}
	}
	return ""
}

// httpClient is replaced by tests.
var httpClient = &http.Client{Timeout: 10 * time.Minute}

// downloadDirect fetches a media URL with plain HTTP. It fails (without
// leaving files behind) when the answer is not an image, video or gif.
func (d *Desk) downloadDirect(u string) (string, error) {
	resp, err := httpClient.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %s", u, resp.Status)
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(resp.Body, head)
	head = head[:n]
	ext := sniffExt(resp.Header.Get("Content-Type"), head)
	if ext == "" {
		ext = mediaExtOf(u)
	}
	if ext == "" {
		return "", fmt.Errorf("%s: not an image, video or gif (%s)", u, resp.Header.Get("Content-Type"))
	}
	kind := KindImage
	if videoExt[ext] {
		kind = KindVideo
	}
	dir, err := d.ImportDir(kind)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	pu, _ := url.Parse(u)
	name := strings.TrimSuffix(path.Base(pu.Path), path.Ext(pu.Path))
	if name == "" || name == "/" || name == "." {
		name = pu.Host
	}
	dst := freePath(dir, SafeName(name+ext))
	tmp := dst + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, io.MultiReader(bytes.NewReader(head), resp.Body))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dst)
	}
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	return dst, nil
}

// downloadYtdlp fetches a page video (YouTube, tenor, giphy, …) with yt-dlp,
// video only (wallpapers have no use for the audio track).
func (d *Desk) downloadYtdlp(u string) (string, error) {
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		return "", fmt.Errorf("yt-dlp is not installed (needed for %s)", u)
	}
	dir, err := d.ImportDir(KindVideo)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "yt-dlp",
		"--no-playlist", "--restrict-filenames", "--no-progress", "--no-warnings", "--no-simulate",
		"-f", "bv*[height<=?2160]/bv*/b",
		"-o", filepath.Join(dir, "%(title).60B-%(id)s.%(ext)s"),
		"--print", "after_move:filepath",
		"--", u)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		return "", fmt.Errorf("yt-dlp: %s", msg)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	p := strings.TrimSpace(lines[len(lines)-1])
	if p == "" || !exists(p) {
		return "", fmt.Errorf("yt-dlp finished but left no file for %s", u)
	}
	if MediaKind(p) == "" {
		return "", fmt.Errorf("%s: downloaded %s, which is not a video or image", u, filepath.Base(p))
	}
	return p, nil
}

// ImportURL downloads a wallpaper: links to media files over HTTP, pages
// (YouTube, gif hosts, …) with yt-dlp, falling back to HTTP for links
// without an extension that still serve an image or video.
func (d *Desk) ImportURL(u string) (string, error) {
	u = strings.TrimSpace(u)
	if !IsURL(u) {
		return "", fmt.Errorf("%s: not an http(s) URL", u)
	}
	if d.Env.Sandbox {
		return "", fmt.Errorf("no downloads from a --home sandbox")
	}
	if mediaExtOf(u) != "" {
		return d.downloadDirect(u)
	}
	p, err := d.downloadYtdlp(u)
	if err == nil {
		return p, nil
	}
	if p2, err2 := d.downloadDirect(u); err2 == nil {
		return p2, nil
	}
	return "", err
}

// Import adds a file or URL to the library and returns its path.
func (d *Desk) Import(src string) (string, error) {
	if IsURL(src) {
		return d.ImportURL(src)
	}
	return d.ImportFile(src)
}
