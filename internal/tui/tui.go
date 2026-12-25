// Package tui is the interactive `hyperspace` manager: tabs for components,
// packages, binds, settings, displays, startup, rules, look, profiles,
// sessions and config history, with context help (F1), a command palette (:) and forms for
// every item. Hyprland edits are verified by Hyprland before they are saved.
package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
)

type model struct {
	env  *core.Env
	w, h int

	tab    int
	rows   [tabCount][]row
	loaded [tabCount]bool
	cursor [tabCount]int
	offset [tabCount]int
	filter [tabCount]string
	errs   [tabCount]string

	filtering bool
	filterIn  textinput.Model

	detail      viewport.Model
	detailKey   string
	focusDetail bool

	modal modal

	status    string
	statusErr bool
	statusAt  time.Time

	hc         cli.HyprCtx
	cfg        *hypr.Config
	snap       *core.Snapshot // one snapshot per TUI run holds the originals
	allOptions bool
	histFile   string // History tab: the file whose versions are listed ("" = file list)
	histFilter string // the file list's filter while a file is open
	histSvc    string // watcher service state, read when the tab loads
	info       map[string]string
	quitting   bool
}

type actionMsg struct {
	status string
	err    error
	reload []int // tabs to reload; nil = none
	selKey string
}
type infoMsg struct{ key, md string }
type execDoneMsg struct {
	err    error
	note   string
	reload []int
}

// Run starts the TUI (registered as cli.TUI by main).
func Run(c *cli.Ctx, startTab string) error {
	initStyles()
	m, err := newModel(c.Env, c.Get("profile"), c.Has("repo"))
	if err != nil {
		return err
	}
	if startTab == "" {
		startTab = c.Opt.TUITab
	}
	if t, ok := tabByName(startTab); ok {
		m.tab = t
	} else if startTab != "" {
		return fmt.Errorf("unknown tab '%s' (%s)", startTab, strings.Join(cli.TabNames, ", "))
	}
	m.loadOrErr(m.tab)
	_, err = tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

func newModel(env *core.Env, profile string, repo bool) (*model, error) {
	fi := textinput.New()
	fi.Prompt = "/ "
	fi.PromptStyle = sFilter
	m := &model{env: env, filterIn: fi, info: map[string]string{}}
	where := "live"
	if profile != "" {
		where = profile
	} else if repo {
		where = "repo"
	}
	hc, err := cli.HyprContext(env, where)
	if err != nil {
		return nil, err
	}
	m.hc = hc
	m.snap = env.NewSnapshot("hyperspace tui session", "")
	return m, nil
}

func (m *model) Init() tea.Cmd { return m.selectionChanged() }

// ── helpers ───────────────────────────────────────────────────────────────

func (m *model) loadOrErr(t int) {
	if err := m.loadTab(t); err != nil {
		m.errs[t] = err.Error()
	} else {
		m.errs[t] = ""
	}
}

func (m *model) ensureHypr() error {
	if m.cfg != nil {
		return nil
	}
	cfg, err := hypr.Load(m.hc.Dir)
	if err != nil {
		return err
	}
	m.cfg = cfg
	return nil
}

func (m *model) visible() []int {
	var idx []int
	for i, r := range m.rows[m.tab] {
		if r.matches(m.filter[m.tab]) {
			idx = append(idx, i)
		}
	}
	return idx
}

func (m *model) selected() *row {
	vis := m.visible()
	c := m.cursor[m.tab]
	if c < 0 || c >= len(vis) {
		return nil
	}
	return &m.rows[m.tab][vis[c]]
}

func (m *model) setStatus(s string, isErr bool) {
	m.status, m.statusErr, m.statusAt = s, isErr, time.Now()
}

func (m *model) listHeight() int { return max(m.h-4, 3) }

func (m *model) clamp() {
	n := len(m.visible())
	c := &m.cursor[m.tab]
	if *c >= n {
		*c = n - 1
	}
	if *c < 0 {
		*c = 0
	}
	h := m.listHeight() - 3
	o := &m.offset[m.tab]
	if *c < *o {
		*o = *c
	}
	if *c >= *o+h {
		*o = *c - h + 1
	}
	if *o < 0 {
		*o = 0
	}
}

func (m *model) selectKey(key string) {
	for vi, i := range m.visible() {
		if m.rows[m.tab][i].key == key {
			m.cursor[m.tab] = vi
			return
		}
	}
}

// selectionChanged refreshes the detail pane and lazily loads extra info.
func (m *model) selectionChanged() tea.Cmd {
	m.clamp()
	m.detailKey = ""
	r := m.selected()
	if r == nil {
		return nil
	}
	if _, ok := m.info[r.key]; ok {
		return nil
	}
	key := r.key
	switch {
	case r.pkg != nil:
		name := r.pkg.Name
		return func() tea.Msg { return infoMsg{key, "```\n" + strings.TrimSpace(core.PackageInfo(name)) + "\n```"} }
	case r.sess != nil:
		s := *r.sess
		return func() tea.Msg { return infoMsg{key, sessionPlanMD(s)} }
	case r.hver != nil:
		v, n := *r.hver, r.hnum
		return func() tea.Msg { return infoMsg{key, m.historyDiff(v, n)} }
	}
	return nil
}

func (m *model) switchTab(t int) tea.Cmd {
	m.tab = (t + tabCount) % tabCount
	m.focusDetail, m.filtering = false, false
	if !m.loaded[m.tab] {
		m.loadOrErr(m.tab)
	}
	return m.selectionChanged()
}

// reload re-reads tabs from disk (all when none given).
func (m *model) reload(tabs ...int) {
	if len(tabs) == 0 {
		m.cfg = nil
		m.info = map[string]string{}
		for t := range tabCount {
			m.loaded[t] = false
		}
		tabs = []int{m.tab}
	}
	for _, t := range tabs {
		if t != tabComponents && t != tabPackages && t != tabProfiles && t != tabSessions {
			m.cfg = nil
		}
		delete(m.info, "")
		m.loadOrErr(t)
	}
	// other hypr tabs show the same config: mark them stale
	for t := range tabCount {
		if t != m.tab && (tabCollections[t] != nil || t == tabSettings) {
			m.loaded[t] = false
		}
	}
	m.info = map[string]string{}
}

func act(status string, err error, reload ...int) tea.Cmd {
	return func() tea.Msg { return actionMsg{status: status, err: err, reload: reload} }
}

// ── update ────────────────────────────────────────────────────────────────

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.detailKey = ""
		m.clamp()
		return m, nil
	case actionMsg:
		if msg.err != nil {
			if strings.Contains(msg.err.Error(), "\n") {
				m.modal = newTextModal("Not saved", "```\n"+msg.err.Error()+"\n```")
				m.setStatus("✘ "+firstLine(msg.err.Error()), true)
			} else {
				m.setStatus("✘ "+msg.err.Error(), true)
			}
		} else if msg.status != "" {
			m.setStatus("✔ "+msg.status, false)
		}
		if msg.reload != nil {
			key := msg.selKey
			if key == "" {
				if r := m.selected(); r != nil {
					key = r.key
				}
			}
			m.reload(msg.reload...)
			m.selectKey(key)
		}
		return m, m.selectionChanged()
	case execDoneMsg:
		if msg.err != nil {
			m.setStatus("✘ "+msg.err.Error(), true)
		} else if msg.note != "" {
			m.setStatus("✔ "+msg.note, false)
		}
		m.reload(msg.reload...)
		return m, m.selectionChanged()
	case infoMsg:
		m.info[msg.key] = msg.md
		m.detailKey = ""
		return m, nil
	}

	if m.modal != nil {
		if k, ok := msg.(tea.KeyMsg); ok && k.String() == "f1" {
			if _, isText := m.modal.(*textModal); !isText {
				prev := m.modal
				m.modal = &helpOverlay{textModal: newTextModal("Help", prev.helpText()), back: prev}
				return m, nil
			}
		}
		prev := m.modal
		next, cmd := prev.update(m, msg)
		if m.modal == prev { // a callback may have opened another dialog: keep it
			m.modal = next
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.MouseMsg:
		return m, m.mouse(msg)
	case tea.KeyMsg:
		if m.filtering {
			return m, m.filterKey(msg)
		}
		return m, m.key(msg)
	}
	return m, nil
}

// helpOverlay shows help over a modal and returns to it.
type helpOverlay struct {
	*textModal
	back modal
}

func (h *helpOverlay) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	next, cmd := h.textModal.update(m, msg)
	if next == nil {
		return h.back, cmd
	}
	return h, cmd
}

func (m *model) filterKey(k tea.KeyMsg) tea.Cmd {
	switch k.String() {
	case "esc":
		m.filtering = false
		m.filter[m.tab] = ""
		m.filterIn.SetValue("")
		return m.selectionChanged()
	case "enter", "down", "up":
		m.filtering = false
		m.filterIn.Blur()
		return m.selectionChanged()
	}
	var cmd tea.Cmd
	m.filterIn, cmd = m.filterIn.Update(k)
	m.filter[m.tab] = m.filterIn.Value()
	m.cursor[m.tab] = 0
	return tea.Batch(cmd, m.selectionChanged())
}

func (m *model) key(k tea.KeyMsg) tea.Cmd {
	s := k.String()
	if m.focusDetail {
		switch s {
		case "esc", "enter", "q", "left", "h":
			m.focusDetail = false
			return nil
		case "j", "down":
			m.detail.ScrollDown(1)
			return nil
		case "k", "up":
			m.detail.ScrollUp(1)
			return nil
		case "pgdown", " ", "ctrl+d":
			m.detail.HalfPageDown()
			return nil
		case "pgup", "ctrl+u":
			m.detail.HalfPageUp()
			return nil
		case "g", "home":
			m.detail.GotoTop()
			return nil
		case "G", "end":
			m.detail.GotoBottom()
			return nil
		}
	}
	n := len(m.visible())
	switch s {
	case "ctrl+c", "q":
		m.quitting = true
		return tea.Quit
	case "tab", "right", "l":
		return m.switchTab(m.tab + 1)
	case "shift+tab", "left", "h":
		return m.switchTab(m.tab - 1)
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return m.switchTab(int(s[0] - '1'))
	case "0":
		return m.switchTab(9)
	case "j", "down":
		m.cursor[m.tab]++
		return m.selectionChanged()
	case "k", "up":
		m.cursor[m.tab]--
		return m.selectionChanged()
	case "pgdown":
		m.cursor[m.tab] += m.listHeight() - 3
		return m.selectionChanged()
	case "pgup":
		m.cursor[m.tab] -= m.listHeight() - 3
		return m.selectionChanged()
	case "home", "g":
		m.cursor[m.tab] = 0
		return m.selectionChanged()
	case "end", "G":
		m.cursor[m.tab] = n - 1
		return m.selectionChanged()
	case "ctrl+d":
		m.detail.HalfPageDown()
	case "ctrl+u":
		m.detail.HalfPageUp()
	case "/":
		m.filtering = true
		m.filterIn.SetValue(m.filter[m.tab])
		m.filterIn.Focus()
		return textinput.Blink
	case "esc":
		if m.filter[m.tab] != "" {
			m.filter[m.tab] = ""
			return m.selectionChanged()
		}
		if m.tab == tabHistory {
			return m.historyBack()
		}
	case "f1":
		m.modal = newTextModal("Help — "+tabTitles[m.tab], tabHelp(m.tab))
	case "?":
		m.modal = newTextModal("Keys", keysHelp)
	case ":":
		m.modal = newPalette()
		return textinput.Blink
	case "ctrl+r", "f5":
		m.reload()
		m.setStatus("✔ reloaded from disk", false)
		return m.selectionChanged()
	case "L":
		if !m.hc.Live {
			return m.setContext("live")
		}
	case "enter":
		if m.tab == tabSettings {
			return m.edit()
		}
		if r := m.selected(); m.tab == tabHistory && r != nil && r.hver == nil {
			return m.openHistory(r.hpath)
		}
		m.focusDetail = true
	default:
		return m.tabKey(s)
	}
	return nil
}

func (m *model) mouse(e tea.MouseMsg) tea.Cmd {
	switch e.Button {
	case tea.MouseButtonWheelUp:
		if m.inDetail(e.X) {
			m.detail.ScrollUp(3)
			return nil
		}
		m.cursor[m.tab]--
		return m.selectionChanged()
	case tea.MouseButtonWheelDown:
		if m.inDetail(e.X) {
			m.detail.ScrollDown(3)
			return nil
		}
		m.cursor[m.tab]++
		return m.selectionChanged()
	case tea.MouseButtonLeft:
		if e.Action != tea.MouseActionPress {
			return nil
		}
		if e.Y == 0 {
			x := lipgloss.Width(m.logo())
			mode := m.tabMode()
			for t := range tabCount {
				w := lipgloss.Width(m.tabLabel(t, mode))
				if e.X >= x && e.X < x+w {
					return m.switchTab(t)
				}
				x += w
			}
			return nil
		}
		top := 4
		if !m.inDetail(e.X) && e.Y >= top && e.Y < top+m.listHeight()-3 {
			m.cursor[m.tab] = m.offset[m.tab] + e.Y - top
			m.focusDetail = false
			return m.selectionChanged()
		}
		if m.inDetail(e.X) {
			m.focusDetail = true
		}
	}
	return nil
}

func (m *model) inDetail(x int) bool { return m.wide() && x >= m.listWidth() }

// ── view ──────────────────────────────────────────────────────────────────

func (m *model) wide() bool     { return m.w >= 100 }
func (m *model) listWidth() int { return max(m.w*48/100, 44) }
func (m *model) logo() string   { return sLogo.Render("◆ hyperspace") + " " }

func (m *model) ctxBadge() string {
	if m.hc.Live {
		return sCtxLive.Render("LIVE")
	}
	return sCtxOther.Render(strings.ToUpper(m.hc.Label))
}

// tabMode: 0 full titles, 1 short, 2 numbers only — whatever fits.
func (m *model) tabMode() int {
	right := lipgloss.Width(m.ctxBadge()) + 2
	for mode := 0; mode < 2; mode++ {
		w := lipgloss.Width(m.logo()) + right
		for t := range tabCount {
			w += lipgloss.Width(m.tabLabel(t, mode))
		}
		if w <= m.w {
			return mode
		}
	}
	return 2
}

func (m *model) tabLabel(t, mode int) string {
	num := strconv.Itoa((t + 1) % 10)
	if t >= 10 { // no digit key reaches it: tab/shift+tab, :history or `hyperspace tui history`
		num = ""
	}
	label := strings.TrimSpace(num + " " + tabTitles[t])
	switch mode {
	case 1:
		label = strings.TrimSpace(num + " " + tabTitles[t][:3])
	case 2:
		label = firstNonEmpty(num, tabTitles[t][:1])
	}
	if t == m.tab {
		if mode == 2 {
			label = strings.TrimSpace(num + " " + tabTitles[t])
		}
		return sTabActive.Render(label)
	}
	return sTab.Render(label)
}

func (m *model) View() string {
	if m.quitting || m.w == 0 {
		return ""
	}
	mode := m.tabMode()
	header := m.logo()
	for t := range tabCount {
		header += m.tabLabel(t, mode)
	}
	right := m.ctxBadge()
	if gap := m.w - lipgloss.Width(header) - lipgloss.Width(right); gap > 0 {
		header += strings.Repeat(" ", gap) + right
	}
	header = lipgloss.NewStyle().MaxWidth(m.w).Render(header)

	bodyH := m.h - 2
	var body string
	if m.wide() {
		lw := m.listWidth()
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.listView(lw, bodyH), m.detailView(m.w-lw, bodyH))
	} else if m.focusDetail {
		body = m.detailView(m.w, bodyH)
	} else {
		body = m.listView(m.w, bodyH)
	}
	view := lipgloss.JoinVertical(lipgloss.Left, header, body, m.footer())
	if m.modal != nil {
		return placeOver(view, m.modal.view(m.w, m.h), m.w, m.h)
	}
	return view
}

func (m *model) listView(w, h int) string {
	style := sPane
	if !m.focusDetail {
		style = sPaneActive
	}
	inner := w - 2
	title := sPaneTitle.Render(tabTitles[m.tab])
	if f := m.filter[m.tab]; f != "" || m.filtering {
		if m.filtering {
			title += "  " + m.filterIn.View()
		} else {
			title += "  " + sFilter.Render("/"+f)
		}
	}
	vis := m.visible()
	title += sRowDesc.Render(fmt.Sprintf("  %d/%d", min(m.cursor[m.tab]+1, len(vis)), len(vis)))
	if m.tab == tabSettings && m.allOptions {
		title += sRowDesc.Render("  all options")
	}
	if m.tab == tabHistory {
		title += m.historyTitle()
	}
	lines := []string{lipgloss.NewStyle().MaxWidth(inner).Render(" " + title), ""}
	if e := m.errs[m.tab]; e != "" {
		lines = append(lines, sStatusEr.Width(inner).Render(" ✘ "+e))
	}
	if len(vis) == 0 && m.errs[m.tab] == "" {
		lines = append(lines, sHint.Render(" "+emptyHint(m.tab, m.filter[m.tab] != "")))
	}
	rowsH := h - 2 - len(lines)
	start := m.offset[m.tab]
	for i := start; i < len(vis) && i < start+rowsH; i++ {
		lines = append(lines, m.rowLine(&m.rows[m.tab][vis[i]], i == m.cursor[m.tab], inner))
	}
	for len(lines) < h-2 {
		lines = append(lines, "")
	}
	return style.Width(inner).Height(h - 2).Render(strings.Join(lines[:h-2], "\n"))
}

func (m *model) rowLine(r *row, sel bool, w int) string {
	mark := "  "
	switch {
	case r.warn != "" && (r.warn == "conflict" || r.warn == "required" || strings.HasSuffix(r.warn, "differ")):
		mark = sWarn.Render("! ")
	case r.on != nil && *r.on:
		mark = sOn.Render("● ")
	case r.on != nil:
		mark = sOff.Render("○ ")
	case r.snap != nil:
		mark = sRowDesc.Render("◷ ")
	case r.sess != nil:
		mark = sRowDesc.Render("▣ ")
	case r.hver != nil && r.hver.Gone, r.hpath != "" && r.warn == "deleted":
		mark = sWarn.Render("✘ ")
	case r.hpath != "":
		mark = sRowDesc.Render("◷ ")
	case r.mod != nil:
		mark = sOn.Render("◆ ")
	case r.opt != "" && !r.set:
		mark = sRowDesc.Render("· ")
	}
	kindW := 0
	kind := ""
	if multiKind(m.tab) {
		kindW = 8
		kind = pad(r.kind, kindW)
	}
	nameW := min(max((w-kindW)*2/5, 12), 34)
	if m.tab == tabSettings {
		nameW = min(max(w/2, 16), 40)
	} else if r.value == "" {
		nameW = max(nameW, (w-kindW)*3/5) // e.g. autostart: the command is the name
	} else if r.hpath != "" && r.hver == nil {
		nameW = max(nameW, w*11/20) // history files: the path is what matters
	}
	name := truncate(r.name, nameW)
	if r.hpath != "" && r.hver == nil {
		name = truncLeft(r.name, nameW)
	}
	rest := r.value
	if r.desc != "" && m.tab != tabSettings {
		if rest != "" {
			rest += "  "
		}
		rest += "— " + r.desc
	}
	if m.tab == tabSettings && r.value == "" {
		rest = r.desc
	}
	restW := w - 3 - kindW - nameW - 2
	if sel {
		line := "▌" + strings.TrimSpace(stripANSI(mark)) + " " + kind + pad(name, nameW) + "  " + truncate(rest, max(restW, 0))
		return sRowSel.Width(w).Render(line)
	}
	nameStyle := sRowName
	if r.on != nil && !*r.on {
		nameStyle = sOff
	}
	val := sRowValue.Render(truncate(rest, max(restW, 0)))
	if m.tab == tabSettings && !r.set {
		val = sRowDesc.Render(truncate(rest, max(restW, 0)))
		nameStyle = sOff
	}
	return " " + mark + sKind.Render(kind) + nameStyle.Render(pad(name, nameW)) + "  " + val
}

func multiKind(t int) bool {
	return len(tabCollections[t]) > 1 || t == tabProfiles || t == tabPackages
}

func emptyHint(t int, filtered bool) string {
	if filtered {
		return "nothing matches the filter — esc clears it"
	}
	switch t {
	case tabBinds:
		return "no binds yet — press a to add one"
	case tabSettings:
		return "no options set — a adds one, A shows every option"
	case tabDisplays:
		return "no monitors or devices — a adds one"
	case tabStartup:
		return "nothing here — a adds a variable, env var or autostart command"
	case tabRules:
		return "no rules yet — a adds one"
	case tabLook:
		return "no curves or animations — a adds one"
	case tabProfiles:
		return "no profiles yet — a saves the live configs as one"
	case tabSessions:
		return "no sessions yet — a saves the open windows"
	case tabHistory:
		return "no history yet — s stores the tracked files now, a tracks a path"
	}
	return "nothing here"
}

func (m *model) detailView(w, h int) string {
	style := sPane
	if m.focusDetail {
		style = sPaneActive
	}
	inner := w - 2
	r := m.selected()
	key := fmt.Sprintf("tab:%d|%d", m.tab, w)
	if r != nil {
		key = fmt.Sprintf("%s|%d|%d|%s", r.key, w, len(m.info[r.key]), r.value)
	}
	if m.detail.Width != inner-2 || m.detail.Height != h-4 {
		m.detail = viewport.New(inner-2, h-4)
		m.detailKey = ""
	}
	if key != m.detailKey {
		if r != nil && r.hver != nil { // a diff: plain text, styled here
			d, ok := m.info[r.key]
			if !ok {
				d = "computing the diff…"
			}
			m.detail.SetContent(styleDiff(d, inner-2))
		} else {
			md := tabHelp(m.tab)
			if r != nil {
				md = m.detailMD(r)
			}
			m.detail.SetContent(renderMarkdown(md, inner-4))
		}
		m.detail.GotoTop()
		m.detailKey = key
	}
	title := sPaneTitle.Render("Details")
	if m.detail.TotalLineCount() > m.detail.Height {
		title += sRowDesc.Render(fmt.Sprintf("  %d%%", int(m.detail.ScrollPercent()*100)))
	}
	return style.Width(inner).Height(h - 2).Render(" " + title + "\n\n" + m.detail.View())
}

func (m *model) footer() string {
	if m.status != "" && time.Since(m.statusAt) < 8*time.Second {
		st := sStatusOK
		if m.statusErr {
			st = sStatusEr
		}
		return lipgloss.NewStyle().MaxWidth(m.w).Render(" " + st.Render(m.status))
	}
	k := func(key, label string) string { return sKey.Render(key) + sFooter.Render(" "+label+"  ") }
	var parts []string
	switch m.tab {
	case tabComponents:
		parts = []string{k("i", "install"), k("s", "sync→repo"), k("v", "diff"), k("r", "reload"), k("e", "edit")}
	case tabPackages:
		parts = []string{k("i", "install"), k("X", "uninstall"), k("a", "track"), k("d", "forget")}
	case tabSettings:
		parts = []string{k("enter", "edit"), k("a", "add"), k("d", "unset"), k("A", "all options")}
	case tabProfiles:
		parts = []string{k("a", "save"), k("r", "apply/restore"), k("s", "switch"), k("e", "edit"), k("v", "diff"), k("d", "delete")}
	case tabSessions:
		parts = []string{k("a", "save"), k("r", "restore"), k("d", "delete")}
	case tabHistory:
		if m.histFile == "" {
			parts = []string{k("enter", "versions"), k("s", "snap now"), k("a", "track")}
		} else {
			parts = []string{k("r", "restore"), k("v", "view"), k("enter", "scroll diff"), k("esc", "back"), k("s", "snap now"), k("a", "track")}
		}
	case tabBinds:
		parts = []string{k("␣", "on/off"), k("a", "add"), k("e", "edit"), k("x", "run"), k("J/K", "move"), k("d", "delete")}
	default:
		parts = []string{k("␣", "on/off"), k("a", "add"), k("e", "edit"), k("J/K", "move"), k("d", "delete")}
	}
	parts = append(parts, k("/", "filter"), k("F1", "help"), k(":", "cmd"), k("q", "quit"))
	return lipgloss.NewStyle().MaxWidth(m.w).Render(" " + strings.Join(parts, ""))
}

// ── rendering helpers ─────────────────────────────────────────────────────

var mdCache = map[string]string{}

func renderMarkdown(md string, width int) string {
	width = max(width, 20)
	key := strconv.Itoa(width) + "\x00" + md
	if out, ok := mdCache[key]; ok {
		return out
	}
	r, err := glamour.NewTermRenderer(glamour.WithStyles(mdStyle()), glamour.WithWordWrap(width))
	if err != nil {
		return md
	}
	out, err := r.Render(md)
	if err != nil {
		return md
	}
	out = strings.Trim(out, "\n")
	if len(mdCache) > 400 {
		mdCache = map[string]string{}
	}
	mdCache[key] = out
	return out
}

func truncate(s string, w int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if lipgloss.Width(s) <= w {
		return s
	}
	if w <= 1 {
		return ""
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > w-1 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// truncLeft keeps the end of s (file paths): …/kitty/kitty.conf.
func truncLeft(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	if w <= 1 {
		return ""
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > w-1 {
		r = r[1:]
	}
	return "…" + string(r)
}

func pad(s string, w int) string { return s + strings.Repeat(" ", max(w-lipgloss.Width(s), 0)) }

func stripANSI(s string) string {
	var b strings.Builder
	in := false
	for _, c := range s {
		switch {
		case c == '\x1b':
			in = true
		case in && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'):
			in = false
		case !in:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// placeOver centers box on top of the base view.
func placeOver(base, box string, w, h int) string {
	baseLines := strings.Split(base, "\n")
	for len(baseLines) < h {
		baseLines = append(baseLines, "")
	}
	boxLines := strings.Split(box, "\n")
	bw := lipgloss.Width(box)
	top := max((h-len(boxLines))/2, 0)
	left := max((w-bw)/2, 0)
	for i, bl := range boxLines {
		y := top + i
		if y >= len(baseLines) {
			break
		}
		baseLines[y] = strings.Repeat(" ", left) + bl
	}
	return strings.Join(baseLines[:h], "\n")
}

func firstLine(s string) string { return strings.SplitN(strings.TrimSpace(s), "\n", 2)[0] }

func ago(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return t.Format("2006-01-02")
}

func editorCmd(opt core.Options) []string {
	ed := cli.Editor(opt)
	if len(ed) == 0 {
		return []string{"nano"}
	}
	return ed
}

var _ = os.Getenv
