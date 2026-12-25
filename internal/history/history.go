// Package history keeps an edit history of every tracked config file: each
// change becomes a version (content-addressed, gzip'd object + one line in an
// append-only index), whoever made it — hyperspace, msh, or you in an editor.
//
// Nothing is deleted on its own. The newest Keep versions of a file are always
// kept, and older ones only become prune candidates after MinAge; `prune`
// lists them and deletes only when told to.
package history

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Version is one stored state of a file.
type Version struct {
	Path   string    `json:"path"`
	Time   time.Time `json:"time"`
	SHA    string    `json:"sha,omitempty"` // sha256 of the content ("" when Gone)
	Size   int64     `json:"size"`
	Mode   uint32    `json:"mode,omitempty"`
	Source string    `json:"source"` // watch | snap | pre-restore | restore | import | <command>
	Note   string    `json:"note,omitempty"`
	Gone   bool      `json:"gone,omitempty"` // the file was deleted at this point
}

// Store is the history directory.
type Store struct {
	Dir     string        // e.g. ~/.local/share/hyperspace/history
	Keep    int           // newest versions per file that are never pruned
	MinAge  time.Duration // versions younger than this are never pruned
	MaxFile int64         // files bigger than this are not versioned
	Now     func() time.Time
}

// Defaults for a new store.
const (
	DefaultKeep    = 10
	DefaultMinAge  = 30 * 24 * time.Hour
	DefaultMaxFile = 2 << 20
)

// Open returns a store in dir with the default rules.
func Open(dir string) *Store {
	return &Store{Dir: dir, Keep: DefaultKeep, MinAge: DefaultMinAge, MaxFile: DefaultMaxFile, Now: time.Now}
}

func (s *Store) index() string   { return filepath.Join(s.Dir, "index.jsonl") }
func (s *Store) objects() string { return filepath.Join(s.Dir, "objects") }
func (s *Store) tracked() string { return filepath.Join(s.Dir, "tracked") }

func (s *Store) objPath(sha string) string {
	return filepath.Join(s.objects(), sha[:2], sha+".gz")
}

// lock takes the store's exclusive lock (writers only).
func (s *Store) lock() (func(), error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.Dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// Load reads the whole index: path -> versions, oldest first.
func (s *Store) Load() (map[string][]Version, error) {
	out := map[string][]Version{}
	f, err := os.Open(s.index())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var v Version
		if json.Unmarshal(sc.Bytes(), &v) == nil && v.Path != "" {
			out[v.Path] = append(out[v.Path], v)
		}
	}
	for p := range out {
		sort.SliceStable(out[p], func(i, j int) bool { return out[p][i].Time.Before(out[p][j].Time) })
	}
	return out, sc.Err()
}

// Versions lists the versions of one file, newest first.
func (s *Store) Versions(path string) ([]Version, error) {
	all, err := s.Load()
	if err != nil {
		return nil, err
	}
	vs := all[Clean(path)]
	out := make([]Version, len(vs))
	for i, v := range vs {
		out[len(vs)-1-i] = v
	}
	return out, nil
}

// Clean makes a path absolute and clean (no symlink resolution: the path is the identity).
func Clean(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

// ErrSkipped says why a file is not versioned.
type ErrSkipped struct{ Why string }

func (e *ErrSkipped) Error() string { return e.Why }

// Capture stores the current content of path as a new version if it differs
// from the newest stored one. A file that vanished gets a "gone" version.
func (s *Store) Capture(path, source, note string) (Version, bool, error) {
	path = Clean(path)
	fi, err := os.Stat(path)
	var data []byte
	missing := errors.Is(err, os.ErrNotExist)
	switch {
	case missing:
	case err != nil:
		return Version{}, false, err
	case fi.IsDir():
		return Version{}, false, &ErrSkipped{"a directory"}
	case !fi.Mode().IsRegular():
		return Version{}, false, &ErrSkipped{"not a regular file"}
	case fi.Size() > s.MaxFile:
		return Version{}, false, &ErrSkipped{fmt.Sprintf("bigger than %d KiB", s.MaxFile>>10)}
	default:
		if data, err = os.ReadFile(path); err != nil {
			return Version{}, false, err
		}
		if bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0 {
			return Version{}, false, &ErrSkipped{"binary"}
		}
	}
	unlock, err := s.lock()
	if err != nil {
		return Version{}, false, err
	}
	defer unlock()
	vs, err := s.Versions(path)
	if err != nil {
		return Version{}, false, err
	}
	v := Version{Path: path, Time: s.Now().UTC().Truncate(time.Millisecond), Source: source, Note: note}
	if missing {
		// gone: record it only when the last version had content
		if len(vs) == 0 || vs[0].Gone {
			return Version{}, false, nil
		}
		v.Gone = true
	} else {
		sum := sha256.Sum256(data)
		v.SHA, v.Size, v.Mode = hex.EncodeToString(sum[:]), int64(len(data)), uint32(fi.Mode().Perm())
		if len(vs) > 0 && !vs[0].Gone && vs[0].SHA == v.SHA {
			return vs[0], false, nil
		}
		if err := s.putObject(v.SHA, data); err != nil {
			return Version{}, false, err
		}
	}
	if !v.Time.After(lastTime(vs)) { // keep the order strict even within one millisecond
		v.Time = lastTime(vs).Add(time.Millisecond)
	}
	return v, true, s.appendIndex(v)
}

func lastTime(vs []Version) time.Time {
	if len(vs) == 0 {
		return time.Time{}
	}
	return vs[0].Time
}

func (s *Store) putObject(sha string, data []byte) error {
	p := s.objPath(sha)
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (s *Store) appendIndex(vs ...Version) error {
	f, err := os.OpenFile(s.index(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, v := range vs {
		if err := enc.Encode(v); err != nil {
			return err
		}
	}
	return f.Sync()
}

// Read returns the content of a version.
func (s *Store) Read(v Version) ([]byte, error) {
	if v.Gone {
		return nil, fmt.Errorf("%s was deleted in that version", v.Path)
	}
	f, err := os.Open(s.objPath(v.SHA))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != v.SHA {
		return nil, fmt.Errorf("object %s is corrupt", v.SHA[:12])
	}
	return data, nil
}

var hexRe = regexp.MustCompile(`^[0-9a-f]{4,64}$`)

// Resolve picks a version: "" or "1" = the newest, "2" = the one before, …;
// or a sha prefix of at least 4 hex digits.
func (s *Store) Resolve(path, ref string) (Version, error) {
	vs, err := s.Versions(path)
	if err != nil {
		return Version{}, err
	}
	if len(vs) == 0 {
		return Version{}, fmt.Errorf("no history for %s", path)
	}
	if ref == "" {
		return vs[0], nil
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(ref, "#")); err == nil {
		if n < 1 || n > len(vs) {
			return Version{}, fmt.Errorf("%s has %d version(s): pick 1-%d", path, len(vs), len(vs))
		}
		return vs[n-1], nil
	}
	if !hexRe.MatchString(ref) {
		return Version{}, fmt.Errorf("bad version %q: a number (1 = newest) or a sha prefix", ref)
	}
	var hit []Version
	for _, v := range vs {
		if strings.HasPrefix(v.SHA, ref) {
			hit = append(hit, v)
		}
	}
	switch {
	case len(hit) == 0:
		return Version{}, fmt.Errorf("no version %s of %s", ref, path)
	case len(hit) > 1 && hit[0].SHA != hit[len(hit)-1].SHA:
		return Version{}, fmt.Errorf("version %s is ambiguous", ref)
	}
	return hit[0], nil
}

// Restore writes version v back to its path. The current content is captured
// first (source "pre-restore"), so a restore can itself be undone.
func (s *Store) Restore(v Version, note string) error {
	data, err := s.Read(v)
	if err != nil {
		return err
	}
	if _, _, err := s.Capture(v.Path, "pre-restore", note); err != nil {
		var sk *ErrSkipped
		if !errors.As(err, &sk) {
			return err
		}
	}
	mode := fs.FileMode(v.Mode)
	if mode == 0 {
		mode = 0o644
	}
	if err := os.MkdirAll(filepath.Dir(v.Path), 0o755); err != nil {
		return err
	}
	tmp := v.Path + ".hyperspace-restore"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, v.Path); err != nil {
		os.Remove(tmp)
		return err
	}
	_, _, err = s.Capture(v.Path, "restore", fmt.Sprintf("restored %s from %s", short(v.SHA), v.Time.Local().Format("2006-01-02 15:04")))
	return err
}

func short(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}

// ── tracking ─────────────────────────────────────────────────────────────

// Tracked returns the roots to version: defaults plus `track`ed paths, minus `untrack`ed ones.
func (s *Store) Tracked(defaults []string) []string {
	add, drop := s.trackList()
	seen := map[string]bool{}
	var out []string
	for _, p := range append(append([]string(nil), defaults...), add...) {
		p = Clean(p)
		if seen[p] || drop[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (s *Store) trackList() (add []string, drop map[string]bool) {
	drop = map[string]bool{}
	b, err := os.ReadFile(s.tracked())
	if err != nil {
		return nil, drop
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "" || strings.HasPrefix(l, "#"):
		case strings.HasPrefix(l, "!"):
			drop[Clean(l[1:])] = true
		default:
			add = append(add, l)
		}
	}
	return add, drop
}

// Track adds (or, with untrack, removes) roots in the tracked list.
func (s *Store) Track(paths []string, untrack bool) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	add, drop := s.trackList()
	set := map[string]bool{}
	for _, p := range add {
		set[Clean(p)] = true
	}
	for _, p := range paths {
		p = Clean(p)
		if untrack {
			delete(set, p)
			drop[p] = true
		} else {
			set[p] = true
			delete(drop, p)
		}
	}
	var lines []string
	lines = append(lines, "# hyperspace history: extra roots (one per line), !path drops a default root")
	for p := range set {
		lines = append(lines, p)
	}
	for p := range drop {
		lines = append(lines, "!"+p)
	}
	sort.Strings(lines[1:])
	return writeAtomic(s.tracked(), []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// skipName lists names never versioned inside tracked directories.
var skipName = regexp.MustCompile(`^(\.git|node_modules|__pycache__|[Cc]ache|watch_later|.*\.(log|lock|pid|sock|sqlite|sqlite3|db|db-journal|db-wal|tmp|swp|swo|bak|hyperspace-restore)|.*~|\.#.*|#.*#)$`)

// Skip reports whether a name inside a tracked directory is ignored.
func Skip(name string) bool { return skipName.MatchString(name) }

// Checkout reports whether dir is a git checkout of its own (it holds .git):
// below a tracked root that is someone else's code — plugin managers clone
// into ~/.config (tmux, zinit, nvim) — and has its own history already. Track
// such a directory as a root of its own to version it anyway.
func Checkout(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// inCheckout reports whether p lies in a checkout strictly below root.
func inCheckout(root, p string) bool {
	for d := filepath.Dir(p); len(d) > len(root) && strings.HasPrefix(d, root+string(os.PathSeparator)); d = filepath.Dir(d) {
		if Checkout(d) {
			return true
		}
	}
	return false
}

// Files expands roots into the regular files to version.
func (s *Store) Files(roots []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range roots {
		fi, err := os.Stat(r)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
			continue
		}
		_ = filepath.WalkDir(r, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if p != r && Skip(d.Name()) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if p == s.Dir || strings.HasPrefix(p, s.Dir+string(os.PathSeparator)) {
				return filepath.SkipDir
			}
			if d.IsDir() && p != r && Checkout(p) {
				return filepath.SkipDir
			}
			if d.IsDir() || seen[p] {
				return nil
			}
			info, err := os.Stat(p) // follows links: linked configs count with their content
			if err != nil || !info.Mode().IsRegular() || info.Size() > s.MaxFile {
				return nil
			}
			seen[p] = true
			out = append(out, p)
			return nil
		})
	}
	sort.Strings(out)
	return out
}

// Snap captures every file under roots; it returns the new versions.
func (s *Store) Snap(roots []string, source, note string) ([]Version, error) {
	var out []Version
	var errs []string
	files := s.Files(roots)
	for _, f := range files {
		v, changed, err := s.Capture(f, source, note)
		var sk *ErrSkipped
		switch {
		case errors.As(err, &sk):
		case err != nil:
			errs = append(errs, err.Error())
		case changed:
			out = append(out, v)
		}
	}
	// files that vanished since their last version
	all, err := s.Load()
	if err != nil {
		return out, err
	}
	live := map[string]bool{}
	for _, f := range files {
		live[f] = true
	}
	for p, vs := range all {
		if live[p] || vs[len(vs)-1].Gone || !under(p, roots) {
			continue
		}
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			if v, changed, err := s.Capture(p, source, note); err == nil && changed {
				out = append(out, v)
			}
		}
	}
	if len(errs) > 0 {
		return out, errors.New(strings.Join(errs, "; "))
	}
	return out, nil
}

func under(p string, roots []string) bool {
	for _, r := range roots {
		if p == r || strings.HasPrefix(p, r+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// ── pruning and sizes ────────────────────────────────────────────────────

// Candidates are versions that may be deleted: beyond the newest Keep of
// their file and older than MinAge. Nothing else is ever a candidate.
func (s *Store) Candidates() ([]Version, error) {
	all, err := s.Load()
	if err != nil {
		return nil, err
	}
	cut := s.Now().Add(-s.MinAge)
	var out []Version
	for _, vs := range all {
		for i := 0; i < len(vs)-s.Keep; i++ { // oldest first; the newest Keep are skipped
			if vs[i].Time.Before(cut) {
				out = append(out, vs[i])
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Time.Before(out[j].Time)
	})
	return out, nil
}

// Delete removes versions (prune candidates or a forgotten file) and the
// objects nobody references any more. It returns the bytes freed on disk.
func (s *Store) Delete(drop []Version) (int64, error) {
	unlock, err := s.lock()
	if err != nil {
		return 0, err
	}
	defer unlock()
	key := func(v Version) string { return v.Path + "\x00" + v.Time.Format(time.RFC3339Nano) + "\x00" + v.SHA }
	gone := map[string]bool{}
	for _, v := range drop {
		gone[key(v)] = true
	}
	all, err := s.Load()
	if err != nil {
		return 0, err
	}
	var keep []Version
	refs := map[string]bool{}
	for _, vs := range all {
		for _, v := range vs {
			if gone[key(v)] {
				continue
			}
			keep = append(keep, v)
			refs[v.SHA] = true
		}
	}
	sort.Slice(keep, func(i, j int) bool { return keep[i].Time.Before(keep[j].Time) })
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, v := range keep {
		if err := enc.Encode(v); err != nil {
			return 0, err
		}
	}
	if err := writeAtomic(s.index(), buf.Bytes(), 0o600); err != nil {
		return 0, err
	}
	var freed int64
	_ = filepath.WalkDir(s.objects(), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		sha := strings.TrimSuffix(d.Name(), ".gz")
		if !refs[sha] {
			if fi, err := d.Info(); err == nil {
				freed += fi.Size()
			}
			_ = os.Remove(p)
		}
		return nil
	})
	return freed, nil
}

// PathUsage is what one file's history takes on disk.
type PathUsage struct {
	Path     string    `json:"path"`
	Versions int       `json:"versions"`
	Bytes    int64     `json:"bytes"` // compressed objects only this file uses, plus its share of shared ones
	Last     time.Time `json:"last"`
	Gone     bool      `json:"gone,omitempty"`
}

// Usage returns the total store size and per-file usage, biggest first.
func (s *Store) Usage() (int64, []PathUsage, error) {
	all, err := s.Load()
	if err != nil {
		return 0, nil, err
	}
	objSize := map[string]int64{}
	users := map[string]int{}
	for _, vs := range all {
		seen := map[string]bool{}
		for _, v := range vs {
			if v.SHA == "" || seen[v.SHA] {
				continue
			}
			seen[v.SHA] = true
			users[v.SHA]++
			if _, ok := objSize[v.SHA]; !ok {
				if fi, err := os.Stat(s.objPath(v.SHA)); err == nil {
					objSize[v.SHA] = fi.Size()
				}
			}
		}
	}
	var out []PathUsage
	for p, vs := range all {
		u := PathUsage{Path: p, Versions: len(vs), Last: vs[len(vs)-1].Time, Gone: vs[len(vs)-1].Gone}
		seen := map[string]bool{}
		for _, v := range vs {
			if v.SHA != "" && !seen[v.SHA] {
				seen[v.SHA] = true
				u.Bytes += objSize[v.SHA] / int64(max(1, users[v.SHA]))
			}
		}
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Path < out[j].Path
	})
	var total int64
	_ = filepath.WalkDir(s.Dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				total += fi.Size()
			}
		}
		return nil
	})
	return total, out, nil
}

// ── export / import ──────────────────────────────────────────────────────

// Export writes a .tar.gz with the index lines of paths (all when empty) and their objects.
func (s *Store) Export(w io.Writer, paths []string) (int, error) {
	all, err := s.Load()
	if err != nil {
		return 0, err
	}
	want := map[string]bool{}
	for _, p := range paths {
		want[Clean(p)] = true
	}
	var vs []Version
	for p, list := range all {
		if len(want) == 0 || want[p] || under(p, paths) {
			vs = append(vs, list...)
		}
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].Time.Before(vs[j].Time) })
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	var idx bytes.Buffer
	enc := json.NewEncoder(&idx)
	shas := map[string]bool{}
	for _, v := range vs {
		if err := enc.Encode(v); err != nil {
			return 0, err
		}
		if v.SHA != "" {
			shas[v.SHA] = true
		}
	}
	put := func(name string, data []byte) error {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), ModTime: s.Now()}); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	if err := put("index.jsonl", idx.Bytes()); err != nil {
		return 0, err
	}
	keys := make([]string, 0, len(shas))
	for k := range shas {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, sha := range keys {
		b, err := os.ReadFile(s.objPath(sha))
		if err != nil {
			return 0, fmt.Errorf("object %s: %w", sha[:12], err)
		}
		if err := put("objects/"+sha[:2]+"/"+sha+".gz", b); err != nil {
			return 0, err
		}
	}
	if err := tw.Close(); err != nil {
		return 0, err
	}
	return len(vs), gz.Close()
}

var objNameRe = regexp.MustCompile(`^objects/([0-9a-f]{2})/([0-9a-f]{64})\.gz$`)

// Import merges an export: versions already present are skipped, every object
// is verified against its name before it is stored.
func (s *Store) Import(r io.Reader) (int, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return 0, err
	}
	tr := tar.NewReader(gz)
	var incoming []Version
	objs := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if h.Size > 64<<20 {
			return 0, fmt.Errorf("%s: too big", h.Name)
		}
		data, err := io.ReadAll(io.LimitReader(tr, h.Size))
		if err != nil {
			return 0, err
		}
		switch m := objNameRe.FindStringSubmatch(h.Name); {
		case h.Name == "index.jsonl":
			sc := bufio.NewScanner(bytes.NewReader(data))
			sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
			for sc.Scan() {
				var v Version
				if err := json.Unmarshal(sc.Bytes(), &v); err != nil || !filepath.IsAbs(v.Path) || (v.SHA != "" && !hexRe.MatchString(v.SHA)) {
					return 0, fmt.Errorf("bad index line: %.80s", sc.Text())
				}
				v.Path = filepath.Clean(v.Path)
				incoming = append(incoming, v)
			}
		case m != nil && m[1] == m[2][:2]:
			zr, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				return 0, fmt.Errorf("%s: %w", h.Name, err)
			}
			plain, err := io.ReadAll(io.LimitReader(zr, 64<<20))
			if err != nil {
				return 0, fmt.Errorf("%s: %w", h.Name, err)
			}
			if sum := sha256.Sum256(plain); hex.EncodeToString(sum[:]) != m[2] {
				return 0, fmt.Errorf("%s: content does not match its name", h.Name)
			}
			objs[m[2]] = plain
		default:
			return 0, fmt.Errorf("unexpected entry %q", h.Name)
		}
	}
	unlock, err := s.lock()
	if err != nil {
		return 0, err
	}
	defer unlock()
	all, err := s.Load()
	if err != nil {
		return 0, err
	}
	have := map[string]bool{}
	for _, vs := range all {
		for _, v := range vs {
			have[v.Path+"\x00"+v.Time.Format(time.RFC3339Nano)+"\x00"+v.SHA] = true
		}
	}
	var add []Version
	for _, v := range incoming {
		k := v.Path + "\x00" + v.Time.Format(time.RFC3339Nano) + "\x00" + v.SHA
		if have[k] {
			continue
		}
		if v.SHA != "" {
			data, ok := objs[v.SHA]
			if !ok {
				if _, err := os.Stat(s.objPath(v.SHA)); err != nil {
					return 0, fmt.Errorf("export lacks object %s", v.SHA[:12])
				}
			} else if err := s.putObject(v.SHA, data); err != nil {
				return 0, err
			}
		}
		have[k] = true
		add = append(add, v)
	}
	if len(add) == 0 {
		return 0, nil
	}
	return len(add), s.appendIndex(add...)
}

func writeAtomic(path string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Human formats bytes: 512 B, 3.4 KiB, 12 MiB.
func Human(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
