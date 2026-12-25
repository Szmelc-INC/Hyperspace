package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/history"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
	"github.com/Szmelc-INC/Hyperspace/internal/session"
)

const (
	tabComponents = iota
	tabPackages
	tabBinds
	tabSettings
	tabDisplays
	tabStartup
	tabRules
	tabLook
	tabProfiles
	tabSessions
	tabHistory
	tabCount
)

var tabTitles = [tabCount]string{"Components", "Packages", "Binds", "Settings", "Displays", "Startup", "Rules", "Look", "Profiles", "Sessions", "History"}

// tabCollections are the hypr collections each tab edits.
var tabCollections = map[int][]string{
	tabBinds:    {"binds"},
	tabDisplays: {"monitors", "devices", "gestures"},
	tabStartup:  {"vars", "env", "autostart"},
	tabRules:    {"window-rules", "workspace-rules", "layer-rules"},
	tabLook:     {"curves", "animations"},
}

var kindLabel = map[string]string{"binds": "bind", "monitors": "monitor", "devices": "device", "gestures": "gesture",
	"vars": "var", "env": "env", "autostart": "exec", "curves": "curve", "animations": "anim",
	"window-rules": "window", "workspace-rules": "wspace", "layer-rules": "layer"}

func tabByName(s string) (int, bool) {
	s = strings.ToLower(s)
	if s == "" {
		return 0, false
	}
	for i, t := range tabTitles {
		if strings.ToLower(t) == s || strings.HasPrefix(strings.ToLower(t), s) && len(s) >= 3 {
			return i, true
		}
	}
	for i, n := range cli.TabNames {
		if n == s {
			return i, true
		}
	}
	return 0, false
}

// row is one line of a tab's list.
type row struct {
	key, kind, name, value, desc string
	on                           *bool
	warn                         string

	col  *hypr.Collection
	idx  int
	opt  string // settings path
	set  bool   // settings: value present in settings.lua
	mod  *core.Module
	st   core.ModStatus
	pkg  *core.PkgState
	prof *core.Profile
	snap *core.SnapInfo
	sess *session.Session

	hpath string           // history: the file
	hver  *history.Version // history: one version of it (nil on the file list)
	hnum  int              // history: version number (1 = newest) or version count
}

func (r *row) matches(f string) bool {
	if f == "" {
		return true
	}
	f = strings.ToLower(f)
	return strings.Contains(strings.ToLower(r.kind+" "+r.name+" "+r.value+" "+r.desc), f)
}

func boolp(b bool) *bool { return &b }

// loadTab fills m.rows[t].
func (m *model) loadTab(t int) error {
	m.loaded[t] = true
	var rows []row
	switch t {
	case tabComponents:
		src := m.env.RepoSource()
		for i := range core.Modules {
			mod := &core.Modules[i]
			st := m.env.Status(src, *mod)
			r := row{key: "mod:" + mod.Name, kind: "module", name: mod.Name, desc: mod.Desc, mod: mod, st: st}
			n := st.OK + st.Linked + st.Modified + st.Missing
			r.value = fmt.Sprintf("%d files", n)
			if st.Linked > 0 {
				r.value += fmt.Sprintf(", %d linked", st.Linked)
			}
			if st.Dirty() {
				r.warn = fmt.Sprintf("%d differ", st.Modified+st.Missing)
			}
			rows = append(rows, r)
		}
	case tabPackages:
		ps := m.env.Packages()
		for i := range ps {
			p := &ps[i]
			r := row{key: "pkg:" + p.Name, kind: p.Repo, name: p.Name, value: p.Version, desc: p.Desc, pkg: p}
			r.on = boolp(p.Installed && p.BinsOK)
			if !p.Installed && p.Required {
				r.warn = "required"
			}
			rows = append(rows, r)
		}
	case tabSettings:
		if err := m.ensureHypr(); err != nil {
			m.rows[t] = nil
			return err
		}
		seen := map[string]bool{}
		for _, s := range m.cfg.Settings() {
			seen[s.Path] = true
			o, _ := hypr.FindOption(s.Path)
			rows = append(rows, row{key: "opt:" + s.Path, kind: "set", name: s.Path, value: L.Inline(s.Value), desc: o.Desc, opt: s.Path, set: true})
		}
		if m.allOptions {
			for _, o := range hypr.Options() {
				if !seen[o.Path] {
					rows = append(rows, row{key: "opt:" + o.Path, kind: "default", name: o.Path, value: "", desc: firstNonEmpty(o.Desc, o.Type), opt: o.Path})
				}
			}
		}
	case tabProfiles:
		ps := m.env.Profiles()
		for i := range ps {
			p := &ps[i]
			r := row{key: "prof:" + p.Name, kind: "profile", name: p.Name, value: fmt.Sprintf("%d files · %s", p.Files, ago(p.Updated)), desc: p.Note, prof: p}
			r.on = boolp(p.Active)
			if m.hc.Profile == p.Name {
				r.warn = "editing"
			}
			rows = append(rows, r)
		}
		snaps := m.env.Snapshots()
		sort.Slice(snaps, func(i, j int) bool { return snaps[i].ID > snaps[j].ID })
		for i := range snaps {
			s := &snaps[i]
			desc := s.Reason
			if s.Label != "" {
				desc += " — " + s.Label
			}
			rows = append(rows, row{key: "snap:" + s.ID, kind: "snapshot", name: s.ID, value: fmt.Sprintf("%d files", s.Files), desc: desc, snap: s})
		}
	case tabHistory:
		hr, err := m.historyRows()
		if err != nil {
			m.rows[t] = nil
			return err
		}
		rows = hr
	case tabSessions:
		ss := session.List(m.env)
		for i := range ss {
			s := &ss[i]
			rows = append(rows, row{key: "sess:" + s.Name, kind: "session", name: s.Name, value: fmt.Sprintf("%d windows · %s", len(s.Windows), ago(s.Created)), desc: s.Note, sess: s})
		}
	default:
		if err := m.ensureHypr(); err != nil {
			m.rows[t] = nil
			return err
		}
		var conflicts map[int][]int
		if t == tabBinds {
			conflicts = m.cfg.Conflicts()
		}
		for _, id := range tabCollections[t] {
			col, _ := hypr.GetCollection(id)
			for i, e := range m.cfg.Entries(col) {
				r := row{key: fmt.Sprintf("%s:%d", id, i), kind: kindLabel[id], name: hypr.EntryKey(col, e),
					value: cli.EntrySummary(col, e), desc: e.Get("desc").Text(), col: col, idx: i}
				r.on = boolp(hypr.Active(e))
				if len(conflicts[i]) > 0 {
					r.warn = "conflict"
				}
				rows = append(rows, r)
			}
		}
	}
	m.rows[t] = rows
	return nil
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}
