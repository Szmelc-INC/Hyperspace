package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
	"github.com/Szmelc-INC/Hyperspace/internal/session"
)

const keysHelp = `# Keys

## Everywhere
- ` + "`1`…`9`, `0`" + ` jump to a tab · ` + "`tab`/`shift+tab`, `h`/`l`, `←`/`→`" + ` switch tabs
- ` + "`j`/`k`, `↑`/`↓`, `g`/`G`, `pgup`/`pgdn`" + ` move · mouse wheel and clicks work
- ` + "`enter`" + ` focus the details pane (` + "`esc`" + ` back) · ` + "`ctrl+d`/`ctrl+u`" + ` scroll details
- ` + "`/`" + ` filter the list · ` + "`esc`" + ` clear it
- ` + "`:`" + ` command palette · ` + "`F1`" + ` help for this tab (also inside dialogs) · ` + "`?`" + ` this list
- ` + "`ctrl+r`/`F5`" + ` re-read from disk · ` + "`L`" + ` edit the live config again · ` + "`q`" + ` quit

## Hyprland tabs (Binds, Settings, Displays, Startup, Rules, Look)
- ` + "`a`" + ` add · ` + "`e`" + ` edit · ` + "`c`" + ` duplicate · ` + "`d`" + ` delete · ` + "`space`" + ` on/off
- ` + "`J`/`K`" + ` move down/up (order matters for binds and rules)
- ` + "`x`" + ` run a bind's action now · ` + "`v`" + ` view the data file · ` + "`E`" + ` open it in $EDITOR
- Settings: ` + "`enter`" + ` edit · ` + "`A`" + ` show every option Hyprland knows · ` + "`d`" + ` unset

## Components · Packages
- ` + "`i`" + ` install · ` + "`s`" + ` sync live edits into the repo · ` + "`v`" + ` diff · ` + "`r`" + ` reload · ` + "`e`" + ` edit · ` + "`b`" + ` snapshot
- Packages: ` + "`i`" + ` install (pkexec) · ` + "`X`" + ` uninstall · ` + "`a`" + ` track an extra package · ` + "`d`" + ` forget it

## History (after Sessions: ` + "`tab`" + `, ` + "`:history`" + ` or ` + "`hyperspace tui history`" + `)
- ` + "`enter`" + ` list a file's versions · ` + "`esc`/`backspace`" + ` back to the files
- ` + "`r`" + ` restore the selected version · ` + "`v`" + ` view it · ` + "`enter`" + ` scroll its diff against the live file
- ` + "`s`" + ` snap the tracked files now · ` + "`a`" + ` track a path · ` + "`/`" + ` filter

## Profiles · Sessions
- ` + "`a`" + ` save · ` + "`r`" + ` apply / restore · ` + "`s`" + ` switch · ` + "`u`" + ` update from live · ` + "`e`" + ` edit its Hyprland settings
- ` + "`v`" + ` diff → live · ` + "`c`" + ` copy · ` + "`R`" + ` rename · ` + "`x`" + ` export · ` + "`d`" + ` delete

Every change to the live Hyprland config is checked by ` + "`Hyprland --verify-config`" + ` first,
snapshotted, written, then Hyprland reloads. A rejected change writes nothing.
`

var tabHelps = [tabCount]string{
	`# Components

The parts of the environment and where they live. Each row compares the
repo (the defaults shipped with Hyperspace) with your live configs.

- **i** installs the repo version (replaced files are snapshotted)
- **s** copies your live edits back into the repo (for a git checkout)
- **v** shows the diff, **r** reloads the running component, **e** edits it
- **b** snapshots the module`,
	`# Packages

Programs the configs call, with their install state. **i** installs with
` + "`pkexec pacman`" + ` (graphical password prompt) or paru/yay for AUR
packages; **X** uninstalls. **a** tracks extra packages you want with
this environment (` + "`~/.local/share/hyperspace/packages`" + `).`,
	`# Binds

Key bindings from ` + "`binds.lua`" + `. Keys use variables from the Startup tab:
` + "`$mainMod + SHIFT + Q`" + `. The dispatcher is an ` + "`hl.dsp`" + ` function
(` + "`exec_cmd`, `window.close`, `focus`, `window.move`" + ` …) and the argument is
text, a number or a Lua table like ` + "`{ workspace = 2 }`" + `.

Options: ` + "`locked`" + ` (works on the lock screen), ` + "`repeating`" + ` (repeats when
held), ` + "`release`, `mouse`, `long_press`" + ` … **!** marks keys bound twice.
**x** runs the action now. **J/K** reorder.`,
	`# Settings

Options passed to ` + "`hl.config()`" + `, from ` + "`settings.lua`" + `. **enter** edits a
value, **a** sets a new option (ctrl+t suggests names), **d** unsets one
(Hyprland's default applies). **A** lists every option the installed
Hyprland knows, with its type.

Values: numbers, ` + "`true`/`false`" + `, text, or Lua literals such as
` + "`{ colors = { \"rgba(33ccffee)\" }, angle = 45 }`" + ` for gradients.`,
	`# Displays

**monitor** entries (` + "`monitors.lua`" + `): output, mode, position, scale;
other fields (transform, vrr, bitdepth, mirror, disabled …) go in
*Other fields*. **device** entries tune one input device
(` + "`hyprctl devices`" + ` lists names); **gesture** entries map touchpad swipes.`,
	`# Startup

- **var** — ` + "`$name`" + ` variables used in every other data file
- **env** — environment variables for Hyprland and everything it starts
- **exec** — commands run once at login

Changing ` + "`$terminal`" + ` here changes every bind that uses it.`,
	`# Rules

**window** rules match windows (` + "`match = { class = \"^kitty$\" }`" + `) and apply
effects in *Other fields*: ` + "`float = true`, `opacity = 0.9`, `workspace = \"3 silent\"`" + `,
` + "`size = \"800 600\"`" + ` … **wspace** rules configure workspaces (gaps, layout,
monitor, persistent); **layer** rules target layer surfaces like waybar.`,
	`# Look

**curve** entries define bezier curves by two points; **anim** entries
set speed, curve and style per animation leaf (` + "`global`, `windows`, " +
		"`windowsIn`, `fade`, `workspaces`, `layers`, `border`" + ` …). Turn
animations off entirely in Settings: ` + "`animations.enabled`" + `.`,
	`# Profiles & snapshots

A **profile** is a complete copy of every module's configs, saved under a
name. **r** applies it, **s** switches (the active profile is updated from
live first, so nothing is lost), **u** updates it from live, **e** edits
its Hyprland settings in place — the desktop is untouched until you apply.

**Snapshots** are automatic backups taken before anything is replaced:
**r** restores one, **v** lists its files, **d** deletes it.`,
	`# Sessions

A session records the open windows: each app's command, working dir,
workspace and floating geometry. **r** launches the apps that are not open,
on their saved workspaces, without stealing focus. Open windows are left
where they are.`,
	`# History

Every tracked config file keeps its versions: module configs, the desk,
` + "`msh`" + ` and ` + "`~/.zshrc`" + ` by default, plus anything added with **a** (track).
Files are listed newest change first; **enter** lists the versions of one
(` + "`#1`" + ` is the newest) and the details pane shows the diff of the selected
version against the live file.

- **r** restores the selected version — the current state is stored first,
  so a restore can be undone; the owning component is reloaded
- **v** shows the version's content, **s** snaps every tracked file now
- **esc** goes back to the file list, **/** filters by path, source or note

The title shows the watcher service. When it is not active, versions are
only stored by **s** and CLI commands: start it with
` + "`hyperspace history service enable`" + `.`,
}

func tabHelp(t int) string { return tabHelps[t] }

func codeLua(s string) string { return "```lua\n" + strings.TrimRight(s, "\n") + "\n```\n" }

func (m *model) detailMD(r *row) string {
	var b strings.Builder
	switch {
	case r.hpath != "":
		return m.historyFileMD(r)
	case r.mod != nil:
		mod := r.mod
		fmt.Fprintf(&b, "# %s\n\n%s\n\n", mod.Name, mod.Desc)
		fmt.Fprintf(&b, "- **live** `%s`\n- **repo** `%s`\n", m.env.Tilde(m.env.Target(*mod)), m.env.Tilde(m.env.RepoSource().Path(*mod)))
		if mod.Reload != "" {
			fmt.Fprintf(&b, "- **reload** %s\n", mod.Reload)
		}
		fmt.Fprintf(&b, "\n## Status\n\n%d in sync · %d modified · %d missing · %d linked\n", r.st.OK, r.st.Modified, r.st.Missing, r.st.Linked)
		if len(r.st.Changes) > 0 {
			b.WriteString("\n")
			for _, c := range r.st.Changes {
				fmt.Fprintf(&b, "- **%s** `%s`\n", c.State, c.File)
			}
		}
		if u := m.env.Untracked(m.env.RepoSource(), *mod); len(u) > 0 {
			fmt.Fprintf(&b, "\n## Only in live (%d)\n\n", len(u))
			for i, f := range u {
				if i == 15 {
					fmt.Fprintf(&b, "- … %d more\n", len(u)-15)
					break
				}
				fmt.Fprintf(&b, "- `%s`\n", f)
			}
		}
		if mod.Name == "hypr" && !hypr.IsModular(m.env.HyprDir()) {
			b.WriteString("\n> The live Hyprland config is not modular yet — **i** installs the Hyperspace layout (your files are snapshotted).\n")
		}
	case r.pkg != nil:
		p := r.pkg
		state := "installed " + p.Version
		if !p.Installed {
			state = "**not installed**"
		}
		fmt.Fprintf(&b, "# %s\n\n%s\n\n- **state** %s\n- **source** %s\n- **used by** %s\n", p.Name, p.Desc, state, p.Repo, p.UsedBy)
		for _, bin := range p.Bins {
			mark := "✔"
			if !core.HasBin(bin) {
				mark = "✘"
			}
			fmt.Fprintf(&b, "- %s `%s`\n", mark, bin)
		}
		if info := m.info[r.key]; info != "" {
			b.WriteString("\n## pacman\n\n" + info + "\n")
		}
	case r.opt != "":
		o, known := hypr.FindOption(r.opt)
		fmt.Fprintf(&b, "# %s\n\n", r.opt)
		if o.Desc != "" {
			b.WriteString(o.Desc + "\n\n")
		}
		if o.Type != "" {
			fmt.Fprintf(&b, "- **type** `%s`\n", o.Type)
		}
		if r.set {
			fmt.Fprintf(&b, "- **value** `%s`\n- set in `settings.lua`\n", r.value)
		} else {
			b.WriteString("- not set — Hyprland's default applies (**enter** sets it)\n")
		}
		if !known && len(hypr.Options()) > 0 {
			b.WriteString("\n> Not in Hyprland's option list — the config check will tell if it is valid.\n")
		}
	case r.col != nil:
		e := m.entry(r)
		if e == nil {
			return "entry not found — ctrl+r reloads"
		}
		fmt.Fprintf(&b, "# %s\n\n", r.name)
		if d := e.Get("desc"); d != nil {
			b.WriteString(d.Text() + "\n\n")
		}
		if !hypr.Active(e) {
			b.WriteString("> **off** — Hyperspace skips this entry (space turns it on)\n\n")
		}
		if r.col.ID == "binds" {
			vars := m.cfg.Vars()
			fmt.Fprintf(&b, "- **keys** `%s`\n", hypr.Expand(e.Get("keys").Text(), vars))
			fmt.Fprintf(&b, "- **runs** `%s`\n", hypr.DispatchExpr(e, vars))
			if o := e.Get("opts"); o != nil {
				fmt.Fprintf(&b, "- **options** `%s`\n", L.Inline(o))
			}
			if r.warn == "conflict" {
				b.WriteString("\n> **Conflict:** these keys are bound more than once — every matching bind fires.\n")
			}
			b.WriteString("\n")
		}
		if r.col.ID == "vars" {
			n := 0
			for _, f := range []string{"binds.lua", "autostart.lua", "env.lua", "settings.lua"} {
				n += strings.Count(m.cfg.Render(f), "$"+e.Get("name").Text())
			}
			fmt.Fprintf(&b, "Used %d time(s) in the other data files.\n\n", n)
		}
		b.WriteString("## Entry\n\n" + codeLua(L.Format("", &L.Value{Kind: L.Table, T: e})[len("return "):]))
		fmt.Fprintf(&b, "\n`%s` · #%d · %s\n", filepath.Join("hyperspace", r.col.File), r.idx+1, m.hc.Label)
		b.WriteString("\n" + r.col.Help + "\n")
	case r.prof != nil:
		p := r.prof
		fmt.Fprintf(&b, "# %s\n\n", p.Name)
		if p.Note != "" {
			b.WriteString(p.Note + "\n\n")
		}
		if p.Active {
			b.WriteString("> **active** — applied last\n\n")
		}
		fmt.Fprintf(&b, "- **updated** %s\n- **created** %s\n- **origin** %s\n- **path** `%s`\n\n## Modules vs live\n\n",
			ago(p.Updated), ago(p.Created), firstNonEmpty(p.Origin, "live"), m.env.Tilde(p.Path))
		src, _ := m.env.ProfileSource(p.Name)
		mods, _ := m.env.ProfileModules(p.Name)
		for _, mod := range mods {
			st := m.env.Status(src, mod)
			state := "same as live"
			if st.Dirty() {
				state = fmt.Sprintf("**%d differ**", st.Modified+st.Missing)
			}
			fmt.Fprintf(&b, "- `%s` %d files — %s\n", mod.Name, st.OK+st.Modified+st.Missing+st.Linked, state)
		}
	case r.snap != nil:
		s := r.snap
		fmt.Fprintf(&b, "# Snapshot %s\n\n- **reason** %s\n", s.ID, firstNonEmpty(s.Reason, "—"))
		if s.Label != "" {
			fmt.Fprintf(&b, "- **label** %s\n", s.Label)
		}
		fmt.Fprintf(&b, "- **files** %d\n- **path** `%s`\n\n", s.Files, m.env.Tilde(s.Path))
		if files, err := m.env.SnapshotFiles(s.ID); err == nil {
			for i, f := range files {
				if i == 20 {
					fmt.Fprintf(&b, "- … %d more (v lists all)\n", len(files)-20)
					break
				}
				fmt.Fprintf(&b, "- `%s`\n", m.env.Tilde(f))
			}
		}
	case r.sess != nil:
		fmt.Fprintf(&b, "# %s\n\n", r.sess.Name)
		if r.sess.Note != "" {
			b.WriteString(r.sess.Note + "\n\n")
		}
		if info := m.info[r.key]; info != "" {
			b.WriteString(info)
		} else {
			b.WriteString("loading…")
		}
	}
	return b.String()
}

// sessionPlanMD lists a session's windows and what restore would do.
func sessionPlanMD(s session.Session) string {
	open, err := hypr.Clients()
	plan := session.Plan(s, open)
	sort.SliceStable(plan, func(i, j int) bool { return plan[i].Window.Workspace < plan[j].Window.Workspace })
	var b strings.Builder
	if err != nil {
		b.WriteString("> Hyprland is not running here — restore needs it.\n\n")
	}
	b.WriteString("| ws | app | restore |\n|---|---|---|\n")
	for _, l := range plan {
		act := "launch"
		if l.Reason != "" {
			act = l.Reason
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", l.Window.Workspace, l.Window.Class, act)
	}
	return b.String()
}
