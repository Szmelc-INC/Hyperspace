package hypr

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// VerifyResult is the outcome of Hyprland --verify-config.
type VerifyResult struct {
	Ran    bool // false when Hyprland is not installed
	OK     bool
	Output string // cleaned output on failure
}

// Verify stages dir in a temp copy (with overrides: path relative to dir →
// content) and runs Hyprland --verify-config on it. dofile paths resolve
// relative to the staged hyprland.lua, so the whole tree is checked.
func Verify(dir string, overrides map[string]string) VerifyResult {
	bin, err := exec.LookPath("Hyprland")
	if err != nil {
		return VerifyResult{}
	}
	tmp, err := os.MkdirTemp("", "hyperspace-verify-")
	if err != nil {
		return VerifyResult{Ran: true, Output: err.Error()}
	}
	defer os.RemoveAll(tmp)
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			os.MkdirAll(filepath.Join(tmp, rel), 0o755)
			return nil
		}
		if fi, err := d.Info(); err != nil || fi.Size() > 8<<20 || !fi.Mode().IsRegular() && fi.Mode()&os.ModeSymlink == 0 {
			return nil
		}
		if b, err := os.ReadFile(p); err == nil {
			os.WriteFile(filepath.Join(tmp, rel), b, 0o644)
		}
		return nil
	})
	for rel, content := range overrides {
		p := filepath.Join(tmp, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return VerifyResult{Ran: true, Output: err.Error()}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--verify-config", "-c", filepath.Join(tmp, "hyprland.lua"))
	cmd.Dir = tmp
	out, err := cmd.CombinedOutput()
	text := strings.ReplaceAll(string(out), tmp, dir)
	if err == nil && strings.Contains(text, "config ok") {
		return VerifyResult{Ran: true, OK: true}
	}
	return VerifyResult{Ran: true, Output: cleanVerify(text)}
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func cleanVerify(s string) string {
	s = ansiRe.ReplaceAllString(s, "")
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.Contains(t, "Socket2") || strings.HasPrefix(t, "========") || t == "stack traceback:" ||
			strings.HasPrefix(t, "DEBUG ]") || strings.HasPrefix(t, "LOG ]") || strings.HasPrefix(t, "INFO ]") || strings.HasPrefix(t, "TRACE ]") ||
			strings.HasPrefix(t, "[C]:") || strings.Contains(t, "in function <") {
			continue
		}
		keep = append(keep, t)
	}
	if len(keep) > 12 {
		keep = keep[:12]
	}
	return strings.Join(keep, "\n")
}

// SaveResult describes a save.
type SaveResult struct {
	Files    []string
	Verified bool // Hyprland checked the new config
}

// Save writes every changed data file. With verify, the new files are first
// checked by Hyprland in a staged copy; on failure nothing is written.
func (c *Config) Save(verify bool) (SaveResult, error) {
	res := SaveResult{Files: c.Dirty()}
	if len(res.Files) == 0 {
		return res, nil
	}
	content := map[string]string{}
	for _, f := range res.Files {
		content[f] = c.Render(f)
	}
	if verify {
		over := map[string]string{}
		for f, s := range content {
			over[filepath.Join("hyperspace", f)] = s
		}
		v := Verify(c.Dir, over)
		if v.Ran && !v.OK {
			return res, fmt.Errorf("Hyprland rejected the change, nothing was written:\n%s", v.Output)
		}
		res.Verified = v.Ran
	}
	if err := os.MkdirAll(c.DataDir(), 0o755); err != nil {
		return res, err
	}
	for _, f := range res.Files {
		if err := writeAtomic(filepath.Join(c.DataDir(), f), content[f]); err != nil {
			return res, err
		}
		delete(c.dirty, f)
	}
	return res, nil
}

// Format rewrites every data file in canonical form (no value changes).
func (c *Config) Format() []string {
	var changed []string
	for _, f := range DataFiles {
		if c.Errs[f] != nil {
			continue
		}
		p := filepath.Join(c.DataDir(), f)
		old, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if string(old) != c.Render(f) {
			c.dirty[f] = true
			changed = append(changed, f)
		}
	}
	return changed
}

func writeAtomic(path, content string) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp := path + ".hs-tmp"
	if err := os.WriteFile(tmp, []byte(content), mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoaderCurrent reports whether dir's loader.lua matches this hyperspace.
func LoaderCurrent(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "hyperspace", "loader.lua"))
	return err == nil && string(b) == LoaderLua
}

// WriteLoader installs the embedded loader.lua into dir.
func WriteLoader(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "hyperspace"), 0o755); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "hyperspace", "loader.lua"), LoaderLua)
}
