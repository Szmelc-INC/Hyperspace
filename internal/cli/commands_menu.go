package cli

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"github.com/Szmelc-INC/Hyperspace/internal/desk"
)

var menuNames = []string{"hub", "fav", "preset", "theme", "wall", "bar", "notify", "power"}

func cmdMenu(c *Ctx, args []string) error {
	name := "hub"
	if len(args) > 0 {
		name = args[0]
	}
	d, err := c.desk()
	if err == nil {
		err = runMenu(c, d, name)
	}
	if err != nil && !isCancel(err) {
		menuError(c, err)
		return err
	}
	return nil
}

// menuError shows errors as a notification when there is no terminal
// (menus are started from binds and the bar).
func menuError(c *Ctx, err error) {
	if term.IsTerminal(int(os.Stderr.Fd())) || c.Env == nil || c.Env.Sandbox {
		return
	}
	exec.Command("notify-send", "-a", "hyperspace", "-u", "critical", "Hyperspace", err.Error()).Run()
}

func runMenu(c *Ctx, d *desk.Desk, name string) error {
	switch name {
	case "hub":
		return menuHub(c, d)
	case "fav":
		return menuFav(c, d)
	case "preset":
		return menuPreset(c, d)
	case "theme":
		return menuTheme(c, d)
	case "wall":
		return menuWall(c, d, c.Get("monitor"))
	case "bar":
		return menuBar(c, d)
	case "notify":
		return menuNotify(c)
	case "power":
		return menuPower(c)
	}
	return fmt.Errorf("unknown menu '%s' (%s)", name, strings.Join(menuNames, ", "))
}

func menuHub(c *Ctx, d *desk.Desk) error {
	st := desk.Status(c.Env)
	dnd := "on"
	if st.Paused {
		dnd = "do not disturb"
	}
	t := d.Get("theme")
	w, _ := d.WallFor("*")
	items := []desk.Item{
		{Label: "Favorites", Icon: "starred", Info: fmt.Sprintf("%d pinned", len(d.Favs()))},
		{Label: "Presets", Icon: "preferences-desktop-theme", Info: "theme + bar + wallpapers + notifications"},
		{Label: "Themes", Icon: "preferences-color", Info: t},
		{Label: "Wallpapers", Icon: "preferences-desktop-wallpaper", Info: filepath.Base(w.Path)},
		{Label: "Bar layout", Icon: "view-split-top-bottom", Info: d.Get("bar")},
		{Label: "Notifications", Icon: "preferences-system-notifications", Info: dnd},
		{Label: "Power", Icon: "system-shutdown", Info: "lock, logout, suspend, reboot"},
		{Label: "Hyperspace TUI", Icon: "utilities-terminal", Info: "full editor"},
	}
	i, err := desk.Rofi(c.Env, "Hyperspace", "", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	switch i {
	case 0:
		return menuFav(c, d)
	case 1:
		return menuPreset(c, d)
	case 2:
		return menuTheme(c, d)
	case 3:
		return menuWall(c, d, c.Get("monitor"))
	case 4:
		return menuBar(c, d)
	case 5:
		return menuNotify(c)
	case 6:
		return menuPower(c)
	}
	term := "kitty"
	if v := os.Getenv("TERMINAL"); v != "" {
		term = v
	}
	return desk.RunDetached(c.Env, term+" -e hyperspace")
}

func menuFav(c *Ctx, d *desk.Desk) error {
	fs := d.Favs()
	var items []desk.Item
	for _, f := range fs {
		items = append(items, desk.Item{Label: f.Label, Icon: f.Icon, Info: f.Cmd})
	}
	i, err := desk.Rofi(c.Env, "Favorites", "add: hyperspace fav add <id> <command> -d <label>", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	return desk.RunDetached(c.Env, fs[i].Cmd)
}

func menuPreset(c *Ctx, d *desk.Desk) error {
	ps := desk.Presets(c.Env)
	var items []desk.Item
	for _, p := range ps {
		icon := ""
		if t, ok := p.Values["theme"]; ok {
			if th, err := desk.LoadTheme(c.Env, t); err == nil {
				icon = desk.ThemeIcon(c.Env, th)
			}
		}
		items = append(items, desk.Item{Label: p.Name, Icon: icon, Info: p.Desc})
	}
	if len(items) == 0 {
		return fmt.Errorf("no presets — save one with 'hyperspace preset save <name>'")
	}
	i, err := desk.Rofi(c.Env, "Preset", "", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	parts := d.ApplyPreset(ps[i])
	if len(parts) == 0 {
		return nil
	}
	return c.applyParts(d, parts...)
}

func menuTheme(c *Ctx, d *desk.Desk) error {
	ts := desk.Themes(c.Env)
	cur := 0
	var items []desk.Item
	for i, t := range ts {
		if t.Name == d.Get("theme") {
			cur = i
		}
		items = append(items, desk.Item{Label: t.Name, Icon: desk.ThemeIcon(c.Env, t), Info: t.Desc})
	}
	i, err := desk.Rofi(c.Env, "Theme", "", "menu.rasi", items, cur)
	if err != nil {
		return err
	}
	d.Set("theme", ts[i].Name)
	return c.applyParts(d, desk.PartTheme)
}

func menuBar(c *Ctx, d *desk.Desk) error {
	ls := d.Layouts()
	cur := 0
	var items []desk.Item
	for i, l := range ls {
		if l == d.Get("bar") {
			cur = i
		}
		items = append(items, desk.Item{Label: l, Icon: "view-split-top-bottom"})
	}
	i, err := desk.Rofi(c.Env, "Bar layout", "", "menu.rasi", items, cur)
	if err != nil {
		return err
	}
	d.Set("bar", ls[i])
	return c.applyParts(d, desk.PartBar)
}

// menuWall: pick a monitor (when several and none given), then a file.
func menuWall(c *Ctx, d *desk.Desk, mon string) error {
	mons := desk.Monitors(c.Env)
	if mon == "" && len(mons) > 1 {
		items := []desk.Item{{Label: "All monitors", Icon: "video-display", Info: "fallback for every output"}}
		for _, m := range mons {
			w, _ := d.WallFor(m.Name)
			items = append(items, desk.Item{Label: m.Name, Icon: "video-display",
				Info: fmt.Sprintf("%dx%d %s · %s", m.Width, m.Height, m.Description, filepath.Base(w.Path))})
		}
		i, err := desk.Rofi(c.Env, "Monitor", "", "menu.rasi", items, 0)
		if err != nil {
			return err
		}
		if i > 0 {
			mon = mons[i-1].Name
		} else {
			mon = "*"
			// a fallback is hidden behind per-monitor assignments; drop them
			for _, m := range mons {
				d.ClearWall(m.Name)
			}
		}
	}
	lib := d.Library("")
	// action rows come first; library files follow at index len(actions)+n
	const (
		rowURL = iota
		rowFiles
		rowRandom
		nActions
	)
	items := []desk.Item{
		{Label: "Add from URL…", Icon: "emblem-downloads", Info: "YouTube, gif or image link"},
		{Label: "Add files…", Icon: "document-open", Info: "images, videos, gifs"},
		{Label: "Random", Icon: "media-playlist-shuffle", Info: "any image or video"},
	}
	for _, p := range lib {
		items = append(items, desk.Item{Label: filepath.Base(p), Icon: d.Thumb(p), Info: desk.MediaKind(p)})
	}
	target := orAll(mon)
	sel := 0
	if len(lib) > 0 {
		sel = nActions // preselect the newest wallpaper
	}
	i, err := desk.Rofi(c.Env, "Wallpaper", "for "+target, "wall.rasi", items, sel)
	if err != nil {
		return err
	}
	pick := ""
	switch i {
	case rowURL:
		u, err := desk.Prompt(c.Env, "URL", "Image, video or gif link, or a page yt-dlp knows (YouTube, tenor…)")
		if err != nil {
			return err
		}
		got, err := c.importWalls(d, []string{u}, true)
		if err != nil {
			return err
		}
		pick = got[0]
	case rowFiles:
		start := c.Env.Expand("~/Downloads")
		if st, serr := os.Stat(start); serr != nil || !st.IsDir() {
			start = c.Env.Home
		}
		files, err := desk.PickFiles(c.Env, "Add wallpapers", start)
		if err != nil {
			return err
		}
		got, err := c.importWalls(d, files, true)
		if len(got) == 0 {
			return err
		}
		if err != nil {
			menuError(c, err)
		}
		if len(got) > 1 {
			// several files: back to the picker, now showing them first
			return menuWall(c, d, mon)
		}
		pick = got[0]
	case rowRandom:
		if len(lib) == 0 {
			return fmt.Errorf("no wallpapers in %s", strings.Join(d.Dirs(), ", "))
		}
		pick = lib[rand.Intn(len(lib))]
	default:
		pick = lib[i-nActions]
	}
	if err := d.SetWall(mon, pick); err != nil {
		return err
	}
	return c.applyParts(d, desk.PartWall)
}

func menuNotify(c *Ctx) error {
	st := desk.Status(c.Env)
	if !st.Running {
		return fmt.Errorf("dunst is not running")
	}
	dnd := desk.Item{Label: "Do not disturb", Icon: "notifications-disabled", Info: "off"}
	if st.Paused {
		dnd = desk.Item{Label: "Resume notifications", Icon: "preferences-system-notifications", Info: fmt.Sprintf("%d waiting", st.Waiting)}
	}
	items := []desk.Item{
		dnd,
		{Label: "History", Icon: "document-open-recent", Info: fmt.Sprintf("%d", st.History)},
		{Label: "Show last again", Icon: "edit-undo"},
		{Label: "Close all", Icon: "window-close"},
		{Label: "Clear history", Icon: "edit-clear-all"},
		{Label: "Test notifications", Icon: "dialog-information", Info: "preview the theme"},
	}
	rules, _ := desk.Rules(c.Env)
	for _, r := range rules {
		state := "off"
		if r.Enabled {
			state = "on"
		}
		items = append(items, desk.Item{Label: "Rule: " + r.Name, Icon: "view-filter", Info: state})
	}
	i, err := desk.Rofi(c.Env, "Notifications", "", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	switch i {
	case 0:
		_, err = desk.Ctl(c.Env, "set-paused", "toggle")
	case 1:
		err = menuNotifyHistory(c)
	case 2:
		_, err = desk.Ctl(c.Env, "history-pop")
	case 3:
		_, err = desk.Ctl(c.Env, "close-all")
	case 4:
		_, err = desk.Ctl(c.Env, "history-clear")
	case 5:
		err = desk.Test(c.Env, []string{"low", "normal", "critical"})
	default:
		_, err = desk.Ctl(c.Env, "rule", rules[i-6].Name, "toggle")
	}
	return err
}

func menuNotifyHistory(c *Ctx) error {
	h, err := desk.History(c.Env)
	if err != nil {
		return err
	}
	if len(h) == 0 {
		return fmt.Errorf("notification history is empty")
	}
	var items []desk.Item
	for _, n := range h {
		items = append(items, desk.Item{Label: oneLine(n.Summary+" — "+n.Body, 90), Info: n.App + " · " + agoTime(n.When)})
	}
	i, err := desk.Rofi(c.Env, "History", "enter: show again", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	_, err = desk.Ctl(c.Env, "history-pop", fmt.Sprint(h[i].ID))
	return err
}

func menuPower(c *Ctx) error {
	items := []desk.Item{
		{Label: "Lock", Icon: "system-lock-screen"},
		{Label: "Suspend", Icon: "system-suspend"},
		{Label: "Logout", Icon: "system-log-out"},
		{Label: "Reboot", Icon: "system-reboot"},
		{Label: "Shutdown", Icon: "system-shutdown"},
	}
	cmds := []string{"hyprlock", "systemctl suspend", `hyprctl dispatch 'hl.dsp.exit()'`, "systemctl reboot", "systemctl poweroff"}
	i, err := desk.Rofi(c.Env, "Power", "", "menu.rasi", items, 0)
	if err != nil {
		return err
	}
	if i >= 2 && !desk.Confirm(c.Env, items[i].Label+"?") {
		return nil
	}
	return desk.RunDetached(c.Env, cmds[i])
}
