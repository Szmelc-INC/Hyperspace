package core

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Profile is a named, complete copy of the environment's configs.
// Layout: <data>/profiles/<name>/{profile.json, files/<module>/…}
type Profile struct {
	Name    string   `json:"name"`
	Note    string   `json:"note,omitempty"`
	Created string   `json:"created"`
	Updated string   `json:"updated"`
	Modules []string `json:"modules"`
	Origin  string   `json:"origin,omitempty"` // live | repo | profile:<name> | import
	Files   int      `json:"files"`
	Active  bool     `json:"active"`
	Path    string   `json:"path"`
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// ValidName checks profile and session names.
func ValidName(n string) error {
	if !nameRe.MatchString(n) {
		return fmt.Errorf("invalid name %q (letters, digits, . _ -; max 64)", n)
	}
	return nil
}

func (e *Env) profilesDir() string { return filepath.Join(e.Data, "profiles") }

// ProfileDir is the directory of a profile.
func (e *Env) ProfileDir(name string) string { return filepath.Join(e.profilesDir(), name) }

// ProfileSource returns the profile as an install/diff source.
func (e *Env) ProfileSource(name string) (Source, error) {
	if err := ValidName(name); err != nil {
		return Source{}, err
	}
	d := e.ProfileDir(name)
	if !isDir(d) {
		return Source{}, fmt.Errorf("no profile '%s' (see 'hyperspace profile list')", name)
	}
	return Source{Name: "profile:" + name, Dir: d, Profile: true}, nil
}

// ActiveProfile is the profile applied last ("" if none).
func (e *Env) ActiveProfile() string {
	b, _ := os.ReadFile(filepath.Join(e.Data, "active-profile"))
	return strings.TrimSpace(string(b))
}

func (e *Env) setActive(name string) error {
	if err := os.MkdirAll(e.Data, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(e.Data, "active-profile"), []byte(name+"\n"), 0o644)
}

// SetActive marks a profile as the active one.
func (e *Env) SetActive(name string) error { return e.setActive(name) }

// GetProfile reads a profile's metadata.
func (e *Env) GetProfile(name string) (Profile, error) {
	src, err := e.ProfileSource(name)
	if err != nil {
		return Profile{}, err
	}
	p := Profile{Name: name}
	if b, err := os.ReadFile(filepath.Join(src.Dir, "profile.json")); err == nil {
		json.Unmarshal(b, &p)
	}
	p.Name, p.Path, p.Active = name, src.Dir, e.ActiveProfile() == name
	p.Files = len(ListFiles(filepath.Join(src.Dir, "files"), false))
	return p, nil
}

// Profiles lists profiles sorted by name.
func (e *Env) Profiles() []Profile {
	ents, _ := os.ReadDir(e.profilesDir())
	var out []Profile
	for _, d := range ents {
		if d.IsDir() && ValidName(d.Name()) == nil {
			if p, err := e.GetProfile(d.Name()); err == nil {
				out = append(out, p)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (e *Env) writeMeta(p Profile) error {
	b, _ := json.MarshalIndent(p, "", "  ")
	return os.WriteFile(filepath.Join(e.ProfileDir(p.Name), "profile.json"), b, 0o644)
}

// captureFiles lists what a profile stores for a module from a base dir.
func (e *Env) captureFiles(m Module, base string) []string {
	if m.Base == "cfg" {
		var out []string
		for _, rel := range ListFiles(base, true) {
			if !IsIgnored(m, rel) {
				out = append(out, rel)
			}
		}
		return out
	}
	// bin and wallpaper modules: only what the repo tracks (wallpaper dirs can be huge)
	var out []string
	for _, rel := range ListFiles(e.RepoSource().Path(m), false) {
		p, _ := Pair(base, base, rel)
		if _, err := os.Stat(p); err == nil {
			out = append(out, rel)
		}
	}
	return out
}

// SaveProfile captures modules into a profile. from is "live" (default),
// "repo" or "profile:<name>". An existing profile is replaced only with overwrite.
func (e *Env) SaveProfile(name, note, from string, mods []Module, overwrite bool) (Profile, error) {
	if err := ValidName(name); err != nil {
		return Profile{}, err
	}
	dir := e.ProfileDir(name)
	prev := Profile{}
	if isDir(dir) {
		if !overwrite {
			return Profile{}, fmt.Errorf("profile '%s' exists — use 'profile update %s' or another name", name, name)
		}
		prev, _ = e.GetProfile(name)
	}
	if from == "" {
		from = "live"
	}
	var srcBase func(Module) string
	switch {
	case from == "live":
		srcBase = e.Target
	case from == "repo":
		srcBase = e.RepoSource().Path
	case strings.HasPrefix(from, "profile:"):
		s, err := e.ProfileSource(strings.TrimPrefix(from, "profile:"))
		if err != nil {
			return Profile{}, err
		}
		if s.Dir == dir {
			return Profile{}, fmt.Errorf("cannot save a profile from itself")
		}
		srcBase = s.Path
	default:
		return Profile{}, fmt.Errorf("unknown source %q (live, repo or profile:<name>)", from)
	}
	if e.Opt.DryRun {
		for _, m := range mods {
			Would("capture %s from %s (%d files)", m.Name, from, len(e.captureFiles(m, srcBase(m))))
		}
		return Profile{Name: name}, nil
	}
	tmp := dir + ".hs-new"
	os.RemoveAll(tmp)
	var names []string
	for _, m := range mods {
		base := srcBase(m)
		files := e.captureFiles(m, base)
		if len(files) == 0 {
			continue
		}
		names = append(names, m.Name)
		dst := filepath.Join(tmp, "files", m.Name)
		for _, rel := range files {
			s, d := Pair(base, dst, rel)
			if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
				return Profile{}, err
			}
			if err := CopyFile(s, d); err != nil {
				os.RemoveAll(tmp)
				return Profile{}, err
			}
		}
	}
	if deskSrc := e.profileDeskSource(from); deskSrc != "" {
		if err := copyDesk(deskSrc, filepath.Join(tmp, "desk")); err != nil {
			os.RemoveAll(tmp)
			return Profile{}, err
		}
	}
	now := time.Now().Format(time.RFC3339)
	p := Profile{Name: name, Note: note, Created: now, Updated: now, Modules: names, Origin: from}
	if prev.Created != "" {
		p.Created = prev.Created
		if note == "" {
			p.Note = prev.Note
		}
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return Profile{}, err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(filepath.Join(tmp, "profile.json"), b, 0o644); err != nil {
		return Profile{}, err
	}
	os.RemoveAll(dir)
	if err := os.Rename(tmp, dir); err != nil {
		return Profile{}, err
	}
	return e.GetProfile(name)
}

// ProfileModules are the modules a profile contains.
func (e *Env) ProfileModules(name string) ([]Module, error) {
	src, err := e.ProfileSource(name)
	if err != nil {
		return nil, err
	}
	var out []Module
	for _, m := range Modules {
		if _, err := os.Stat(src.Path(m)); err == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

// ApplyProfile installs a profile's files over the live configs (snapshot
// first) and marks it active. It returns the snapshot id and the file count.
func (e *Env) ApplyProfile(name string, only []Module) (string, int, error) {
	src, err := e.ProfileSource(name)
	if err != nil {
		return "", 0, err
	}
	mods, _ := e.ProfileModules(name)
	if len(only) > 0 {
		mods = only
	}
	ops := e.Plan(src, mods, false)
	deskDir := filepath.Join(src.Dir, "desk")
	full := len(only) == 0 || len(only) >= len(Modules)
	if full && isDir(deskDir) {
		// the desktop state (theme, bar, wallpapers, dunst settings) and the
		// user themes it may point at travel with the profile
		for _, rel := range ListFiles(deskDir, false) {
			s, d := Pair(deskDir, e.DeskDir(), rel)
			if FileState(s, d) == StOK {
				continue
			}
			ops = append(ops, FileOp{Module{Name: "desktop"}, rel, FileState(s, d), s, d})
		}
	}
	id, err := e.Apply(ops, false, "apply profile "+name)
	if err != nil {
		return id, 0, err
	}
	if !e.Opt.DryRun {
		if err := e.setActive(name); err != nil {
			return id, len(ops), err
		}
	}
	return id, len(ops), nil
}

// SwitchProfile saves the live state into the active profile (so nothing is
// lost), then applies name.
func (e *Env) SwitchProfile(name string) (string, int, error) {
	if _, err := e.ProfileSource(name); err != nil {
		return "", 0, err
	}
	if cur := e.ActiveProfile(); cur != "" && cur != name {
		if _, err := e.ProfileSource(cur); err == nil {
			mods, _ := e.ProfileModules(cur)
			if _, err := e.SaveProfile(cur, "", "live", mods, true); err != nil {
				return "", 0, fmt.Errorf("saving the current profile %s: %w", cur, err)
			}
		}
	}
	return e.ApplyProfile(name, nil)
}

// DeleteProfile removes a profile.
func (e *Env) DeleteProfile(name string) error {
	src, err := e.ProfileSource(name)
	if err != nil {
		return err
	}
	if e.ActiveProfile() == name {
		os.Remove(filepath.Join(e.Data, "active-profile"))
	}
	return os.RemoveAll(src.Dir)
}

// RenameProfile renames a profile (copy=true duplicates it instead).
func (e *Env) RenameProfile(from, to string, copy bool) error {
	src, err := e.ProfileSource(from)
	if err != nil {
		return err
	}
	if err := ValidName(to); err != nil {
		return err
	}
	if isDir(e.ProfileDir(to)) {
		return fmt.Errorf("profile '%s' already exists", to)
	}
	if copy {
		if out, err := exec.Command("cp", "-a", src.Dir, e.ProfileDir(to)).CombinedOutput(); err != nil {
			return fmt.Errorf("copy: %s", strings.TrimSpace(string(out)))
		}
	} else if err := os.Rename(src.Dir, e.ProfileDir(to)); err != nil {
		return err
	}
	p, _ := e.GetProfile(to)
	p.Name = to
	if copy {
		p.Origin = "profile:" + from
		p.Created = time.Now().Format(time.RFC3339)
	}
	p.Updated = time.Now().Format(time.RFC3339)
	if !copy && e.ActiveProfile() == from {
		e.setActive(to)
	}
	return e.writeMeta(p)
}

// SetProfileNote changes a profile's note.
func (e *Env) SetProfileNote(name, note string) error {
	p, err := e.GetProfile(name)
	if err != nil {
		return err
	}
	p.Note = note
	p.Updated = time.Now().Format(time.RFC3339)
	return e.writeMeta(p)
}

// TouchProfile bumps the profile's updated time (after edits).
func (e *Env) TouchProfile(name string) {
	if p, err := e.GetProfile(name); err == nil {
		p.Updated = time.Now().Format(time.RFC3339)
		e.writeMeta(p)
	}
}

// ExportProfile writes a .tar.gz of the profile.
func (e *Env) ExportProfile(name, out string) error {
	src, err := e.ProfileSource(name)
	if err != nil {
		return err
	}
	if b, err := exec.Command("tar", "-czf", out, "-C", e.profilesDir(), filepath.Base(src.Dir)).CombinedOutput(); err != nil {
		return fmt.Errorf("tar: %s", strings.TrimSpace(string(b)))
	}
	return nil
}

// ImportProfile unpacks a profile archive made by ExportProfile.
func (e *Env) ImportProfile(archive, as string) (string, error) {
	list, err := exec.Command("tar", "-tzf", archive).Output()
	if err != nil {
		return "", fmt.Errorf("not a profile archive: %s", archive)
	}
	top := ""
	for _, l := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		if strings.HasPrefix(l, "/") || strings.Contains(l, "..") {
			return "", fmt.Errorf("refusing archive with unsafe path %q", l)
		}
		first, _, _ := strings.Cut(l, "/")
		if top == "" {
			top = first
		} else if top != first {
			return "", fmt.Errorf("archive must contain one profile directory")
		}
	}
	if err := ValidName(top); err != nil {
		return "", err
	}
	name := top
	if as != "" {
		name = as
	}
	if err := ValidName(name); err != nil {
		return "", err
	}
	if isDir(e.ProfileDir(name)) {
		return "", fmt.Errorf("profile '%s' already exists (import with another name)", name)
	}
	tmp, err := os.MkdirTemp(e.Data, ".import-")
	if err != nil {
		if err := os.MkdirAll(e.Data, 0o755); err != nil {
			return "", err
		}
		if tmp, err = os.MkdirTemp(e.Data, ".import-"); err != nil {
			return "", err
		}
	}
	defer os.RemoveAll(tmp)
	if b, err := exec.Command("tar", "-xzf", archive, "-C", tmp, "--no-same-owner").CombinedOutput(); err != nil {
		return "", fmt.Errorf("tar: %s", strings.TrimSpace(string(b)))
	}
	if _, err := os.Stat(filepath.Join(tmp, top, "files")); err != nil {
		return "", fmt.Errorf("archive has no files/ directory — not a Hyperspace profile")
	}
	os.MkdirAll(e.profilesDir(), 0o755)
	if err := os.Rename(filepath.Join(tmp, top), e.ProfileDir(name)); err != nil {
		return "", err
	}
	p, _ := e.GetProfile(name)
	p.Name, p.Origin = name, "import"
	return name, e.writeMeta(p)
}

// profileDeskSource is where a profile save takes the desktop state from.
func (e *Env) profileDeskSource(from string) string {
	switch {
	case from == "live":
		return e.DeskDir()
	case strings.HasPrefix(from, "profile:"):
		return filepath.Join(e.ProfileDir(strings.TrimPrefix(from, "profile:")), "desk")
	}
	return ""
}

// copyDesk copies desktop.conf and user themes (not presets: they are a
// library shared by every profile).
func copyDesk(src, dst string) error {
	var files []string
	if _, err := os.Stat(filepath.Join(src, "desktop.conf")); err == nil {
		files = append(files, "desktop.conf")
	}
	themes, _ := filepath.Glob(filepath.Join(src, "themes", "*.conf"))
	for _, t := range themes {
		files = append(files, filepath.Join("themes", filepath.Base(t)))
	}
	for _, rel := range files {
		d := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
			return err
		}
		if err := CopyFile(filepath.Join(src, rel), d); err != nil {
			return err
		}
	}
	return nil
}
