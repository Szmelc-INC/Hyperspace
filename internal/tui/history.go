package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/history"
)

// The History tab has two levels: files with history (newest change first)
// and, after enter, the versions of one file (m.histFile). The details pane
// of a version is its diff against the live file.

func (m *model) historyRows() ([]row, error) {
	m.histSvc = cli.HistoryServiceState(m.env)
	s := cli.HistoryStore(m.env)
	if m.histFile != "" {
		vs, err := s.Versions(m.histFile)
		if err != nil {
			return nil, err
		}
		if len(vs) > 0 {
			rows := make([]row, 0, len(vs))
			for i := range vs {
				v := &vs[i]
				id, size := shortSHA(v.SHA), history.Human(v.Size)
				if v.Gone {
					id, size = "deleted", "-"
				}
				rows = append(rows, row{key: versionKey(*v), kind: "version", name: fmt.Sprintf("#%-3d %s", i+1, id),
					value: v.Time.Local().Format("2006-01-02 15:04") + " · " + size + " · " + v.Source,
					desc:  v.Note, hpath: v.Path, hver: v, hnum: i + 1})
			}
			return rows, nil
		}
		m.histFile = "" // forgotten meanwhile: back to the files
	}
	all, err := s.Load()
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(all))
	for p := range all {
		paths = append(paths, p)
	}
	last := func(p string) time.Time { vs := all[p]; return vs[len(vs)-1].Time }
	sort.Slice(paths, func(i, j int) bool {
		if a, b := last(paths[i]), last(paths[j]); !a.Equal(b) {
			return a.After(b)
		}
		return paths[i] < paths[j]
	})
	rows := make([]row, 0, len(paths))
	for _, p := range paths {
		vs := all[p]
		lv := vs[len(vs)-1]
		r := row{key: "hfile:" + p, kind: "file", name: m.env.Tilde(p),
			value: fmt.Sprintf("%d version%s · %s", len(vs), plural(len(vs)), ago(lv.Time.Format(time.RFC3339))), hpath: p, hnum: len(vs)}
		if lv.Gone {
			r.desc, r.warn = "deleted", "deleted"
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func versionKey(v history.Version) string {
	return "hver:" + v.Path + "|" + v.Time.UTC().Format(time.RFC3339Nano) + "|" + v.SHA
}

func shortSHA(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// historyKey handles the History tab's own keys.
func (m *model) historyKey(s string, r *row) tea.Cmd {
	switch s {
	case "a", "n", "insert":
		return m.trackForm()
	case "s":
		return m.historySnap()
	case "r":
		if r == nil {
			return nil
		}
		if r.hver == nil {
			m.setStatus("enter lists the versions of "+r.name+" — r restores the selected one", true)
			return nil
		}
		return m.restoreVersion(*r.hver, r.hnum)
	case "v":
		switch {
		case r == nil:
		case r.hver == nil:
			return m.openHistory(r.hpath)
		case r.hver.Gone:
			m.setStatus("that version records the deletion: nothing to show", true)
		default:
			data, err := cli.HistoryStore(m.env).Read(*r.hver)
			if err != nil {
				return act("", err)
			}
			m.modal = newRawModal(fmt.Sprintf("%s #%d %s", m.env.Tilde(r.hpath), r.hnum, shortSHA(r.hver.SHA)), string(data))
		}
	case "backspace":
		return m.historyBack()
	}
	return nil
}

// openHistory lists the versions of one file.
func (m *model) openHistory(path string) tea.Cmd {
	m.histFile, m.histFilter = path, m.filter[tabHistory]
	m.filter[tabHistory] = ""
	m.cursor[tabHistory], m.offset[tabHistory] = 0, 0
	m.loadOrErr(tabHistory)
	return m.selectionChanged()
}

// historyBack returns from a file's versions to the file list.
func (m *model) historyBack() tea.Cmd {
	if m.histFile == "" {
		return nil
	}
	path := m.histFile
	m.histFile = ""
	m.filter[tabHistory] = m.histFilter
	m.loadOrErr(tabHistory)
	m.selectKey("hfile:" + path)
	return m.selectionChanged()
}

func (m *model) historySnap() tea.Cmd {
	vs, err := cli.HistoryStore(m.env).Snap(cli.HistoryRoots(m.env), "snap", "tui")
	return act(fmt.Sprintf("snap: %d new version%s", len(vs), plural(len(vs))), err, tabHistory)
}

func (m *model) trackForm() tea.Cmd {
	return m.openForm(newForm("Track a path", "Files and directories under a tracked root are versioned on every change "+
		"(by the watcher, `hyperspace history service enable`) and by **s** snap. Its first versions are stored now.",
		[]*field{newField("Path", "", "file or directory, ~ works")},
		func(v []string) (tea.Cmd, error) {
			in := strings.TrimSpace(v[0])
			if in == "" {
				return nil, fmt.Errorf("a path is needed")
			}
			p := history.Clean(m.env.Expand(in))
			s := cli.HistoryStore(m.env)
			if err := s.Track([]string{p}, false); err != nil {
				return nil, err
			}
			vs, err := s.Snap([]string{p}, "snap", "track")
			msg := fmt.Sprintf("tracking %s · %d first version%s", m.env.Tilde(p), len(vs), plural(len(vs)))
			if _, serr := os.Stat(p); serr != nil {
				msg = "tracking " + m.env.Tilde(p) + " (does not exist yet)"
			}
			return act(msg, err, tabHistory), nil
		}))
}

func (m *model) restoreVersion(v history.Version, n int) tea.Cmd {
	name := m.env.Tilde(v.Path)
	if v.Gone {
		m.setStatus("that version records the deletion of "+name+": pick one with content", true)
		return nil
	}
	body := fmt.Sprintf("Writes version #%d (%s, %s, %s) over the live file.\n\nThe current state is stored as a version first, so this can be undone.",
		n, shortSHA(v.SHA), v.Time.Local().Format("2006-01-02 15:04"), v.Source)
	mod, hasMod := cli.HistoryModuleOf(m.env, v.Path)
	reload := hasMod && m.env.Opt.AutoReload && !m.env.Sandbox
	if reload {
		body += "\n\n" + mod.Name + " is reloaded afterwards."
	}
	m.confirm("Restore "+name+"?", body, true, func() tea.Cmd {
		s := cli.HistoryStore(m.env)
		if err := s.Restore(v, "tui"); err != nil {
			return act("", err)
		}
		msg := fmt.Sprintf("restored %s ← #%d %s (the previous state is #2)", name, n, shortSHA(v.SHA))
		if reload {
			if out, err := m.env.Reload(mod); err != nil {
				msg += " · reload " + mod.Name + ": " + err.Error()
			} else if out != "" {
				msg += " · " + out
			}
		}
		sel := ""
		if vs, err := s.Versions(v.Path); err == nil && len(vs) > 0 {
			sel = versionKey(vs[0])
		}
		return func() tea.Msg {
			return actionMsg{status: msg, reload: []int{tabHistory, tabComponents}, selKey: sel}
		}
	})
	return nil
}

// historyDiff is the plain unified diff of version v against the live file.
func (m *model) historyDiff(v history.Version, n int) string {
	head := fmt.Sprintf("#%d %s · %s · %s", n, firstNonEmpty(shortSHA(v.SHA), "deleted"), v.Time.Local().Format("2006-01-02 15:04:05"), v.Source)
	if v.Note != "" {
		head += " · " + v.Note
	}
	head += "\n\n"
	tmp, err := os.MkdirTemp("", "hyperspace-history-")
	if err != nil {
		return head + "✘ " + err.Error()
	}
	defer os.RemoveAll(tmp)
	data := []byte{}
	if !v.Gone {
		if data, err = cli.HistoryStore(m.env).Read(v); err != nil {
			return head + "✘ " + err.Error()
		}
	}
	fa := filepath.Join(tmp, "version")
	if err := os.WriteFile(fa, data, 0o600); err != nil {
		return head + "✘ " + err.Error()
	}
	fb, lb := v.Path, m.env.Tilde(v.Path)+" (live)"
	if _, err := os.Stat(v.Path); err != nil {
		fb, lb = os.DevNull, m.env.Tilde(v.Path)+" (deleted)"
	}
	d := core.Diff(fa, fb, fmt.Sprintf("#%d %s", n, firstNonEmpty(shortSHA(v.SHA), "deleted")), lb, false)
	if d == "" {
		return head + "no difference — the live file matches this version"
	}
	return head + d
}

// styleDiff colours a plain diff and cuts every line to the pane width.
func styleDiff(d string, w int) string {
	lines := strings.Split(strings.TrimRight(d, "\n"), "\n")
	hunks := false // ---/+++ are file headers only before the first hunk (Lua comments start with --)
	for i, l := range lines {
		l = truncate(strings.ReplaceAll(l, "\t", "    "), w)
		switch {
		case i == 0:
			l = sPaneTitle.Render(l)
		case strings.HasPrefix(l, "@@"):
			hunks = true
			l = sRowDesc.Render(l)
		case !hunks && (strings.HasPrefix(l, "+++") || strings.HasPrefix(l, "---")):
			l = sRowDesc.Render(l)
		case strings.HasPrefix(l, "+"):
			l = sOn.Render(l)
		case strings.HasPrefix(l, "-"):
			l = sErr.Render(l)
		case strings.HasPrefix(l, "✘"):
			l = sStatusEr.Render(l)
		default:
			l = sRowValue.Render(l)
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// historyTitle is the list title suffix: the open file and the watcher state.
func (m *model) historyTitle() string {
	t := ""
	if m.histFile != "" {
		t += sFilter.Render("  " + m.env.Tilde(m.histFile))
	}
	switch m.histSvc {
	case "active":
		t += sOn.Render("  ● watcher active")
	case "sandbox":
		t += sRowDesc.Render("  watcher n/a (sandbox)")
	default:
		t += sWarn.Render("  ○ watcher " + m.histSvc)
	}
	return t
}

func (m *model) historyFileMD(r *row) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", r.name)
	fmt.Fprintf(&b, "- **versions** %s\n", r.value)
	if mod, ok := cli.HistoryModuleOf(m.env, r.hpath); ok {
		fmt.Fprintf(&b, "- **module** %s (reloaded after a restore)\n", mod.Name)
	}
	if _, err := os.Stat(r.hpath); err != nil {
		b.WriteString("- **live file** deleted — restoring a version brings it back\n")
	}
	b.WriteString("\n**enter** lists the versions with a diff against the live file; **r** there restores one.\n")
	b.WriteString(m.watcherMD())
	return b.String()
}

func (m *model) watcherMD() string {
	switch m.histSvc {
	case "active":
		return "\nThe watcher (`hyperspace-history.service`) is **active**: every save is versioned.\n"
	case "sandbox":
		return "\nThe watcher service is not used in a `--home` sandbox.\n"
	}
	return "\nThe watcher is **" + m.histSvc + "**: only **s** snap and CLI commands store versions. " +
		"Start it with `hyperspace history service enable`.\n"
}
