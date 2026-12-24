package cli

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/desk"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

func init() {
	register(
		&Command{Name: "theme", Args: "[action]", Short: "Color themes for every component at once", Group: "Desktop", Run: cmdTheme,
			Long: "One palette of semantic roles (bg, fg, accent, danger …) rendered into\n" +
				"waybar/colors.css, rofi/colors.rasi, a dunstrc.d drop-in, wlogout/colors.css,\n" +
				"fuzzel_theme.ini, hyprlock/colors.conf and the Hyprland border colors.\n" +
				"Built-in themes live in assets/themes; your own in ~/.config/hyperspace/themes\n" +
				"(same name = yours wins). 'theme set' edits the active theme (a built-in is\n" +
				"copied to your themes first).",
			Subs: []Sub{
				{"show", "[name]", "Roles and colors of the active (or named) theme (--json)", "themes"},
				{"list", "", "Themes with a color preview (--json)", ""},
				{"use", "<name>", "Switch theme and apply it everywhere", "themes"},
				{"apply", "", "Re-render the active theme and reload", ""},
				{"set", "<role> <#color>", "Change one role of the active theme", "roles"},
				{"new", "<name> [base]", "Create a user theme from the active (or base) theme", "themes"},
				{"edit", "[name]", "Open a theme in $EDITOR (copies a built-in first), then apply", "themes"},
				{"from-image", "<image> [name]", "Generate a theme from an image with matugen", "files"},
				{"rm", "<name>", "Delete a user theme", "themes"},
				{"roles", "", "Every role, its fallback and what uses it", ""},
			}},
		&Command{Name: "wall", Args: "[action]", Short: "Wallpapers per monitor: images, slideshows, videos, gifs", Group: "Desktop", Run: cmdWall,
			Long: "Images and folders (slideshows) go to hyprpaper, videos and gifs to mpvpaper\n" +
				"(one player per monitor, only players Hyperspace started are stopped).\n" +
				"--monitor NAME targets one output (default: all; 'all' = the fallback).\n" +
				"--fit cover|contain|tile|fill for images. URLs are downloaded into the\n" +
				"wallpaper folders first: links to images/videos/gifs over HTTP, pages\n" +
				"(YouTube, gif hosts, …) with yt-dlp. Folder options and mpv options:\n" +
				"'hyperspace desk set wall.DP-1.timeout 300', 'desk set wall.mpv \"no-audio loop\"'.",
			Subs: []Sub{
				{"show", "", "Monitors and what they show (--json)", ""},
				{"set", "<file|folder|url>", "Assign (--monitor, --fit) and show it; URLs are downloaded first", "files"},
				{"add", "<file|url>...", "Copy files / download URLs into the wallpaper folders (--set: show the last)", "files"},
				{"pick", "", "Pick with rofi (thumbnails; --monitor or asks)", ""},
				{"random", "[image|video]", "Random file from the wallpaper folders", "kinds"},
				{"clear", "", "Remove the assignment of --monitor (or the fallback)", ""},
				{"list", "[image|video]", "Files in the wallpaper folders (--json)", "kinds"},
				{"restore", "", "Start hyprpaper/mpvpaper from the state (autostart)", ""},
				{"stop", "", "Stop video wallpapers", ""},
			}},
		&Command{Name: "notify", Args: "[action]", Short: "Notifications: do not disturb, history, dunst settings", Group: "Desktop", Run: cmdNotify,
			Long: "Controls the running dunst through dunstctl and keeps dunst settings in the\n" +
				"desktop state (dunst.<section>.<key>), rendered into dunstrc.d/20-hyperspace.conf\n" +
				"so they override dunstrc and survive reinstalls. Sections: global,\n" +
				"urgency_low|normal|critical or a rule name (e.g. dunst.spotify.appname Spotify).",
			Subs: []Sub{
				{"status", "", "Paused, waiting, history counts (--json)", ""},
				{"pause", "", "Do not disturb on", ""},
				{"resume", "", "Do not disturb off (waiting notifications appear)", ""},
				{"toggle", "", "Toggle do not disturb", ""},
				{"history", "", "Notification history (--json)", ""},
				{"pick", "", "Browse history in rofi; the choice is shown again", ""},
				{"pop", "", "Show the last notification again", ""},
				{"close", "[all]", "Close the newest (or all) open notifications", ""},
				{"clear", "", "Delete the history", ""},
				{"test", "[low|normal|critical|all]", "Send sample notifications", "urgencies"},
				{"set", "<section.key> <value>", "Set a dunst setting and reload", ""},
				{"get", "[section.key]", "Show dunst settings from the state", ""},
				{"unset", "<section.key>", "Remove a dunst setting", ""},
				{"rules", "", "dunst rules and whether they are on (--json)", ""},
				{"rule", "<name> on|off|toggle", "Switch a rule at runtime", ""},
				{"waybar", "", "JSON for waybar's custom/notifications module", ""},
			}},
		&Command{Name: "bar", Args: "[action]", Short: "Waybar layouts", Group: "Desktop", Run: cmdBar,
			Long: "Waybar's config includes layout.jsonc (the active layout, rendered from\n" +
				"layouts/<name>.jsonc) and modules.jsonc (every module's settings). Add your\n" +
				"own layout as ~/.config/waybar/layouts/<name>.jsonc.",
			Subs: []Sub{
				{"show", "", "Active layout and the available ones", ""},
				{"use", "<layout>", "Switch layout and reload waybar", "bars"},
				{"edit", "[layout]", "Open a layout in $EDITOR, then re-render", "bars"},
				{"reload", "", "Re-render and reload waybar", ""},
			}},
		&Command{Name: "fav", Args: "[action]", Short: "Favorites for the rofi panel", Group: "Desktop", Run: cmdFav,
			Long: "Commands pinned to 'hyperspace menu'. -d sets the label, --icon an icon name\n" +
				"or path. Example: hyperspace fav add btop kitty -e btop -d 'System monitor'",
			Subs: []Sub{
				{"list", "", "Favorites (--json)", ""},
				{"add", "<id> <command…>", "Add or replace (-d label, --icon name)", "none"},
				{"rm", "<id>", "Remove", "favs"},
				{"run", "<id>", "Start it", "favs"},
			}, FreeArgs: true},
		&Command{Name: "preset", Args: "[action]", Short: "Saved looks: theme + bar + wallpapers + notification settings", Group: "Desktop", Run: cmdPreset,
			Long: "A preset is a named slice of the desktop state. 'save' takes the categories\n" +
				"given (theme bar wall dunst; default all), 'apply' replaces just those.\n" +
				"Lighter than profiles, which copy every config file.",
			Subs: []Sub{
				{"list", "", "Presets (--json)", ""},
				{"show", "<name>", "Keys of a preset", "presets"},
				{"apply", "<name>", "Apply a preset", "presets"},
				{"save", "<name> [categories]", "Save the current state (-m description, -y overwrite)", "categories"},
				{"rm", "<name>", "Delete a user preset", "presets"},
			}},
		&Command{Name: "menu", Args: "[name]", Short: "Rofi control panel (favorites, presets, themes, wallpapers …)", Group: "Desktop", Run: cmdMenu, Comp: "menus",
			Long: "hub (default), fav, preset, theme, wall, bar, notify, power.\n" +
				"Bound to SUPER+H and the bar's hyperspace button."},
		&Command{Name: "desk", Args: "[action]", Short: "Desktop state file (all theme/wall/bar/notify/fav keys)", Group: "Desktop", Run: cmdDesk,
			Subs: []Sub{
				{"show", "", "Every key with defaults filled in (--json)", ""},
				{"get", "<key>", "One value", ""},
				{"set", "<key> <value>", "Set a key and apply what it affects", ""},
				{"unset", "<key>", "Back to the default", ""},
				{"apply", "[theme|wall|bar|dunst]", "Render include files and reload (no args: all)", "parts"},
				{"path", "", "Where the state file is", ""},
				{"edit", "", "Open the state in $EDITOR, then apply", ""},
			},
			Long: "~/.config/hyperspace/desktop.conf holds theme, bar, wall.*, dunst.* and fav.*\n" +
				"keys. 'install' re-renders the include files from it."},
	)
}

func (c *Ctx) desk() (*desk.Desk, error) { return desk.Open(c.Env) }

// applyParts saves the state, renders the parts and reloads.
func (c *Ctx) applyParts(d *desk.Desk, parts ...string) error {
	if err := d.Save(); err != nil {
		return err
	}
	walls := false
	for _, p := range parts {
		walls = walls || p == desk.PartWall
	}
	rep, err := ApplyDesk(c.Env, d, DeskApply{Parts: parts, Reload: true, Walls: walls || len(parts) == 0})
	c.reportDesk(rep)
	return err
}

func (c *Ctx) reportDesk(rep DeskReport) {
	if c.Opt.JSON {
		printJSON(rep)
		return
	}
	for _, w := range rep.Written {
		ui.Info("  %s %s", ui.Dim("wrote "), w)
	}
	for _, h := range rep.Hypr {
		ui.Info("  %s %s", ui.Dim("hypr  "), h)
	}
	for _, r := range rep.Reloaded {
		ui.Info("  %s %s", ui.Dim("reload"), r)
	}
	for _, w := range rep.Walls {
		ui.Info("  %s %s", ui.Dim("wall  "), w)
	}
	if len(rep.Written)+len(rep.Hypr)+len(rep.Walls) == 0 && !c.Opt.DryRun {
		ui.Info("%s nothing changed", ui.BadgeOK("ok"))
	}
}

func colorOn() bool { return ui.Color }

// ── theme ─────────────────────────────────────────────────────────────────

func cmdTheme(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"show"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	arg := func(i int) string {
		if len(args) > i {
			return args[i]
		}
		return ""
	}
	switch args[0] {
	case "show":
		name := arg(1)
		if name == "" {
			name = d.Get("theme")
		}
		t, err := desk.LoadTheme(c.Env, name)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			full := map[string]string{}
			for _, r := range desk.Roles {
				if v := t.Get(r.Name); v != "" {
					full[r.Name] = v
				}
			}
			return printJSON(map[string]any{"name": t.Name, "origin": t.Origin, "path": t.Path, "desc": t.Desc,
				"active": t.Name == d.Get("theme"), "rendered": d.RenderedTheme(), "colors": full})
		}
		ui.Info("%s %s %s", ui.Badge("theme"), ui.Acc(t.Name), ui.Dim("("+t.Origin+") "+t.Desc))
		if r := d.RenderedTheme(); arg(1) == "" && r != "" && r != t.Name {
			ui.Warn("live files were rendered from '%s' — run 'hyperspace theme apply'", r)
		}
		rows := [][]string{{"ROLE", "", "VALUE", "FROM"}}
		for _, r := range desk.Roles {
			v := t.Get(r.Name)
			from := "theme"
			if t.Raw[r.Name] == "" {
				from = ui.Dim("→ " + r.Fallback)
				if v == "" {
					from = ui.Dim("unset")
				}
			}
			rows = append(rows, []string{r.Name, desk.Swatch(v, colorOn()), v, from})
		}
		ui.Table(rows)
		return nil
	case "list", "ls":
		ts := desk.Themes(c.Env)
		if c.Opt.JSON {
			return printJSON(ts)
		}
		rows := [][]string{{"", "THEME", "PREVIEW", "ORIGIN", "DESCRIPTION"}}
		for _, t := range ts {
			mark := " "
			if t.Name == d.Get("theme") {
				mark = ui.Acc("●")
			}
			sw := ""
			for _, r := range []string{"bg", "surface", "fg", "accent", "accent_text", "highlight", "danger"} {
				sw += swatchSmall(t.Get(r))
			}
			rows = append(rows, []string{mark, t.Name, sw, t.Origin, t.Desc})
		}
		ui.Table(rows)
		return nil
	case "use":
		if err := needArgs(args, 2, "theme use <name>"); err != nil {
			return err
		}
		if _, err := desk.LoadTheme(c.Env, args[1]); err != nil {
			return err
		}
		d.Set("theme", args[1])
		ui.Info("%s %s", ui.Acc("theme"), args[1])
		return c.applyParts(d, desk.PartTheme)
	case "apply":
		return c.applyParts(d, desk.PartTheme)
	case "roles":
		if c.Opt.JSON {
			return printJSON(desk.Roles)
		}
		rows := [][]string{{"ROLE", "FALLBACK", "USED FOR"}}
		for _, r := range desk.Roles {
			rows = append(rows, []string{r.Name, r.Fallback, r.Desc})
		}
		ui.Table(rows)
		return nil
	case "set":
		if err := needArgs(args, 3, "theme set <role> <#color>"); err != nil {
			return err
		}
		t, err := d.Theme()
		if err != nil {
			return err
		}
		path, err := c.forkTheme(t, t.Name)
		if err != nil {
			return err
		}
		kv, err := desk.ReadKV(path)
		if err != nil {
			return err
		}
		kv.Set(args[1], strings.ToLower(args[2]))
		check := desk.ParseKV(path, kv.String())
		tmp := &desk.Theme{Name: t.Name, Raw: map[string]string{}}
		for _, k := range check.Keys() {
			if k != "name" && k != "desc" {
				tmp.Raw[k], _ = check.Get(k)
			}
		}
		if err := tmp.Validate(); err != nil {
			return err
		}
		if c.Opt.DryRun {
			core.Would("set %s = %s in %s", args[1], args[2], c.Env.Tilde(path))
			return nil
		}
		if err := kv.Save(); err != nil {
			return err
		}
		ui.Info("%s %s.%s = %s", ui.Acc("theme"), t.Name, args[1], args[2])
		return c.applyParts(d, desk.PartTheme)
	case "new":
		if err := needArgs(args, 2, "theme new <name> [base]"); err != nil {
			return err
		}
		if err := desk.ValidName(args[1]); err != nil {
			return err
		}
		base, err := d.Theme()
		if arg(2) != "" {
			base, err = desk.LoadTheme(c.Env, arg(2))
		}
		if err != nil {
			return err
		}
		path, err := c.forkTheme(base, args[1])
		if err != nil {
			return err
		}
		ui.Info("%s %s — edit it, then 'hyperspace theme use %s'", ui.BadgeOK("created"), c.Env.Tilde(path), args[1])
		return nil
	case "edit":
		name := arg(1)
		if name == "" {
			name = d.Get("theme")
		}
		t, err := desk.LoadTheme(c.Env, name)
		if err != nil {
			return err
		}
		path, err := c.forkTheme(t, t.Name)
		if err != nil {
			return err
		}
		if err := c.runEditor(path); err != nil {
			return err
		}
		if _, err := desk.ParseTheme(path, "user"); err != nil {
			return err
		}
		if name == d.Get("theme") {
			return c.applyParts(d, desk.PartTheme)
		}
		return nil
	case "rm":
		if err := needArgs(args, 2, "theme rm <name>"); err != nil {
			return err
		}
		t, err := desk.LoadTheme(c.Env, args[1])
		if err != nil {
			return err
		}
		if t.Origin != "user" {
			return fmt.Errorf("'%s' is a built-in theme", t.Name)
		}
		if err := c.confirm("Delete theme " + t.Name + "?"); err != nil {
			return err
		}
		if c.Opt.DryRun {
			core.Would("rm %s", c.Env.Tilde(t.Path))
			return nil
		}
		return os.Remove(t.Path)
	case "from-image":
		if err := needArgs(args, 2, "theme from-image <image> [name]"); err != nil {
			return err
		}
		name := arg(2)
		if name == "" {
			name = "wallpaper"
		}
		if err := desk.ValidName(name); err != nil {
			return err
		}
		t, err := desk.FromImage(c.Env.Expand(args[1]), name)
		if err != nil {
			return err
		}
		path := filepath.Join(desk.UserThemeDir(c.Env), name+".conf")
		if c.Opt.DryRun {
			core.Would("write %s", c.Env.Tilde(path))
			return nil
		}
		if err := desk.WriteFile(path, desk.FormatTheme(t, name, "Generated from "+c.Env.Tilde(c.Env.Expand(args[1])))); err != nil {
			return err
		}
		ui.Info("%s %s", ui.BadgeOK("created"), c.Env.Tilde(path))
		d.Set("theme", name)
		return c.applyParts(d, desk.PartTheme)
	}
	return fmt.Errorf("unknown theme action '%s' (see 'hyperspace help theme')", args[0])
}

func swatchSmall(col string) string {
	if !colorOn() || !desk.ValidColor(col) {
		return ""
	}
	r, g, b, _ := desk.RGBA(col)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm  \x1b[0m", r, g, b)
}

// forkTheme returns a user theme file for name, copying t there if needed.
func (c *Ctx) forkTheme(t *desk.Theme, name string) (string, error) {
	path := filepath.Join(desk.UserThemeDir(c.Env), name+".conf")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if c.Opt.DryRun {
		core.Would("write %s", c.Env.Tilde(path))
		return path, nil
	}
	desc := t.Desc
	if name != t.Name {
		desc = "Based on " + t.Name
	}
	return path, desk.WriteFile(path, desk.FormatTheme(t, name, desc))
}

func (c *Ctx) runEditor(path string) error {
	ed := c.Opt.Editor
	if ed == "" {
		ed = os.Getenv("EDITOR")
	}
	if ed == "" {
		ed = "nano"
	}
	cmd := exec.Command("sh", "-c", ed+` "$1"`, "sh", path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// ── wall ──────────────────────────────────────────────────────────────────

func cmdWall(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"show"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	mon := c.Get("monitor")
	switch args[0] {
	case "show":
		mons := desk.Monitors(c.Env)
		players := d.Players()
		type row struct {
			Monitor string `json:"monitor"`
			desk.Wall
			Player int `json:"player_pid,omitempty"`
		}
		var rows []row
		for _, m := range mons {
			w, _ := d.WallFor(m.Name)
			rows = append(rows, row{m.Name, w, players[m.Name]})
		}
		if c.Opt.JSON {
			return printJSON(map[string]any{"monitors": rows, "assignments": d.Walls()})
		}
		t := [][]string{{"MONITOR", "KIND", "WALLPAPER", "FIT", "FROM"}}
		for _, r := range rows {
			from := r.Wall.Monitor
			if from == "*" {
				from = ui.Dim("fallback")
			}
			if r.Player > 0 {
				from += ui.Dim(fmt.Sprintf(" mpvpaper %d", r.Player))
			}
			t = append(t, []string{r.Monitor, r.Kind, r.Path, r.Fit, from})
		}
		if len(mons) == 0 {
			t = [][]string{{"ASSIGNED", "KIND", "WALLPAPER", "FIT"}}
			for _, w := range d.Walls() {
				t = append(t, []string{w.Monitor, w.Kind, w.Path, w.Fit})
			}
		}
		ui.Table(t)
		return nil
	case "set":
		if err := needArgs(args, 2, "wall set <file|folder|url> [--monitor NAME] [--fit MODE]"); err != nil {
			return err
		}
		src := strings.Join(args[1:], " ")
		if desk.IsURL(src) {
			got, err := c.importWalls(d, []string{src}, false)
			if err != nil || len(got) == 0 { // len 0: --dry-run
				return err
			}
			src = got[0]
		}
		if err := d.SetWall(mon, src); err != nil {
			return err
		}
		if err := c.setFit(d, mon); err != nil {
			return err
		}
		return c.applyParts(d, desk.PartWall)
	case "add":
		if err := needArgs(args, 2, "wall add <file|url>... [--set] [--monitor NAME]"); err != nil {
			return err
		}
		got, err := c.importWalls(d, args[1:], false)
		if len(got) == 0 || !c.Has("set") {
			return err
		}
		if serr := d.SetWall(mon, got[len(got)-1]); serr != nil {
			return serr
		}
		if aerr := c.applyParts(d, desk.PartWall); aerr != nil {
			return aerr
		}
		return err
	case "clear":
		if !d.ClearWall(mon) {
			return fmt.Errorf("no wallpaper assigned to %s", orAll(mon))
		}
		return c.applyParts(d, desk.PartWall)
	case "random":
		kind := ""
		if len(args) > 1 {
			kind = args[1]
		}
		lib := d.Library(kind)
		if len(lib) == 0 {
			return fmt.Errorf("no wallpapers in %s", strings.Join(d.Dirs(), ", "))
		}
		cur, _ := d.WallFor(orStar(mon))
		pick := lib[rand.Intn(len(lib))]
		for i := 0; i < 3 && len(lib) > 1 && c.Env.Expand(cur.Path) == pick; i++ {
			pick = lib[rand.Intn(len(lib))]
		}
		if err := d.SetWall(mon, pick); err != nil {
			return err
		}
		return c.applyParts(d, desk.PartWall)
	case "list", "ls":
		kind := ""
		if len(args) > 1 {
			kind = args[1]
		}
		lib := d.Library(kind)
		if c.Opt.JSON {
			type f struct {
				Path string `json:"path"`
				Kind string `json:"kind"`
			}
			out := []f{}
			for _, p := range lib {
				out = append(out, f{p, desk.MediaKind(p)})
			}
			return printJSON(out)
		}
		for _, p := range lib {
			fmt.Printf("%-6s %s\n", desk.MediaKind(p), c.Env.Tilde(p))
		}
		return nil
	case "pick":
		return menuWall(c, d, mon)
	case "restore":
		if _, err := ApplyDesk(c.Env, d, DeskApply{Parts: []string{desk.PartWall}, Walls: true}); err != nil {
			return err
		}
		if !c.Opt.Quiet {
			ui.Info("%s wallpapers restored", ui.BadgeOK("ok"))
		}
		return nil
	case "stop":
		for _, m := range d.StopPlayers() {
			ui.Info("  %s %s", ui.Dim("stopped"), m)
		}
		return nil
	}
	return fmt.Errorf("unknown wall action '%s' (see 'hyperspace help wall')", args[0])
}

// importWalls adds files and URLs to the library, reporting each one on the
// terminal or, from a menu, as notifications. It returns the paths it added
// and the first error (it goes on after a failure).
func (c *Ctx) importWalls(d *desk.Desk, srcs []string, fromMenu bool) ([]string, error) {
	var out []string
	var first error
	for _, src := range srcs {
		if desk.IsURL(src) {
			if fromMenu {
				notifyWall("Downloading wallpaper…", src)
			} else if !c.Opt.Quiet {
				ui.Info("%s %s", ui.Dim("download"), src)
			}
		}
		if c.Opt.DryRun {
			core.Would("add %s to the wallpaper folders", src)
			continue
		}
		p, err := d.Import(src)
		if err != nil {
			if first == nil {
				first = err
			}
			if !fromMenu {
				ui.Info("  %s %v", ui.BadgeBad("fail"), err)
			}
			continue
		}
		out = append(out, p)
		if fromMenu && desk.IsURL(src) {
			notifyWall("Wallpaper added", c.Env.Tilde(p))
		} else if !fromMenu && !c.Opt.Quiet {
			ui.Info("  %s %s", ui.BadgeOK("added"), c.Env.Tilde(p))
		}
	}
	return out, first
}

func notifyWall(title, body string) {
	exec.Command("notify-send", "-a", "hyperspace", "-i", "preferences-desktop-wallpaper", title, body).Run()
}

func (c *Ctx) setFit(d *desk.Desk, mon string) error {
	fit := c.Get("fit")
	if fit == "" {
		return nil
	}
	ok := false
	for _, f := range desk.Fits {
		ok = ok || f == fit
	}
	if !ok {
		return fmt.Errorf("invalid --fit '%s' (%s)", fit, strings.Join(desk.Fits, ", "))
	}
	d.Set("wall."+orStar(mon)+".fit", fit)
	return nil
}

func orStar(mon string) string {
	if mon == "" || mon == "all" {
		return "*"
	}
	return mon
}

func orAll(mon string) string {
	if mon == "" || mon == "*" {
		return "all monitors (fallback)"
	}
	return mon
}

// ── notify ────────────────────────────────────────────────────────────────

func cmdNotify(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"status"}
	}
	e := c.Env
	switch args[0] {
	case "status":
		st := desk.Status(e)
		if c.Opt.JSON {
			return printJSON(st)
		}
		if !st.Running {
			ui.Info("%s dunst is not running", ui.BadgeBad("off"))
			return nil
		}
		state := ui.BadgeOK("on")
		if st.Paused {
			state = ui.Badge("do not disturb")
		}
		ui.Info("%s  displayed %d · waiting %d · history %d", state, st.Displayed, st.Waiting, st.History)
		return nil
	case "pause", "dnd":
		_, err := desk.Ctl(e, "set-paused", "true")
		return err
	case "resume":
		_, err := desk.Ctl(e, "set-paused", "false")
		return err
	case "toggle":
		_, err := desk.Ctl(e, "set-paused", "toggle")
		if err == nil && !c.Opt.Quiet && !c.Opt.DryRun {
			if desk.Status(e).Paused {
				ui.Info("%s", ui.Badge("do not disturb"))
			} else {
				ui.Info("%s", ui.BadgeOK("notifications on"))
			}
		}
		return err
	case "history":
		h, err := desk.History(e)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			if h == nil {
				h = []desk.Notification{}
			}
			return printJSON(h)
		}
		rows := [][]string{{"ID", "WHEN", "APP", "SUMMARY"}}
		for _, n := range h {
			rows = append(rows, []string{strconv.Itoa(n.ID), agoTime(n.When), n.App, oneLine(n.Summary, 60)})
		}
		ui.Table(rows)
		return nil
	case "pick":
		return menuNotifyHistory(c)
	case "pop":
		_, err := desk.Ctl(e, "history-pop")
		return err
	case "close":
		if len(args) > 1 && args[1] == "all" {
			_, err := desk.Ctl(e, "close-all")
			return err
		}
		_, err := desk.Ctl(e, "close")
		return err
	case "clear":
		_, err := desk.Ctl(e, "history-clear")
		return err
	case "test":
		us := []string{"low", "normal", "critical"}
		if len(args) > 1 && args[1] != "all" {
			us = args[1:]
		}
		return desk.Test(e, us)
	case "set":
		if err := needArgs(args, 3, "notify set <section.key> <value>"); err != nil {
			return err
		}
		key := "dunst." + strings.TrimPrefix(args[1], "dunst.")
		if strings.Count(key, ".") != 2 {
			return fmt.Errorf("want <section>.<key>, e.g. global.timeout or urgency_low.timeout")
		}
		d, err := c.desk()
		if err != nil {
			return err
		}
		d.Set(key, strings.Join(args[2:], " "))
		return c.applyParts(d, desk.PartDunst)
	case "unset":
		if err := needArgs(args, 2, "notify unset <section.key>"); err != nil {
			return err
		}
		d, err := c.desk()
		if err != nil {
			return err
		}
		if !d.Unset("dunst." + strings.TrimPrefix(args[1], "dunst.")) {
			return fmt.Errorf("%s is not set", args[1])
		}
		return c.applyParts(d, desk.PartDunst)
	case "get":
		d, err := c.desk()
		if err != nil {
			return err
		}
		secs, vals := d.DunstSettings()
		if len(args) > 1 {
			v, ok := d.KV.Get("dunst." + strings.TrimPrefix(args[1], "dunst."))
			if !ok {
				return fmt.Errorf("%s is not set (dunstrc applies)", args[1])
			}
			fmt.Println(v)
			return nil
		}
		if c.Opt.JSON {
			out := map[string]map[string]string{}
			for _, s := range secs {
				out[s] = map[string]string{}
				for _, kv := range vals[s] {
					out[s][kv[0]] = kv[1]
				}
			}
			return printJSON(out)
		}
		if len(secs) == 0 {
			ui.Info("no dunst settings in the state — dunstrc applies ('hyperspace notify set global.timeout 5')")
			return nil
		}
		rows := [][]string{{"SECTION", "KEY", "VALUE"}}
		for _, s := range secs {
			for _, kv := range vals[s] {
				rows = append(rows, []string{s, kv[0], kv[1]})
			}
		}
		ui.Table(rows)
		return nil
	case "rules":
		rs, err := desk.Rules(e)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			return printJSON(rs)
		}
		rows := [][]string{{"RULE", "STATE"}}
		for _, r := range rs {
			st := ui.Dim("off")
			if r.Enabled {
				st = ui.AccPlain("on")
			}
			rows = append(rows, []string{r.Name, st})
		}
		ui.Table(rows)
		return nil
	case "rule":
		if err := needArgs(args, 3, "notify rule <name> on|off|toggle"); err != nil {
			return err
		}
		act := map[string]string{"on": "enable", "off": "disable", "enable": "enable", "disable": "disable", "toggle": "toggle"}[args[2]]
		if act == "" {
			return fmt.Errorf("want on, off or toggle")
		}
		_, err := desk.Ctl(e, "rule", args[1], act)
		return err
	case "waybar":
		fmt.Println(desk.WaybarJSON(e))
		return nil
	}
	return fmt.Errorf("unknown notify action '%s' (see 'hyperspace help notify')", args[0])
}

func agoTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return "?"
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return t.Format("Jan 2")
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ── bar ───────────────────────────────────────────────────────────────────

func cmdBar(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"show"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	switch args[0] {
	case "show", "list", "ls":
		cur := d.Get("bar")
		if c.Opt.JSON {
			return printJSON(map[string]any{"active": cur, "layouts": d.Layouts()})
		}
		for _, l := range d.Layouts() {
			mark := "  "
			if l == cur {
				mark = ui.Acc("● ")
			}
			fmt.Println(mark + l)
		}
		return nil
	case "use":
		if err := needArgs(args, 2, "bar use <layout>"); err != nil {
			return err
		}
		old := d.Get("bar")
		d.Set("bar", args[1])
		if _, err := d.RenderLayout(); err != nil {
			d.Set("bar", old)
			return err
		}
		return c.applyParts(d, desk.PartBar)
	case "reload":
		return c.applyParts(d, desk.PartBar, desk.PartTheme)
	case "edit":
		name := d.Get("bar")
		if len(args) > 1 {
			name = args[1]
		}
		m, _ := core.GetModule("waybar")
		path := filepath.Join(c.Env.Target(m), "layouts", name+".jsonc")
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("%s does not exist (install the waybar module or create it)", c.Env.Tilde(path))
		}
		if err := c.runEditor(path); err != nil {
			return err
		}
		return c.applyParts(d, desk.PartBar)
	}
	return fmt.Errorf("unknown bar action '%s' (see 'hyperspace help bar')", args[0])
}

// ── fav ───────────────────────────────────────────────────────────────────

func cmdFav(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	switch args[0] {
	case "list", "ls":
		fs := d.Favs()
		if c.Opt.JSON {
			return printJSON(fs)
		}
		rows := [][]string{{"ID", "LABEL", "COMMAND", "ICON"}}
		for _, f := range fs {
			rows = append(rows, []string{f.ID, f.Label, f.Cmd, f.Icon})
		}
		ui.Table(rows)
		return nil
	case "add":
		if err := needArgs(args, 3, "fav add <id> <command…> [-d label] [--icon name]"); err != nil {
			return err
		}
		f := desk.Fav{ID: args[1], Cmd: strings.Join(args[2:], " "), Label: c.Get("desc"), Icon: c.Get("icon")}
		if err := d.AddFav(f); err != nil {
			return err
		}
		return d.Save()
	case "rm":
		if err := needArgs(args, 2, "fav rm <id>"); err != nil {
			return err
		}
		if err := d.RemoveFav(args[1]); err != nil {
			return err
		}
		return d.Save()
	case "run":
		if err := needArgs(args, 2, "fav run <id>"); err != nil {
			return err
		}
		for _, f := range d.Favs() {
			if f.ID == args[1] {
				return desk.RunDetached(c.Env, f.Cmd)
			}
		}
		return fmt.Errorf("no favorite '%s'", args[1])
	}
	return fmt.Errorf("unknown fav action '%s' (see 'hyperspace help fav')", args[0])
}

// ── preset ────────────────────────────────────────────────────────────────

func cmdPreset(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	switch args[0] {
	case "list", "ls":
		ps := desk.Presets(c.Env)
		if c.Opt.JSON {
			return printJSON(ps)
		}
		rows := [][]string{{"PRESET", "SETS", "ORIGIN", "DESCRIPTION"}}
		for _, p := range ps {
			rows = append(rows, []string{p.Name, strings.Join(p.Cats(), " "), p.Origin, p.Desc})
		}
		ui.Table(rows)
		return nil
	case "show":
		if err := needArgs(args, 2, "preset show <name>"); err != nil {
			return err
		}
		p, err := desk.GetPreset(c.Env, args[1])
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			return printJSON(p)
		}
		ui.Info("%s %s %s", ui.Badge("preset"), ui.Acc(p.Name), ui.Dim(p.Desc))
		rows := [][]string{{"KEY", "VALUE"}}
		for _, k := range p.Keys {
			rows = append(rows, []string{k, p.Values[k]})
		}
		ui.Table(rows)
		return nil
	case "apply", "use":
		if err := needArgs(args, 2, "preset apply <name>"); err != nil {
			return err
		}
		p, err := desk.GetPreset(c.Env, args[1])
		if err != nil {
			return err
		}
		if t, ok := p.Values["theme"]; ok {
			if _, err := desk.LoadTheme(c.Env, t); err != nil {
				return fmt.Errorf("preset %s: %w", p.Name, err)
			}
		}
		parts := d.ApplyPreset(p)
		ui.Info("%s %s", ui.Acc("preset"), p.Name)
		if len(parts) == 0 {
			ui.Info("%s already applied", ui.BadgeOK("ok"))
			return d.Save()
		}
		return c.applyParts(d, parts...)
	case "save":
		if err := needArgs(args, 2, "preset save <name> [theme bar wall dunst]"); err != nil {
			return err
		}
		path, err := d.SavePreset(args[1], c.Get("note"), args[2:], c.Opt.Yes)
		if err != nil {
			return err
		}
		ui.Info("%s %s", ui.BadgeOK("saved"), c.Env.Tilde(path))
		return nil
	case "rm":
		if err := needArgs(args, 2, "preset rm <name>"); err != nil {
			return err
		}
		return desk.DeletePreset(c.Env, args[1])
	}
	return fmt.Errorf("unknown preset action '%s' (see 'hyperspace help preset')", args[0])
}

// ── desk ──────────────────────────────────────────────────────────────────

func cmdDesk(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"show"}
	}
	d, err := c.desk()
	if err != nil {
		return err
	}
	switch args[0] {
	case "show":
		eff := d.Effective()
		if c.Opt.JSON {
			m := map[string]string{}
			for _, kv := range eff {
				m[kv[0]] = kv[1]
			}
			return printJSON(m)
		}
		rows := [][]string{{"KEY", "VALUE", ""}}
		for _, kv := range eff {
			src := ""
			if _, ok := d.KV.Get(kv[0]); !ok {
				src = ui.Dim("default")
			}
			rows = append(rows, []string{kv[0], kv[1], src})
		}
		ui.Table(rows)
		return nil
	case "get":
		if err := needArgs(args, 2, "desk get <key>"); err != nil {
			return err
		}
		v := d.Get(args[1])
		if v == "" {
			return fmt.Errorf("%s is not set", args[1])
		}
		fmt.Println(v)
		return nil
	case "set":
		if err := needArgs(args, 3, "desk set <key> <value>"); err != nil {
			return err
		}
		if err := desk.ValidKey(args[1]); err != nil {
			return err
		}
		d.Set(args[1], strings.Join(args[2:], " "))
		return c.applyParts(d, partOfKey(args[1])...)
	case "unset":
		if err := needArgs(args, 2, "desk unset <key>"); err != nil {
			return err
		}
		if !d.Unset(args[1]) {
			return fmt.Errorf("%s is not set", args[1])
		}
		return c.applyParts(d, partOfKey(args[1])...)
	case "apply":
		for _, p := range args[1:] {
			if p != desk.PartTheme && p != desk.PartWall && p != desk.PartBar && p != desk.PartDunst {
				return fmt.Errorf("unknown part '%s' (theme, wall, bar, dunst)", p)
			}
		}
		return c.applyParts(d, args[1:]...)
	case "path":
		fmt.Println(desk.StatePath(c.Env))
		return nil
	case "edit":
		if _, err := os.Stat(desk.StatePath(c.Env)); err != nil {
			if err := d.Save(); err != nil {
				return err
			}
		}
		if err := c.runEditor(desk.StatePath(c.Env)); err != nil {
			return err
		}
		d, err = c.desk()
		if err != nil {
			return err
		}
		return c.applyParts(d)
	}
	return fmt.Errorf("unknown desk action '%s' (see 'hyperspace help desk')", args[0])
}

func partOfKey(k string) []string {
	switch {
	case k == "theme":
		return []string{desk.PartTheme}
	case k == "bar":
		return []string{desk.PartBar}
	case strings.HasPrefix(k, "wall."):
		return []string{desk.PartWall}
	case strings.HasPrefix(k, "dunst."):
		return []string{desk.PartDunst}
	}
	return []string{"none"}
}

var errCancel = desk.ErrCancel

func isCancel(err error) bool { return errors.Is(err, errCancel) }
