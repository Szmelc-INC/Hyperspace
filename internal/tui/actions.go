package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
	"github.com/Szmelc-INC/Hyperspace/internal/session"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

var hyprTabs = []int{tabBinds, tabSettings, tabDisplays, tabStartup, tabRules, tabLook}

// tabKey handles the keys whose meaning depends on the tab.
func (m *model) tabKey(s string) tea.Cmd {
	r := m.selected()
	if m.tab == tabHistory {
		return m.historyKey(s, r)
	}
	switch s {
	case "a", "n", "insert":
		return m.add()
	case "e":
		return m.edit()
	case "E":
		return m.editFile()
	case "d", "delete":
		return m.remove()
	case " ":
		return m.toggle()
	case "J", "shift+down":
		return m.move(1)
	case "K", "shift+up":
		return m.move(-1)
	case "c":
		if r != nil && r.col != nil {
			return m.duplicate(r)
		}
		if r != nil && r.prof != nil {
			return m.profileNameForm("Copy profile "+r.prof.Name, "copy", r.prof.Name)
		}
	case "x":
		if r != nil && r.col != nil && r.col.ID == "binds" {
			return m.runBind(r)
		}
		if r != nil && r.prof != nil {
			return m.exportProfile(r.prof.Name)
		}
	case "A":
		if m.tab == tabSettings {
			m.allOptions = !m.allOptions
			m.loadOrErr(tabSettings)
			return m.selectionChanged()
		}
	case "v":
		return m.view(r)
	case "i":
		if r != nil && r.mod != nil {
			return m.installModule(*r.mod)
		}
		if r != nil && r.pkg != nil {
			return m.installPackage(r.pkg.Package)
		}
	case "X":
		if r != nil && r.pkg != nil {
			name := r.pkg.Name
			m.confirm("Uninstall "+name+"?", "Runs pkexec pacman -Rns "+name+" in this terminal (graphical password prompt).", true, func() tea.Cmd {
				return m.execInteractive(core.RemoveCommand([]string{name}), "uninstalled "+name, tabPackages)
			})
		}
	case "s":
		if r != nil && r.mod != nil {
			return m.syncModule(*r.mod)
		}
		if r != nil && r.prof != nil {
			return m.applyProfile(r.prof.Name, true)
		}
	case "r":
		switch {
		case r == nil:
		case r.mod != nil:
			msg, err := m.env.Reload(*r.mod)
			if msg == "" && err == nil {
				msg = "nothing to reload for " + r.mod.Name
			}
			return act(msg, err)
		case r.prof != nil:
			return m.applyProfile(r.prof.Name, false)
		case r.snap != nil:
			return m.restoreSnapshot(r.snap.ID)
		case r.sess != nil:
			return m.restoreSession(r.sess.Name)
		}
	case "u":
		if r != nil && r.prof != nil {
			name := r.prof.Name
			m.confirm("Update profile "+name+"?", "Its files are replaced by the current live configs.", false, func() tea.Cmd {
				mods, _ := m.env.ProfileModules(name)
				_, err := m.env.SaveProfile(name, "", "live", mods, true)
				return act("profile "+name+" updated from live", err, tabProfiles)
			})
		}
	case "R":
		if r != nil && r.prof != nil {
			return m.profileNameForm("Rename profile "+r.prof.Name, "rename", r.prof.Name)
		}
	case "b":
		if r != nil && r.mod != nil {
			return m.backupModules([]core.Module{*r.mod}, "")
		}
	}
	return nil
}

func (m *model) confirm(title, body string, danger bool, yes func() tea.Cmd) {
	m.modal = &confirmModal{title: title, body: body, danger: danger, yes: yes}
}

// commit saves the hypr config: snapshot (live), Hyprland verification,
// write, reload. On failure the in-memory changes are dropped.
func (m *model) commit(what, selKey string) tea.Cmd {
	res, err := cli.CommitHypr(m.env, m.cfg, m.hc, m.snap)
	if err != nil {
		m.cfg = nil
		return func() tea.Msg { return actionMsg{err: err, reload: hyprTabs} }
	}
	if len(res.Files) == 0 {
		return act("nothing changed", nil)
	}
	if res.Verified {
		what += " · verified"
	}
	if m.hc.Live && m.env.Opt.AutoReload && !m.env.Sandbox && hypr.Running() {
		what += " · reloaded"
	}
	if !m.hc.Live {
		what += " (" + m.hc.Label + ")"
	}
	tabs := []int{m.tab}
	return func() tea.Msg { return actionMsg{status: what, reload: tabs, selKey: selKey} }
}

// ── hypr entries ──────────────────────────────────────────────────────────

// display turns a value into editable text (strings raw unless they would
// read back as something else).
func display(v *L.Value) string {
	if v == nil {
		return ""
	}
	if v.Kind == L.String {
		back, err := hypr.ParseInput(v.S, "")
		if err != nil || back.Kind != L.String || back.S != v.S {
			return L.Quote(v.S)
		}
		return v.S
	}
	return L.Inline(v)
}

func optsDisplay(v *L.Value) string {
	if v == nil || v.Kind != L.Table {
		return display(v)
	}
	var names []string
	for _, f := range v.T.Fields {
		if f.Key == "" || f.Val.Kind != L.Bool || !f.Val.B {
			return L.Inline(v)
		}
		names = append(names, f.Key)
	}
	return strings.Join(names, ", ")
}

func isSchemaKey(col *hypr.Collection, k string) bool {
	for _, f := range col.Fields {
		if f.Key == k {
			return true
		}
	}
	return false
}

// otherText lists fields outside the schema as "key = literal" lines.
func otherText(col *hypr.Collection, e *L.Tab) string {
	var lines []string
	if e == nil {
		return ""
	}
	for _, f := range e.Fields {
		if f.Key == "" || f.Key == "skip" || isSchemaKey(col, f.Key) {
			continue
		}
		lines = append(lines, f.Key+" = "+L.Inline(f.Val))
	}
	return strings.Join(lines, "\n")
}

func parseOther(s string) ([]L.Field, error) {
	var out []L.Field
	for n, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if !ok || !L.IsIdent(k) {
			return nil, fmt.Errorf("other fields, line %d: expected key = value", n+1)
		}
		val, err := hypr.ParseInput(strings.TrimSpace(v), "")
		if err != nil {
			return nil, fmt.Errorf("other fields, line %d: %v", n+1, err)
		}
		out = append(out, L.Field{Key: k, Val: val})
	}
	return out, nil
}

// entryForm edits (idx >= 0) or adds (idx < 0) an entry of col; base prefills.
func (m *model) entryForm(col *hypr.Collection, idx int, base *L.Tab) tea.Cmd {
	title := "New " + col.Title
	if idx >= 0 {
		title = "Edit " + col.Title + " " + hypr.EntryKey(col, base)
	}
	var fields []*field
	for _, f := range col.Fields {
		var v *L.Value
		if base != nil {
			v = base.Get(f.Key)
		}
		val := display(v)
		if f.Kind == hypr.FText && v != nil {
			val = v.Text()
		}
		if col.ID == "binds" && f.Key == "opts" {
			val = optsDisplay(v)
		}
		fl := newField(f.Label, val, f.Hint)
		if col.ID == "binds" && f.Key == "dsp" {
			fl.suggest = hypr.Dispatchers()
		}
		if col.ID == "animations" && f.Key == "bezier" && m.cfg != nil {
			fl.suggest = []string{"default"}
			for _, c := range m.cfg.Entries(mustCol("curves")) {
				fl.suggest = append(fl.suggest, c.Get("name").Text())
			}
		}
		fields = append(fields, fl)
	}
	fields = append(fields, newAreaField("Other fields", otherText(col, base), "one per line: key = value (Lua literal)"))
	return m.openForm(newForm(title, col.Help, fields, func(vals []string) (tea.Cmd, error) {
		e := &L.Tab{}
		dsp := ""
		for i, f := range col.Fields {
			text := vals[i]
			if strings.TrimSpace(text) == "" {
				if f.Required {
					return nil, fmt.Errorf("%s is required", strings.ToLower(f.Label))
				}
				continue
			}
			var v *L.Value
			var err error
			switch {
			case col.ID == "binds" && f.Key == "dsp":
				dsp = strings.TrimSpace(text)
				if !hypr.KnownDispatcher(dsp) {
					return nil, fmt.Errorf("unknown dispatcher '%s' — ctrl+t cycles through the known ones", dsp)
				}
				v = L.Str(dsp)
			case col.ID == "binds" && f.Key == "arg":
				v, err = cli.ArgValue(dsp, text)
			case col.ID == "binds" && f.Key == "opts":
				v, err = cli.ParseOpts(text)
			case f.Kind == hypr.FText:
				v = L.Str(text)
			default:
				v, err = hypr.ParseInput(text, "")
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %v", strings.ToLower(f.Label), err)
			}
			if v != nil {
				e.Set(f.Key, v)
			}
		}
		other, err := parseOther(vals[len(vals)-1])
		if err != nil {
			return nil, err
		}
		for _, f := range other {
			if e.Get(f.Key) != nil {
				return nil, fmt.Errorf("%s is set twice", f.Key)
			}
			e.Set(f.Key, f.Val)
		}
		if base != nil && idx >= 0 && base.Get("skip").Truthy() {
			e.Set("skip", L.Boolean(true))
		}
		if err := m.ensureHypr(); err != nil {
			return nil, err
		}
		if err := m.cfg.Put(col, idx, e); err != nil {
			return nil, err
		}
		n := idx
		if n < 0 {
			n = len(m.cfg.Entries(col)) - 1
		}
		verb := "saved "
		if idx < 0 {
			verb = "added "
		}
		return m.commit(verb+col.Title+" "+hypr.EntryKey(col, e), fmt.Sprintf("%s:%d", col.ID, n)), nil
	}))
}

func mustCol(id string) *hypr.Collection { c, _ := hypr.GetCollection(id); return c }

func (m *model) openForm(f *formModal) tea.Cmd {
	m.modal = f
	return nil
}

func (m *model) entry(r *row) *L.Tab {
	if m.ensureHypr() != nil {
		return nil
	}
	ents := m.cfg.Entries(r.col)
	if r.idx < 0 || r.idx >= len(ents) {
		return nil
	}
	return ents[r.idx]
}

func (m *model) duplicate(r *row) tea.Cmd {
	e := m.entry(r)
	if e == nil {
		return nil
	}
	return m.entryForm(r.col, -1, (&L.Value{Kind: L.Table, T: e}).Clone().T)
}

func (m *model) runBind(r *row) tea.Cmd {
	e := m.entry(r)
	if e == nil {
		return nil
	}
	expr := hypr.DispatchExpr(e, m.cfg.Vars())
	if m.env.Sandbox {
		return act("would run: hyprctl dispatch "+expr, nil)
	}
	_, err := hypr.Dispatch(expr)
	return act("ran "+expr, err)
}

// ── add / edit / remove / toggle / move ───────────────────────────────────

func (m *model) add() tea.Cmd {
	r := m.selected()
	switch m.tab {
	case tabComponents:
		m.setStatus("components are fixed — i installs, s syncs, v shows the diff (F1)", true)
	case tabPackages:
		return m.openForm(newForm("Track an extra package", "Extra packages are listed in ~/.local/share/hyperspace/packages and installed with i.",
			[]*field{newField("Package", "", "pacman/AUR name"), newField("Note", "", "optional")},
			func(v []string) (tea.Cmd, error) {
				name := strings.TrimSpace(v[0])
				if err := m.env.SetUserPackage(name, strings.TrimSpace(v[1]), false); err != nil {
					return nil, err
				}
				return func() tea.Msg {
					return actionMsg{status: name + " is tracked — i installs it", reload: []int{tabPackages}, selKey: "pkg:" + name}
				}, nil
			}))
	case tabSettings:
		var paths []string
		for _, o := range hypr.Options() {
			paths = append(paths, o.Path)
		}
		opt := ""
		if r != nil {
			opt = r.opt
		}
		f := newField("Option", opt, "section.key, e.g. general.gaps_in — ctrl+t suggests")
		f.suggest = paths
		return m.openForm(newForm("Set an option", "Values: numbers, true/false, text or Lua literals like { colors = { \"rgba(33ccffee)\" }, angle = 45 }.",
			[]*field{f, newField("Value", "", "number, true/false, text or { … }")},
			func(v []string) (tea.Cmd, error) { return m.saveSetting(strings.TrimSpace(v[0]), v[1]) }))
	case tabProfiles:
		return m.saveProfileForm()
	case tabSessions:
		return m.openForm(newForm("Save the open windows", "Every window's command, working dir, workspace and floating geometry.",
			[]*field{newField("Name", "", "e.g. work, music (empty = timestamp; same name replaces)"), newField("Note", "", "optional")},
			func(v []string) (tea.Cmd, error) {
				s, err := session.Save(m.env, strings.TrimSpace(v[0]), strings.TrimSpace(v[1]))
				if err != nil {
					return nil, err
				}
				return func() tea.Msg {
					return actionMsg{status: fmt.Sprintf("session %s saved (%d windows)", s.Name, len(s.Windows)), reload: []int{tabSessions}, selKey: "sess:" + s.Name}
				}, nil
			}))
	default:
		if err := m.ensureHypr(); err != nil {
			return act("", err)
		}
		ids := tabCollections[m.tab]
		if len(ids) == 1 {
			return m.entryForm(mustCol(ids[0]), -1, nil)
		}
		var opts []choice
		for _, id := range ids {
			c := mustCol(id)
			opts = append(opts, choice{c.Title, firstLine(c.Help)})
		}
		sel := 0
		if r != nil && r.col != nil {
			for i, id := range ids {
				if id == r.col.ID {
					sel = i
				}
			}
		}
		m.modal = &chooseModal{title: "Add to " + tabTitles[m.tab], opts: opts, sel: sel, pick: func(i int) tea.Cmd {
			return m.entryForm(mustCol(ids[i]), -1, nil)
		}}
	}
	return nil
}

func (m *model) edit() tea.Cmd {
	r := m.selected()
	if r == nil {
		return nil
	}
	switch {
	case r.col != nil:
		e := m.entry(r)
		if e == nil {
			return nil
		}
		return m.entryForm(r.col, r.idx, (&L.Value{Kind: L.Table, T: e}).Clone().T)
	case r.opt != "":
		o, _ := hypr.FindOption(r.opt)
		cur := ""
		if m.cfg != nil {
			cur = display(m.cfg.GetSetting(r.opt))
		}
		hint := firstNonEmpty(o.Type, "value")
		if o.Desc != "" {
			hint += " · " + o.Desc
		}
		path := r.opt
		return m.openForm(newForm(path, "Type: "+firstNonEmpty(o.Type, "unknown")+"\n\n"+o.Desc+"\n\nd in the list unsets it (Hyprland's default applies).",
			[]*field{newField("Value", cur, hint)},
			func(v []string) (tea.Cmd, error) { return m.saveSetting(path, v[0]) }))
	case r.mod != nil:
		return m.openEditor(filepath.Join(m.env.Target(*r.mod), r.mod.Main), "saved "+r.mod.Name, tabComponents)
	case r.prof != nil:
		return m.setContext(r.prof.Name)
	case r.snap != nil, r.sess != nil, r.pkg != nil:
		m.setStatus("nothing to edit here — F1 lists what you can do", true)
	}
	return nil
}

func (m *model) saveSetting(path, text string) (tea.Cmd, error) {
	if err := m.ensureHypr(); err != nil {
		return nil, err
	}
	o, _ := hypr.FindOption(path)
	v, err := hypr.ParseInput(text, o.Type)
	if err != nil {
		return nil, err
	}
	if err := m.cfg.SetSetting(path, v); err != nil {
		return nil, err
	}
	return m.commit(path+" = "+L.Inline(v), "opt:"+path), nil
}

func (m *model) remove() tea.Cmd {
	r := m.selected()
	if r == nil {
		return nil
	}
	switch {
	case r.col != nil:
		col, idx, name := r.col, r.idx, r.name
		m.confirm("Delete "+col.Title+" "+name+"?", "It is removed from "+col.File+". Tip: space switches it off instead.", true, func() tea.Cmd {
			if err := m.cfg.Remove(col, idx); err != nil {
				return act("", err)
			}
			return m.commit("deleted "+col.Title+" "+name, "")
		})
	case r.opt != "" && r.set:
		path := r.opt
		m.confirm("Unset "+path+"?", "Hyprland's default value applies again.", false, func() tea.Cmd {
			if err := m.cfg.UnsetSetting(path); err != nil {
				return act("", err)
			}
			return m.commit("unset "+path, "")
		})
	case r.pkg != nil && r.pkg.Repo == "user":
		name := r.pkg.Name
		m.confirm("Stop tracking "+name+"?", "The package stays installed; X uninstalls it.", false, func() tea.Cmd {
			return act("forgot "+name, m.env.SetUserPackage(name, "", true), tabPackages)
		})
	case r.pkg != nil:
		m.setStatus(r.pkg.Name+" is part of Hyperspace — X uninstalls it", true)
	case r.prof != nil:
		name := r.prof.Name
		m.confirm("Delete profile "+name+"?", "Removes "+m.env.Tilde(r.prof.Path)+" for good.", true, func() tea.Cmd {
			if m.hc.Profile == name {
				m.setContext("live")
			}
			return act("deleted profile "+name, m.env.DeleteProfile(name), tabProfiles)
		})
	case r.snap != nil:
		id := r.snap.ID
		m.confirm("Delete snapshot "+id+"?", "This backup is removed permanently.", true, func() tea.Cmd {
			return act("deleted snapshot "+id, m.env.DeleteSnapshot(id), tabProfiles)
		})
	case r.sess != nil:
		name := r.sess.Name
		m.confirm("Delete session "+name+"?", "The saved window list is removed.", true, func() tea.Cmd {
			return act("deleted session "+name, session.Delete(m.env, name), tabSessions)
		})
	case r.mod != nil:
		m.setStatus("modules can't be deleted — v diff, i install, s sync (F1)", true)
	}
	return nil
}

func (m *model) toggle() tea.Cmd {
	r := m.selected()
	if r == nil {
		return nil
	}
	if r.col == nil {
		m.setStatus("no on/off here — F1 lists what you can do", true)
		return nil
	}
	if err := m.ensureHypr(); err != nil {
		return act("", err)
	}
	on, err := m.cfg.Toggle(r.col, r.idx)
	if err != nil {
		return act("", err)
	}
	word := "off"
	if on {
		word = "on"
	}
	return m.commit(r.col.Title+" "+r.name+" "+word, r.key)
}

func (m *model) move(delta int) tea.Cmd {
	r := m.selected()
	if r == nil || r.col == nil || m.filter[m.tab] != "" {
		if r != nil && r.col != nil {
			m.setStatus("clear the filter to reorder (esc)", true)
		}
		return nil
	}
	if err := m.ensureHypr(); err != nil {
		return act("", err)
	}
	to, _ := m.cfg.Move(r.col, r.idx, delta)
	if to == r.idx {
		return nil
	}
	return m.commit("moved "+r.col.Title+" "+r.name, fmt.Sprintf("%s:%d", r.col.ID, to))
}

// ── files and editors ─────────────────────────────────────────────────────

func (m *model) openEditor(path, note string, reload ...int) tea.Cmd {
	ed := editorCmd(m.env.Opt)
	c := exec.Command(ed[0], append(ed[1:], path)...)
	return tea.ExecProcess(c, func(err error) tea.Msg { return execDoneMsg{err: err, note: note, reload: reload} })
}

// editFile opens the data file behind the tab in $EDITOR; afterwards
// Hyprland checks it and (live) reloads.
func (m *model) editFile() tea.Cmd {
	file := "settings.lua"
	if r := m.selected(); r != nil && r.col != nil {
		file = r.col.File
	} else if ids := tabCollections[m.tab]; len(ids) > 0 {
		file = mustCol(ids[0]).File
	} else if m.tab != tabSettings {
		if r := m.selected(); r != nil && r.mod != nil {
			return m.edit()
		}
		m.setStatus("E opens a Hyprland data file — use it on the hypr tabs", true)
		return nil
	}
	return m.editHyprFile(filepath.Join(m.hc.Dir, "hyperspace", file))
}

func (m *model) editHyprFile(path string) tea.Cmd {
	if m.hc.Live && m.env.Opt.Backup {
		m.snap.Add(m.env, path)
		m.snap.Commit()
	}
	ed := editorCmd(m.env.Opt)
	c := exec.Command(ed[0], append(ed[1:], path)...)
	hc, env := m.hc, m.env
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return execDoneMsg{err: err, reload: hyprTabs}
		}
		v := hypr.Verify(hc.Dir, nil)
		if v.Ran && !v.OK {
			return actionMsg{err: fmt.Errorf("Hyprland rejects %s (the snapshot from this session has the old version):\n%s", filepath.Base(path), v.Output), reload: hyprTabs}
		}
		note := "saved " + filepath.Base(path)
		if hc.Live && env.Opt.AutoReload && !env.Sandbox && hypr.Running() {
			hypr.Reload()
			note += " · reloaded"
		}
		return execDoneMsg{note: note, reload: hyprTabs}
	})
}

func (m *model) view(r *row) tea.Cmd {
	if r == nil {
		return nil
	}
	switch {
	case r.mod != nil:
		d := m.env.ModuleDiff(m.env.RepoSource(), *r.mod, true)
		if d == "" {
			m.setStatus(r.mod.Name+": live matches the repo", false)
			return nil
		}
		m.modal = newRawModal("Diff repo → live: "+r.mod.Name, d)
	case r.prof != nil:
		mods, _ := m.env.ProfileModules(r.prof.Name)
		src, _ := m.env.ProfileSource(r.prof.Name)
		var b strings.Builder
		for _, mod := range mods {
			b.WriteString(m.env.ModuleDiff(src, mod, true))
		}
		if b.Len() == 0 {
			m.setStatus("profile "+r.prof.Name+" matches the live configs", false)
			return nil
		}
		m.modal = newRawModal("Diff profile "+r.prof.Name+" → live", b.String())
	case r.snap != nil:
		files, err := m.env.SnapshotFiles(r.snap.ID)
		if err != nil {
			return act("", err)
		}
		m.modal = newTextModal("Snapshot "+r.snap.ID, "## Files\n\n```\n"+strings.Join(files, "\n")+"\n```")
	case r.col != nil || r.opt != "":
		file := "settings.lua"
		if r.col != nil {
			file = r.col.File
		}
		if m.ensureHypr() == nil {
			m.modal = newTextModal(file, "```lua\n"+m.cfg.Render(file)+"```")
		}
	default:
		m.focusDetail = true
	}
	return nil
}

// ── components and packages ───────────────────────────────────────────────

func (m *model) installModule(mod core.Module) tea.Cmd {
	ops := m.env.Plan(m.env.RepoSource(), []core.Module{mod}, false)
	if len(ops) == 0 {
		m.setStatus(mod.Name+" already matches the repo", false)
		return nil
	}
	var list []string
	for _, op := range ops {
		list = append(list, op.State+"  "+m.env.Tilde(op.Dst))
	}
	m.confirm(fmt.Sprintf("Install %s (%d files)?", mod.Name, len(ops)), strings.Join(list, "\n")+"\n\nReplaced files are snapshotted first.", true, func() tea.Cmd {
		id, err := m.env.Apply(ops, false, "install "+mod.Name+" (tui)")
		if err == nil && m.env.Opt.AutoReload {
			m.env.Reload(mod)
		}
		m.cfg = nil
		return act(fmt.Sprintf("installed %s (snapshot %s)", mod.Name, firstNonEmpty(id, "—")), err)
	})
	return nil
}

func (m *model) syncModule(mod core.Module) tea.Cmd {
	ops := m.env.SyncOps(m.env.RepoSource(), []core.Module{mod})
	if len(ops) == 0 {
		m.setStatus(mod.Name+": nothing to sync", false)
		return nil
	}
	var list []string
	for _, op := range ops {
		list = append(list, m.env.Tilde(op.Dst))
	}
	m.confirm(fmt.Sprintf("Copy %d live file(s) into the repo?", len(ops)), strings.Join(list, "\n")+"\n\nRepo: "+m.env.Root, false, func() tea.Cmd {
		return act(fmt.Sprintf("synced %d file(s) into the repo", len(ops)), m.env.Sync(ops), tabComponents)
	})
	return nil
}

func (m *model) backupModules(mods []core.Module, label string) tea.Cmd {
	snap := m.env.NewSnapshot("manual backup (tui)", label)
	for _, mod := range mods {
		base, dst := m.env.RepoSource().Path(mod), m.env.Target(mod)
		for _, rel := range core.ListFiles(base, false) {
			_, d := core.Pair(base, dst, rel)
			if err := snap.Add(m.env, d); err != nil {
				return act("", err)
			}
		}
	}
	id, err := snap.Commit()
	return act("snapshot "+firstNonEmpty(id, "(nothing to save)"), err, tabProfiles)
}

func (m *model) execInteractive(c *exec.Cmd, note string, reload ...int) tea.Cmd {
	if m.env.Sandbox {
		return act("would run: "+strings.Join(c.Args, " "), nil)
	}
	if err := core.CanRun(c); err != nil {
		return act("", err)
	}
	return tea.ExecProcess(c, func(err error) tea.Msg { return execDoneMsg{err: err, note: note, reload: reload} })
}

func (m *model) installPackage(p core.Package) tea.Cmd {
	cmd, err := core.InstallCommand([]core.Package{p})
	if err != nil {
		return act("", err)
	}
	return m.execInteractive(cmd, "installed "+p.Name, tabPackages)
}

// ── profiles, snapshots, sessions ─────────────────────────────────────────

func (m *model) saveProfileForm() tea.Cmd {
	from := newField("From", "live", "live, repo or profile:<name> — ctrl+t suggests")
	from.suggest = []string{"live", "repo"}
	for _, p := range m.env.Profiles() {
		from.suggest = append(from.suggest, "profile:"+p.Name)
	}
	return m.openForm(newForm("Save a profile", "A profile is a full copy of every module's configs. r applies it, s switches to it, e edits its Hyprland settings.",
		[]*field{newField("Name", "", "letters, digits, . _ -"), newField("Note", "", "optional"), from},
		func(v []string) (tea.Cmd, error) {
			name := strings.TrimSpace(v[0])
			p, err := m.env.SaveProfile(name, strings.TrimSpace(v[1]), strings.TrimSpace(v[2]), core.Modules, false)
			if err != nil {
				return nil, err
			}
			return func() tea.Msg {
				return actionMsg{status: fmt.Sprintf("profile %s saved (%d files)", p.Name, p.Files), reload: []int{tabProfiles}, selKey: "prof:" + p.Name}
			}, nil
		}))
}

func (m *model) profileNameForm(title, verb, from string) tea.Cmd {
	return m.openForm(newForm(title, "", []*field{newField("New name", "", "letters, digits, . _ -")},
		func(v []string) (tea.Cmd, error) {
			to := strings.TrimSpace(v[0])
			if err := m.env.RenameProfile(from, to, verb == "copy"); err != nil {
				return nil, err
			}
			if verb == "rename" && m.hc.Profile == from {
				m.setContext(to)
			}
			return func() tea.Msg {
				return actionMsg{status: verb + " " + from + " → " + to, reload: []int{tabProfiles}, selKey: "prof:" + to}
			}, nil
		}))
}

func (m *model) exportProfile(name string) tea.Cmd {
	return m.openForm(newForm("Export profile "+name, "Writes a .tar.gz that 'hyperspace profile import' reads.",
		[]*field{newField("File", m.env.Tilde(filepath.Join(m.env.Home, name+".tar.gz")), "path")},
		func(v []string) (tea.Cmd, error) {
			out := m.env.Expand(strings.TrimSpace(v[0]))
			if err := m.env.ExportProfile(name, out); err != nil {
				return nil, err
			}
			return act("exported "+m.env.Tilde(out), nil), nil
		}))
}

func (m *model) applyProfile(name string, switching bool) tea.Cmd {
	src, err := m.env.ProfileSource(name)
	if err != nil {
		return act("", err)
	}
	mods, _ := m.env.ProfileModules(name)
	ops := m.env.Plan(src, mods, false)
	verb, body := "Apply", fmt.Sprintf("%d live file(s) are replaced by profile %s.", len(ops), name)
	if switching {
		verb = "Switch to"
		if cur := m.env.ActiveProfile(); cur != "" && cur != name {
			body = "The live configs are saved into profile " + cur + " first, then " + body
		}
	}
	m.confirm(verb+" profile "+name+"?", body+"\n\nEverything replaced is snapshotted; running components are reloaded.", true, func() tea.Cmd {
		var id string
		var n int
		var err error
		if switching {
			id, n, err = m.env.SwitchProfile(name)
		} else {
			id, n, err = m.env.ApplyProfile(name, nil)
		}
		if err == nil {
			cli.RerenderDesk(m.env, mods)
		}
		if err == nil && m.env.Opt.AutoReload {
			for _, mod := range mods {
				m.env.Reload(mod)
			}
		}
		m.reload()
		return act(fmt.Sprintf("profile %s active — %d file(s), snapshot %s", name, n, firstNonEmpty(id, "—")), err, tabProfiles)
	})
	return nil
}

func (m *model) restoreSnapshot(id string) tea.Cmd {
	files, err := m.env.SnapshotFiles(id)
	if err != nil {
		return act("", err)
	}
	var list []string
	for i, f := range files {
		if i == 12 {
			list = append(list, fmt.Sprintf("… %d more", len(files)-12))
			break
		}
		list = append(list, m.env.Tilde(f))
	}
	m.confirm("Restore snapshot "+id+"?", strings.Join(list, "\n")+"\n\nThe current versions are snapshotted first.", true, func() tea.Cmd {
		pre, err := m.env.Restore(id)
		m.reload()
		return act("restored "+id+" (previous state: "+firstNonEmpty(pre, "—")+")", err, tabProfiles)
	})
	return nil
}

func (m *model) restoreSession(name string) tea.Cmd {
	m.confirm("Restore session "+name+"?", "Apps of this session that are not open are launched on their saved workspaces, without stealing focus. Open windows are left alone.", false, func() tea.Cmd {
		plan, err := session.Restore(m.env, name)
		n := 0
		for _, l := range plan {
			if l.Reason == "" {
				n++
			}
		}
		return act(fmt.Sprintf("session %s: %d app(s) launched", name, n), err, tabSessions)
	})
	return nil
}

// setContext switches which Hyprland config the hypr tabs edit.
func (m *model) setContext(where string) tea.Cmd {
	hc, err := cli.HyprContext(m.env, where)
	if err != nil {
		return act("", err)
	}
	m.hc, m.cfg = hc, nil
	for _, t := range hyprTabs {
		m.loaded[t] = false
	}
	m.loaded[tabProfiles] = false
	if hc.Live {
		m.setStatus("✔ editing the live config", false)
		return m.switchTab(m.tab)
	}
	m.setStatus("✔ editing "+hc.Label+" — the desktop is untouched; L goes back to live", false)
	if m.tab == tabProfiles {
		return m.switchTab(tabBinds)
	}
	return m.switchTab(m.tab)
}

// ── palette ───────────────────────────────────────────────────────────────

func (m *model) runPalette(cmd, arg string) tea.Cmd {
	if t, ok := tabByName(cmd); ok && len(cmd) > 3 {
		return m.switchTab(t)
	}
	switch cmd {
	case "add":
		return m.add()
	case "edit":
		return m.edit()
	case "delete":
		return m.remove()
	case "toggle":
		return m.toggle()
	case "filter":
		m.filter[m.tab] = arg
		m.cursor[m.tab] = 0
		return m.selectionChanged()
	case "clear":
		m.filter[m.tab] = ""
		return m.selectionChanged()
	case "live", "repo":
		return m.setContext(cmd)
	case "profile":
		if arg == "" {
			return act("", fmt.Errorf("usage: profile <name>"))
		}
		return m.setContext(arg)
	case "set":
		path, val, _ := strings.Cut(arg, " ")
		if path == "" {
			return act("", fmt.Errorf("usage: set <option> <value>"))
		}
		c, err := m.saveSetting(path, val)
		if err != nil {
			return act("", err)
		}
		return c
	case "verify":
		v := hypr.Verify(m.hc.Dir, nil)
		switch {
		case !v.Ran:
			return act("Hyprland is not installed here", nil)
		case v.OK:
			return act(m.hc.Label+" config passes Hyprland --verify-config", nil)
		}
		return act("", fmt.Errorf("Hyprland rejects the %s config:\n%s", m.hc.Label, v.Output))
	case "fmt":
		if err := m.ensureHypr(); err != nil {
			return act("", err)
		}
		if ch := m.cfg.Format(); len(ch) == 0 {
			return act("data files are canonical", nil)
		}
		return m.commit("formatted the data files", "")
	case "reload-hypr":
		if m.env.Sandbox {
			return act("skipped (sandbox)", nil)
		}
		return act("hyprctl reload", hypr.Reload())
	case "save-profile":
		if arg == "" {
			return m.saveProfileForm()
		}
		p, err := m.env.SaveProfile(arg, "", "live", core.Modules, false)
		return act(fmt.Sprintf("profile %s saved (%d files)", arg, p.Files), err, tabProfiles)
	case "save-session":
		s, err := session.Save(m.env, arg, "")
		return act(fmt.Sprintf("session %s saved (%d windows)", s.Name, len(s.Windows)), err, tabSessions)
	case "backup":
		return m.backupModules(core.Modules, arg)
	case "prune":
		keep := 20
		if n, err := strconv.Atoi(arg); err == nil && n >= 0 {
			keep = n
		}
		snaps := m.env.Snapshots()
		if len(snaps) <= keep {
			return act(fmt.Sprintf("%d snapshot(s), nothing to prune", len(snaps)), nil)
		}
		old := snaps[:len(snaps)-keep]
		m.confirm(fmt.Sprintf("Delete %d old snapshot(s)?", len(old)), fmt.Sprintf("The newest %d are kept.", keep), true, func() tea.Cmd {
			for _, s := range old {
				if err := m.env.DeleteSnapshot(s.ID); err != nil {
					return act("", err, tabProfiles)
				}
			}
			return act(fmt.Sprintf("pruned %d snapshot(s)", len(old)), nil, tabProfiles)
		})
		return nil
	case "wizard":
		m.modal = newTextModal("Wizard", wizardMD(m.env))
	case "user":
		return m.editHyprFile(filepath.Join(m.hc.Dir, "user.lua"))
	case "edit-file":
		f := strings.TrimSuffix(firstNonEmpty(arg, "binds"), ".lua") + ".lua"
		return m.editHyprFile(filepath.Join(m.hc.Dir, "hyperspace", f))
	case "all":
		m.allOptions = !m.allOptions
		m.loaded[tabSettings] = false
		return m.switchTab(tabSettings)
	case "reload":
		m.reload()
		return act("reloaded from disk", nil)
	case "theme", "preset", "bar", "wall", "dnd", "panel":
		return m.deskCmd(cmd, arg)
	case "help":
		m.modal = newTextModal("Help — "+tabTitles[m.tab], tabHelp(m.tab))
	case "keys":
		m.modal = newTextModal("Keys", keysHelp)
	case "quit":
		m.quitting = true
		return tea.Quit
	default:
		m.setStatus("unknown command: "+cmd+" (F1 in the palette lists them)", true)
	}
	return nil
}

func wizardMD(e *core.Env) string {
	r := e.Wizard(func() (string, error) {
		v := hypr.Verify(filepath.Join(e.Root, "config", "hypr"), nil)
		if !v.Ran {
			return "skipped", nil
		}
		if v.OK {
			return "", nil
		}
		return v.Output, fmt.Errorf("config error")
	})
	var b strings.Builder
	mark := func(ok bool) string {
		if ok {
			return "✔"
		}
		return "✘"
	}
	fmt.Fprintf(&b, "## Hyprland\n\n- %s %s\n", mark(r.Hyprland.Supported), firstNonEmpty(r.Hyprland.Version, "not found"))
	if r.Config != nil {
		fmt.Fprintf(&b, "- repo config check: **%s**\n", r.Config.State)
	}
	b.WriteString("\n## Programs\n\n")
	for _, p := range r.Programs {
		fmt.Fprintf(&b, "- %s `%s` — %s\n", mark(p.State == "ok"), p.Name, p.Package)
	}
	b.WriteString("\n## Paths referenced by configs\n\n")
	for _, p := range r.Paths {
		fmt.Fprintf(&b, "- %s `%s`\n", mark(p.State == "ok"), p.Path)
	}
	fmt.Fprintf(&b, "\n**%d problem(s)**\n", r.Problems)
	return b.String()
}

var _ = os.Getenv
var _ = ui.P
