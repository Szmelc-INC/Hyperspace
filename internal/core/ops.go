package core

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

// FileOp is one planned file copy/link.
type FileOp struct {
	Module   Module
	Rel      string
	State    string
	Src, Dst string
}

// Plan lists files that install from src would change.
func (e *Env) Plan(src Source, mods []Module, link bool) []FileOp {
	var ops []FileOp
	for _, m := range mods {
		base, dst := src.Path(m), e.Target(m)
		for _, rel := range ListFiles(base, false) {
			s, d := Pair(base, dst, rel)
			if skipGenerated(m, rel, d) {
				continue
			}
			st := FileState(s, d)
			if (link && st == StLinked) || (!link && st == StOK) {
				continue
			}
			ops = append(ops, FileOp{m, rel, st, s, d})
		}
	}
	return ops
}

// Would prints a dry-run action.
func Would(format string, a ...any) {
	ui.Info("  " + ui.Dim("would:") + " " + fmt.Sprintf(format, a...))
}

// Apply performs the planned operations, snapshotting replaced files first.
// It returns the snapshot id ("" when nothing was backed up).
func (e *Env) Apply(ops []FileOp, link bool, reason string) (string, error) {
	snap := e.NewSnapshot(reason, "")
	for _, op := range ops {
		if e.Opt.Backup {
			if err := snap.Add(e, op.Dst); err != nil {
				return snap.ID(), err
			}
		}
		if e.Opt.DryRun {
			if link {
				Would("ln -sfn %s %s", op.Src, op.Dst)
			} else {
				Would("cp %s %s", op.Src, op.Dst)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(op.Dst), 0o755); err != nil {
			return snap.ID(), err
		}
		if link {
			abs, _ := filepath.Abs(op.Src)
			if r, err := filepath.EvalSymlinks(abs); err == nil {
				abs = r
			}
			os.Remove(op.Dst)
			if err := os.Symlink(abs, op.Dst); err != nil {
				return snap.ID(), err
			}
			continue
		}
		if fi, err := os.Lstat(op.Dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			os.Remove(op.Dst)
		}
		if err := CopyFile(op.Src, op.Dst); err != nil {
			return snap.ID(), err
		}
	}
	return snap.Commit()
}

// CopyFile copies a regular file keeping mode and modification time.
// Symlinks are recreated as symlinks.
func CopyFile(src, dst string) error {
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t, err := os.Readlink(src)
		if err != nil {
			return err
		}
		os.Remove(dst)
		return os.Symlink(t, dst)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".hs-tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	os.Chmod(tmp, fi.Mode().Perm())
	os.Chtimes(tmp, fi.ModTime(), fi.ModTime())
	return os.Rename(tmp, dst)
}

// SyncOps lists live files to copy back into the source (tracked, modified).
func (e *Env) SyncOps(src Source, mods []Module) []FileOp {
	var ops []FileOp
	for _, m := range mods {
		base, dst := src.Path(m), e.Target(m)
		for _, rel := range ListFiles(base, false) {
			s, d := Pair(base, dst, rel)
			if IsGenerated(m, rel) {
				continue
			}
			if FileState(s, d) == StModified {
				ops = append(ops, FileOp{m, rel, StModified, s, d})
			}
		}
	}
	return ops
}

// Sync copies modified live files back into the source.
func (e *Env) Sync(ops []FileOp) error {
	for _, op := range ops {
		if e.Opt.DryRun {
			Would("cp %s %s", e.Tilde(op.Dst), op.Src)
			continue
		}
		if err := CopyFile(op.Dst, op.Src); err != nil {
			return err
		}
	}
	return nil
}

// Diff returns a unified diff from a (---) to b (+++).
func Diff(a, b, labelA, labelB string, color bool) string {
	args := []string{"-u"}
	if color {
		args = append(args, "--color=always")
	}
	args = append(args, "--label", labelA, "--label", labelB, a, b)
	out, _ := exec.Command("diff", args...).Output()
	return string(out)
}

// ModuleDiff is the diff of all modified files of a module (source → live).
func (e *Env) ModuleDiff(src Source, m Module, color bool) string {
	var b strings.Builder
	base, dst := src.Path(m), e.Target(m)
	for _, rel := range ListFiles(base, false) {
		s, d := Pair(base, dst, rel)
		if skipGenerated(m, rel, d) || FileState(s, d) != StModified {
			continue
		}
		label := src.Name + ":" + m.Name
		if rel != "." {
			label += "/" + rel
		}
		if !src.Profile {
			label = "repo:" + m.Src
			if rel != "." {
				label += "/" + rel
			}
		}
		b.WriteString(Diff(s, d, label, e.Tilde(d), color))
	}
	return b.String()
}

// ── snapshots ─────────────────────────────────────────────────────────────

// Snapshot is a backup of live files, stored under their absolute paths.
type Snapshot struct {
	id      string
	dir     string
	files   int
	Reason  string `json:"reason"`
	Label   string `json:"label,omitempty"`
	Created string `json:"created"`
	env     *Env
}

// SnapInfo describes a stored snapshot.
type SnapInfo struct {
	ID      string `json:"id"`
	Files   int    `json:"files"`
	Path    string `json:"path"`
	Reason  string `json:"reason,omitempty"`
	Label   string `json:"label,omitempty"`
	Created string `json:"created,omitempty"`
}

func (e *Env) backupsDir() string { return filepath.Join(e.State, "backups") }

// NewSnapshot prepares a snapshot; the directory is created on first Add.
func (e *Env) NewSnapshot(reason, label string) *Snapshot {
	base := time.Now().Format("20060102-150405")
	id := base
	for k := 1; ; k++ {
		if _, err := os.Lstat(filepath.Join(e.backupsDir(), id)); err != nil {
			break
		}
		id = fmt.Sprintf("%s-%d", base, k)
	}
	return &Snapshot{id: id, dir: filepath.Join(e.backupsDir(), id), Reason: reason, Label: label,
		Created: time.Now().Format(time.RFC3339), env: e}
}

// ID is the snapshot id.
func (s *Snapshot) ID() string { return s.id }

// Add copies path (if it exists) into the snapshot.
func (s *Snapshot) Add(e *Env, path string) error {
	if _, err := os.Lstat(path); err != nil {
		return nil
	}
	if e.Opt.DryRun {
		Would("backup %s", e.Tilde(path))
		return nil
	}
	dst := s.dir + path
	if _, err := os.Lstat(dst); err == nil {
		return nil // keep the oldest copy: a snapshot holds the state before the first change
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	s.files++
	return CopyFile(path, dst)
}

// AddTree snapshots every file under dir.
func (s *Snapshot) AddTree(e *Env, dir string) error {
	for _, rel := range ListFiles(dir, false) {
		p, _ := Pair(dir, dir, rel)
		if err := s.Add(e, p); err != nil {
			return err
		}
	}
	return nil
}

// Commit writes the snapshot metadata; returns "" when nothing was saved.
func (s *Snapshot) Commit() (string, error) {
	if s.files == 0 {
		return "", nil
	}
	meta := filepath.Join(s.env.backupsDir(), ".meta")
	if err := os.MkdirAll(meta, 0o755); err != nil {
		return s.id, err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return s.id, os.WriteFile(filepath.Join(meta, s.id+".json"), b, 0o644)
}

// Snapshots lists stored snapshots, oldest first.
func (e *Env) Snapshots() []SnapInfo {
	ents, _ := os.ReadDir(e.backupsDir())
	var out []SnapInfo
	for _, d := range ents {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		p := filepath.Join(e.backupsDir(), d.Name())
		si := SnapInfo{ID: d.Name(), Path: p}
		filepath.WalkDir(p, func(_ string, de fs.DirEntry, err error) error {
			if err == nil && !de.IsDir() {
				si.Files++
			}
			return nil
		})
		var meta Snapshot
		if b, err := os.ReadFile(filepath.Join(e.backupsDir(), ".meta", d.Name()+".json")); err == nil {
			json.Unmarshal(b, &meta)
			si.Reason, si.Label, si.Created = meta.Reason, meta.Label, meta.Created
		}
		out = append(out, si)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ValidID rejects path tricks in user-supplied names.
func ValidID(id string) bool {
	return id != "" && !strings.Contains(id, "/") && !strings.HasPrefix(id, ".")
}

// SnapshotFiles lists the absolute paths stored in a snapshot.
func (e *Env) SnapshotFiles(id string) ([]string, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("invalid snapshot id '%s'", id)
	}
	dir := filepath.Join(e.backupsDir(), id)
	if !isDir(dir) {
		return nil, fmt.Errorf("no snapshot '%s'", id)
	}
	var out []string
	filepath.WalkDir(dir, func(p string, de fs.DirEntry, err error) error {
		if err == nil && !de.IsDir() {
			out = append(out, strings.TrimPrefix(p, dir))
		}
		return nil
	})
	sort.Strings(out)
	return out, nil
}

// Restore puts a snapshot back in place (the current state is snapshotted first).
func (e *Env) Restore(id string) (string, error) {
	files, err := e.SnapshotFiles(id)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(e.backupsDir(), id)
	pre := e.NewSnapshot("before restoring "+id, "")
	for _, f := range files {
		if e.Opt.Backup {
			if err := pre.Add(e, f); err != nil {
				return "", err
			}
		}
		if e.Opt.DryRun {
			Would("cp %s %s", dir+f, f)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return "", err
		}
		if err := CopyFile(dir+f, f); err != nil {
			return "", err
		}
	}
	return pre.Commit()
}

// DeleteSnapshot removes a snapshot and its metadata.
func (e *Env) DeleteSnapshot(id string) error {
	if !ValidID(id) {
		return fmt.Errorf("invalid snapshot id '%s'", id)
	}
	dir := filepath.Join(e.backupsDir(), id)
	if !isDir(dir) {
		return fmt.Errorf("no snapshot '%s'", id)
	}
	os.Remove(filepath.Join(e.backupsDir(), ".meta", id+".json"))
	return os.RemoveAll(dir)
}

// ── reload ────────────────────────────────────────────────────────────────

// Reload makes running components re-read their configs. In a --home
// sandbox nothing is signalled, so tests never touch the real session.
func (e *Env) Reload(m Module) (string, error) {
	if e.Sandbox {
		if m.Reload == "" {
			return "", nil
		}
		return "skipped (sandbox)", nil
	}
	run := func(name string, args ...string) error {
		if e.Opt.DryRun {
			Would("%s %s", name, strings.Join(args, " "))
			return nil
		}
		return exec.Command(name, args...).Run()
	}
	running := func(p string) bool { return exec.Command("pgrep", "-x", p).Run() == nil }
	has := func(b string) bool { _, err := exec.LookPath(b); return err == nil }
	switch m.Name {
	case "hypr":
		if has("hyprctl") {
			return "reloaded", run("hyprctl", "reload")
		}
	case "waybar":
		if running("waybar") {
			return "reloaded", run("pkill", "-SIGUSR2", "-x", "waybar")
		}
	case "dunst":
		if running("dunst") && has("dunstctl") {
			return "reloaded", run("dunstctl", "reload")
		}
	case "kitty":
		if running("kitty") {
			return "reloaded", run("pkill", "-USR1", "-x", "kitty")
		}
	case "cava":
		// USR2 reloads only the colors, so the visualizer keeps running
		if running("cava") {
			return "reloaded", run("pkill", "-USR2", "-x", "cava")
		}
	case "tmux":
		// only when a server runs on the default socket
		if has("tmux") && exec.Command("tmux", "has-session").Run() == nil {
			return "reloaded", run("tmux", "source-file", filepath.Join(e.Target(m), "tmux.conf"))
		}
	}
	return "", nil
}
