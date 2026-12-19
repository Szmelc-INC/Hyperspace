package core

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Report is the wizard result.
type Report struct {
	Root     string       `json:"root"`
	Hyprland HyprCheck    `json:"hyprland"`
	Programs []ProgCheck  `json:"programs"`
	Paths    []PathCheck  `json:"paths"`
	Config   *ConfigCheck `json:"config,omitempty"`
	Problems int          `json:"problems"`
}

type HyprCheck struct {
	Version   string `json:"version"`
	Supported bool   `json:"lua_config_supported"`
}

type ProgCheck struct {
	Name    string `json:"name"`
	Package string `json:"package"`
	UsedBy  string `json:"used_by"`
	State   string `json:"state"`
}

type PathCheck struct {
	Path  string `json:"path"`
	State string `json:"state"`
}

// ConfigCheck is the result of Hyprland --verify-config on the repo config.
type ConfigCheck struct {
	State  string `json:"state"` // ok | error | skipped
	Output string `json:"output,omitempty"`
}

// HyprlandVersion returns the running/installed Hyprland version ("" if none).
func HyprlandVersion() string {
	for _, c := range [][]string{{"hyprctl", "version"}, {"Hyprland", "--version"}} {
		out, err := exec.Command(c[0], c[1:]...).Output()
		if err != nil {
			continue
		}
		m := regexp.MustCompile(`Hyprland ([0-9][0-9.]*)`).FindStringSubmatch(string(out))
		if m != nil {
			return m[1]
		}
	}
	return ""
}

// VersionGE compares dotted versions.
func VersionGE(v, min string) bool {
	a, b := strings.Split(v, "."), strings.Split(min, ".")
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x, _ = strconv.Atoi(a[i])
		}
		if i < len(b) {
			y, _ = strconv.Atoi(b[i])
		}
		if x != y {
			return x > y
		}
	}
	return true
}

var pathRe = regexp.MustCompile(`(\$\{XDG_CONFIG_HOME:-\$HOME/\.config\}|~|\$HOME|/home/[A-Za-z0-9_-]+)/[A-Za-z0-9._/-]+`)
var commentRe = regexp.MustCompile(`^\s*(#|//|--)`)

// ReferencedPaths lists home paths mentioned by the repo configs (comment
// lines skipped: a dead path in a comment is harmless).
func (e *Env) ReferencedPaths() []string {
	seen := map[string]bool{}
	filepath.Walk(filepath.Join(e.Root, "config"), func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || fi.Size() > 1<<20 {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			if commentRe.MatchString(sc.Text()) {
				continue
			}
			for _, m := range pathRe.FindAllString(sc.Text(), -1) {
				seen[strings.TrimRight(m, ".,;:")] = true
			}
		}
		return nil
	})
	var out []string
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Wizard checks programs, the Hyprland version and referenced paths.
// verify (may be nil) runs Hyprland --verify-config on the repo config.
func (e *Env) Wizard(verify func() (string, error)) Report {
	r := Report{Root: e.Root, Programs: []ProgCheck{}, Paths: []PathCheck{}}
	for _, p := range Catalog {
		for _, b := range p.Bins {
			st := "ok"
			if !HasBin(b) {
				st = "missing"
				r.Problems++
			}
			r.Programs = append(r.Programs, ProgCheck{b, p.Name, p.UsedBy, st})
		}
	}
	r.Hyprland.Version = HyprlandVersion()
	r.Hyprland.Supported = r.Hyprland.Version != "" && VersionGE(r.Hyprland.Version, "0.57")
	if !r.Hyprland.Supported {
		r.Problems++
	}
	for _, p := range e.ReferencedPaths() {
		f := p
		switch {
		case strings.HasPrefix(f, "~"):
			f = e.Home + f[1:]
		case strings.HasPrefix(f, "$HOME"):
			f = e.Home + f[5:]
		case strings.HasPrefix(f, "${XDG_CONFIG_HOME:-$HOME/.config}"):
			f = e.CfgBase + f[len("${XDG_CONFIG_HOME:-$HOME/.config}"):]
		}
		st := "ok"
		if _, err := os.Stat(f); err != nil {
			st = "missing"
			r.Problems++
		}
		r.Paths = append(r.Paths, PathCheck{p, st})
	}
	if verify != nil {
		out, err := verify()
		switch {
		case err == nil && out == "skipped":
			r.Config = &ConfigCheck{State: "skipped"}
		case err == nil:
			r.Config = &ConfigCheck{State: "ok"}
		default:
			r.Config = &ConfigCheck{State: "error", Output: out}
			r.Problems++
		}
	}
	return r
}
