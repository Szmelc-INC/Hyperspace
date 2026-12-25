package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modal is a dialog drawn over the main view; it owns all keys while open.
type modal interface {
	update(m *model, msg tea.Msg) (modal, tea.Cmd) // nil modal closes it
	view(w, h int) string
	helpText() string
}

// ── form ──────────────────────────────────────────────────────────────────

type field struct {
	label, hint string
	input       textinput.Model
	area        *textarea.Model
	suggest     []string // tab cycles through these when the input is a prefix
}

func (f *field) value() string {
	if f.area != nil {
		return f.area.Value()
	}
	return f.input.Value()
}

type formModal struct {
	title  string
	help   string
	fields []*field
	focus  int
	err    string
	submit func(vals []string) (tea.Cmd, error) // error keeps the form open
}

func newField(label, value, hint string) *field {
	ti := textinput.New()
	ti.SetValue(value)
	ti.Prompt = ""
	ti.CharLimit = 8192
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(cHighlight)
	return &field{label: label, hint: hint, input: ti}
}

func newAreaField(label, value, hint string) *field {
	f := newField(label, "", hint)
	ta := textarea.New()
	ta.SetValue(value)
	ta.ShowLineNumbers = false
	ta.Prompt = "│ "
	ta.CharLimit = 0
	ta.MaxHeight = 0
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle().Background(cSurface2)
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(cAccentText)
	ta.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(cLine)
	f.area = &ta
	return f
}

func newForm(title, help string, fields []*field, submit func([]string) (tea.Cmd, error)) *formModal {
	fm := &formModal{title: title, help: help, fields: fields, submit: submit}
	fm.setFocus(0)
	return fm
}

func (f *formModal) setFocus(i int) {
	f.focus = (i + len(f.fields)) % len(f.fields)
	for j, fl := range f.fields {
		if fl.area != nil {
			if j == f.focus {
				fl.area.Focus()
			} else {
				fl.area.Blur()
			}
			continue
		}
		if j == f.focus {
			fl.input.Focus()
			fl.input.CursorEnd()
		} else {
			fl.input.Blur()
		}
	}
}

func (f *formModal) helpText() string {
	h := "# " + f.title + "\n\n"
	if f.help != "" {
		h += f.help + "\n\n"
	}
	return h + "`tab`/`↓` next field · `shift+tab`/`↑` previous · `enter` next / save on the last field · " +
		"`ctrl+s` save · `ctrl+t` complete from suggestions · `esc` cancel\n\nIn multi-line fields `enter` is a newline; use `tab` to leave."
}

func (f *formModal) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	cur := f.fields[f.focus]
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			return nil, nil
		case "tab", "down":
			if cur.area == nil || k.String() == "tab" {
				f.setFocus(f.focus + 1)
				return f, nil
			}
		case "shift+tab", "up":
			if cur.area == nil || k.String() == "shift+tab" {
				f.setFocus(f.focus - 1)
				return f, nil
			}
		case "ctrl+t":
			if len(cur.suggest) > 0 && cur.area == nil {
				cur.input.SetValue(nextSuggestion(cur.suggest, cur.input.Value()))
				cur.input.CursorEnd()
				return f, nil
			}
		case "ctrl+s":
			return f.save()
		case "enter":
			if cur.area == nil {
				if f.focus == len(f.fields)-1 {
					return f.save()
				}
				f.setFocus(f.focus + 1)
				return f, nil
			}
		}
	}
	var cmd tea.Cmd
	if cur.area != nil {
		var ta textarea.Model
		ta, cmd = cur.area.Update(msg)
		cur.area = &ta
	} else {
		cur.input, cmd = cur.input.Update(msg)
	}
	f.err = ""
	return f, cmd
}

// nextSuggestion returns the next suggestion that starts with the typed
// prefix (cycling when the value already is a suggestion).
func nextSuggestion(list []string, cur string) string {
	start := 0
	for i, s := range list {
		if s == cur {
			start = i + 1
			break
		}
	}
	prefix := cur
	for i := 0; i < len(list); i++ {
		s := list[(start+i)%len(list)]
		if strings.HasPrefix(s, prefix) && s != cur {
			return s
		}
	}
	for i := 0; i < len(list); i++ {
		if s := list[(start+i)%len(list)]; s != cur {
			return s
		}
	}
	return cur
}

func (f *formModal) save() (modal, tea.Cmd) {
	vals := make([]string, len(f.fields))
	for i, fl := range f.fields {
		vals[i] = fl.value()
	}
	cmd, err := f.submit(vals)
	if err != nil {
		f.err = err.Error()
		return f, nil
	}
	return nil, cmd
}

func (f *formModal) view(w, h int) string {
	width := min(max(w-10, 44), 104)
	inner := width - 6
	var b strings.Builder
	b.WriteString(sModalTitle.Render(f.title) + "\n\n")
	areaH := max(min(h-14-3*len(f.fields), 14), 3)
	for i, fl := range f.fields {
		ls := sLabel
		if i == f.focus {
			ls = sLabelFocus
		}
		b.WriteString(ls.Render(fl.label))
		if fl.hint != "" {
			b.WriteString("  " + sHint.Render(truncate(fl.hint, max(inner-lipgloss.Width(fl.label)-2, 8))))
		}
		b.WriteString("\n")
		if fl.area != nil {
			fl.area.SetWidth(inner)
			fl.area.SetHeight(areaH)
			b.WriteString(fl.area.View() + "\n")
			continue
		}
		fl.input.Width = inner - 2
		box := lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, true, false).BorderForeground(cLine)
		if i == f.focus {
			box = box.BorderForeground(cAccentText)
		}
		b.WriteString(box.Width(inner).Render(fl.input.View()) + "\n")
	}
	if f.err != "" {
		b.WriteString("\n" + sErr.Width(inner).Render("✘ "+f.err) + "\n")
	}
	keys := "tab next · ctrl+s save · esc cancel · F1 help"
	for _, fl := range f.fields {
		if len(fl.suggest) > 0 {
			keys = "tab next · ctrl+t suggest · ctrl+s save · esc cancel · F1 help"
		}
	}
	b.WriteString("\n" + sHint.Render(keys))
	return sModal.Width(width).Render(b.String())
}

// ── confirm ───────────────────────────────────────────────────────────────

type confirmModal struct {
	title, body string
	danger      bool
	yes         func() tea.Cmd
}

func (c *confirmModal) helpText() string {
	return "# Confirm\n\n`y` does it, `n`, `esc` or `enter` cancel. Red dialogs replace or delete things; " +
		"live configs are snapshotted first (see the Profiles tab → snapshots)."
}

func (c *confirmModal) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch strings.ToLower(k.String()) {
		case "y":
			return nil, c.yes()
		case "n", "esc", "q", "enter":
			m.setStatus("cancelled", false)
			return nil, nil
		}
	}
	return c, nil
}

func (c *confirmModal) view(w, h int) string {
	width := min(max(w-20, 44), 84)
	st := sModal
	if c.danger {
		st = sModalWarn
	}
	body := sModalTitle.Render(c.title) + "\n\n" + lipgloss.NewStyle().Width(width-6).Foreground(cFg).Render(c.body) +
		"\n\n" + sKey.Render("y") + sHint.Render(" yes   ") + sKey.Render("n") + sHint.Render("/esc no   F1 help")
	return st.Width(width).Render(body)
}

// ── scrollable text (help, diffs, output) ─────────────────────────────────

type textModal struct {
	title string
	md    string
	raw   bool // show as-is (ANSI diff) instead of markdown
	vp    viewport.Model
	ready bool
	w     int
}

func newTextModal(title, md string) *textModal { return &textModal{title: title, md: md} }
func newRawModal(title, s string) *textModal   { return &textModal{title: title, md: s, raw: true} }

func (t *textModal) helpText() string { return keysHelp }

func (t *textModal) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc", "q", "f1", "?", "enter":
			return nil, nil
		case "j", "down":
			t.vp.ScrollDown(1)
		case "k", "up":
			t.vp.ScrollUp(1)
		case "pgdown", " ", "ctrl+d":
			t.vp.HalfPageDown()
		case "pgup", "ctrl+u":
			t.vp.HalfPageUp()
		case "home", "g":
			t.vp.GotoTop()
		case "end", "G":
			t.vp.GotoBottom()
		}
		return t, nil
	}
	if mm, ok := msg.(tea.MouseMsg); ok {
		var cmd tea.Cmd
		t.vp, cmd = t.vp.Update(mm)
		return t, cmd
	}
	return t, nil
}

func (t *textModal) view(w, h int) string {
	width := min(max(w-8, 44), 120)
	height := max(h-6, 8)
	if !t.ready || t.w != width {
		t.vp = viewport.New(width-4, height-4)
		if t.raw {
			t.vp.SetContent(t.md)
		} else {
			t.vp.SetContent(renderMarkdown(t.md, width-6))
		}
		t.ready, t.w = true, width
	}
	pct := ""
	if t.vp.TotalLineCount() > t.vp.Height {
		pct = sHint.Render(" " + strconv.Itoa(int(t.vp.ScrollPercent()*100)) + "%")
	}
	head := sModalTitle.Render(t.title) + pct
	foot := sHint.Render("↑↓ scroll · esc close")
	return sModal.Padding(0, 1).Width(width).Render(head + "\n" + t.vp.View() + "\n" + foot)
}

// ── choose one of a few options ───────────────────────────────────────────

type choice struct{ label, desc string }

type chooseModal struct {
	title string
	opts  []choice
	sel   int
	pick  func(i int) tea.Cmd
}

func (c *chooseModal) helpText() string {
	return "# " + c.title + "\n\n`↑`/`↓` select · `enter` choose · number keys pick directly · `esc` cancel"
}

func (c *chooseModal) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		s := k.String()
		switch s {
		case "esc", "q":
			return nil, nil
		case "up", "k":
			c.sel = max(c.sel-1, 0)
		case "down", "j":
			c.sel = min(c.sel+1, len(c.opts)-1)
		case "enter":
			return nil, c.pick(c.sel)
		default:
			if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(c.opts) {
				return nil, c.pick(n - 1)
			}
		}
	}
	return c, nil
}

func (c *chooseModal) view(w, h int) string {
	width := min(max(w-20, 40), 72)
	var b strings.Builder
	b.WriteString(sModalTitle.Render(c.title) + "\n\n")
	for i, o := range c.opts {
		line := sKey.Render(strconv.Itoa(i+1)) + " " + pad(o.label, 18) + " " + sRowDesc.Render(o.desc)
		if i == c.sel {
			line = sRowSel.Width(width - 6).Render("▌" + strconv.Itoa(i+1) + " " + pad(o.label, 18) + " " + o.desc)
		} else {
			line = " " + line
		}
		b.WriteString(line + "\n")
	}
	b.WriteString(sHint.Render("\nenter choose · esc cancel"))
	return sModal.Width(width).Render(b.String())
}

// ── command palette ───────────────────────────────────────────────────────

type paletteCmd struct{ name, desc string }

var paletteCmds = []paletteCmd{
	{"components", "go to Components"}, {"packages", "go to Packages"}, {"binds", "go to Binds"},
	{"settings", "go to Settings"}, {"displays", "go to Displays (monitors, devices, gestures)"},
	{"startup", "go to Startup (vars, env, autostart)"}, {"rules", "go to Rules"}, {"look", "go to Look (curves, animations)"},
	{"profiles", "go to Profiles & snapshots"}, {"sessions", "go to Sessions"},
	{"history", "go to History (config versions)"},
	{"add", "add a new item here"}, {"edit", "edit the selection"}, {"delete", "delete the selection"},
	{"toggle", "switch the selection on/off"}, {"filter", "filter <text>"}, {"clear", "clear the filter"},
	{"live", "edit the live Hyprland config"}, {"repo", "edit the repo tree's Hyprland config"},
	{"profile", "edit a profile's Hyprland config: profile <name>"},
	{"set", "set a Hyprland option: set general.gaps_in 4"}, {"verify", "Hyprland --verify-config on the current config"},
	{"fmt", "rewrite the data files in canonical form"}, {"reload-hypr", "hyprctl reload"},
	{"save-profile", "save the live configs as a profile: save-profile <name>"},
	{"save-session", "save the open windows: save-session [name]"},
	{"backup", "snapshot every live module: backup [label]"}, {"prune", "keep the newest N snapshots: prune [N]"},
	{"wizard", "check programs, Hyprland and paths"}, {"user", "open user.lua in $EDITOR"},
	{"edit-file", "open a data file in $EDITOR: edit-file binds"},
	{"theme", "color theme for every component: theme <name>"}, {"preset", "apply a desktop preset: preset <name>"},
	{"bar", "waybar layout: bar <full|minimal|classic|…>"}, {"wall", "wallpaper for all monitors: wall <file|folder|random>"},
	{"dnd", "toggle do not disturb (dunst)"}, {"panel", "open the rofi panel: panel [hub|theme|wall|…]"},
	{"all", "Settings: show every Hyprland option"}, {"reload", "re-read everything from disk"},
	{"help", "help for the current tab"}, {"keys", "key bindings"}, {"quit", "leave hyperspace"},
}

type paletteModal struct {
	in  textinput.Model
	sel int
}

func newPalette() *paletteModal {
	ti := textinput.New()
	ti.Prompt = ": "
	ti.PromptStyle = sKey
	ti.Placeholder = "command (tab completes)"
	ti.Focus()
	return &paletteModal{in: ti}
}

func (p *paletteModal) helpText() string {
	var b strings.Builder
	b.WriteString("# Command palette\n\nType a command, `tab` completes, `enter` runs. Arguments follow a space.\n\n")
	for _, c := range paletteCmds {
		b.WriteString("- `" + c.name + "` " + c.desc + "\n")
	}
	return b.String()
}

func (p *paletteModal) matches() []paletteCmd {
	word, _, _ := strings.Cut(strings.TrimSpace(p.in.Value()), " ")
	var out []paletteCmd
	for _, c := range paletteCmds {
		if strings.HasPrefix(c.name, word) {
			out = append(out, c)
		}
	}
	return out
}

func isPaletteCmd(s string) bool {
	for _, c := range paletteCmds {
		if c.name == s {
			return true
		}
	}
	return false
}

func (p *paletteModal) update(m *model, msg tea.Msg) (modal, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		ms := p.matches()
		switch k.String() {
		case "esc":
			return nil, nil
		case "up":
			p.sel = max(p.sel-1, 0)
			return p, nil
		case "down":
			p.sel = min(p.sel+1, max(len(ms)-1, 0))
			return p, nil
		case "tab":
			if len(ms) > 0 {
				p.in.SetValue(ms[min(p.sel, len(ms)-1)].name + " ")
				p.in.CursorEnd()
			}
			return p, nil
		case "enter":
			line := strings.TrimSpace(p.in.Value())
			word, arg, _ := strings.Cut(line, " ")
			if len(ms) > 0 && !isPaletteCmd(word) {
				word = ms[min(p.sel, len(ms)-1)].name
			}
			return nil, m.runPalette(word, strings.TrimSpace(arg))
		}
	}
	var cmd tea.Cmd
	p.in, cmd = p.in.Update(msg)
	p.sel = 0
	return p, cmd
}

func (p *paletteModal) view(w, h int) string {
	width := min(max(w-20, 44), 76)
	var b strings.Builder
	b.WriteString(p.in.View() + "\n\n")
	for i, c := range p.matches() {
		if i >= 12 {
			break
		}
		line := sKey.Render(pad(c.name, 14)) + " " + sRowDesc.Render(c.desc)
		if i == p.sel {
			line = sRowSel.Width(width - 4).Render("▌" + pad(c.name, 14) + " " + c.desc)
		} else {
			line = " " + line
		}
		b.WriteString(line + "\n")
	}
	b.WriteString(sHint.Render("\nenter run · tab complete · esc close · F1 help"))
	return sModal.Padding(0, 1).Width(width).Render(b.String())
}
