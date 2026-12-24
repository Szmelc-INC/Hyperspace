package tui

import (
	"fmt"
	"math/rand"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/desk"
)

// deskCmd runs the desktop palette commands through the same path as the
// CLI (cli.ApplyDesk), so the TUI and `hyperspace theme/wall/…` agree.
func (m *model) deskCmd(cmd, arg string) tea.Cmd {
	d, err := desk.Open(m.env)
	if err != nil {
		return act("", err)
	}
	apply := func(msg string, parts ...string) tea.Cmd {
		if err := d.Save(); err != nil {
			return act("", err)
		}
		walls := false
		for _, p := range parts {
			walls = walls || p == desk.PartWall
		}
		rep, err := cli.ApplyDesk(m.env, d, cli.DeskApply{Parts: parts, Reload: true, Walls: walls})
		m.reload()
		if err == nil && len(rep.Written)+len(rep.Hypr) == 0 && !walls {
			msg += " (nothing changed)"
		}
		return act(msg, err)
	}
	switch cmd {
	case "theme":
		if arg == "" {
			var names []string
			for _, t := range desk.Themes(m.env) {
				names = append(names, t.Name)
			}
			return act(fmt.Sprintf("theme %s — available: %s", d.Get("theme"), strings.Join(names, ", ")), nil)
		}
		if _, err := desk.LoadTheme(m.env, arg); err != nil {
			return act("", err)
		}
		d.Set("theme", arg)
		return apply("theme "+arg, desk.PartTheme)
	case "preset":
		if arg == "" {
			var names []string
			for _, p := range desk.Presets(m.env) {
				names = append(names, p.Name)
			}
			return act("presets: "+strings.Join(names, ", "), nil)
		}
		p, err := desk.GetPreset(m.env, arg)
		if err != nil {
			return act("", err)
		}
		parts := d.ApplyPreset(p)
		if len(parts) == 0 {
			return act("preset "+arg+" already applied", nil)
		}
		return apply("preset "+arg, parts...)
	case "bar":
		if arg == "" {
			return act(fmt.Sprintf("bar %s — layouts: %s", d.Get("bar"), strings.Join(d.Layouts(), ", ")), nil)
		}
		old := d.Get("bar")
		d.Set("bar", arg)
		if _, err := d.RenderLayout(); err != nil {
			d.Set("bar", old)
			return act("", err)
		}
		return apply("bar "+arg, desk.PartBar)
	case "wall":
		if arg == "" || arg == "random" {
			lib := d.Library("")
			if len(lib) == 0 {
				return act("", fmt.Errorf("no wallpapers in %s", strings.Join(d.Dirs(), ", ")))
			}
			arg = lib[rand.Intn(len(lib))]
		}
		if err := d.SetWall("", arg); err != nil {
			return act("", err)
		}
		return apply("wallpaper "+m.env.Tilde(m.env.Expand(arg)), desk.PartWall)
	case "dnd":
		if _, err := desk.Ctl(m.env, "set-paused", "toggle"); err != nil {
			return act("", err)
		}
		if desk.Status(m.env).Paused {
			return act("do not disturb on", nil)
		}
		return act("notifications on", nil)
	case "panel":
		return act("rofi panel opened", desk.RunDetached(m.env, strings.TrimSpace("hyperspace menu "+arg)))
	}
	return act("", fmt.Errorf("unknown command %s", cmd))
}
