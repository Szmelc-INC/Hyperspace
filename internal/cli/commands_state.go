package cli

import (
	"fmt"
	"github.com/Szmelc-INC/Hyperspace/internal/desk"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	"github.com/Szmelc-INC/Hyperspace/internal/session"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

// TUI is set by main to avoid an import cycle (tui imports cli helpers).
var TUI func(c *Ctx, tab string) error

func init() {
	register(
		&Command{Name: "tui", Args: "[tab]", Short: "Open the interactive manager (default in a terminal)", Group: "Interface", Comp: "tabs", Run: cmdTUI,
			Long: "Tabs: " + strings.Join(tabNames(), ", ") + ".\n--profile NAME opens it on a profile, --repo on the repo tree."},
		&Command{Name: "profile", Args: "<action>", Short: "Save, switch and edit whole-environment profiles", Group: "Profiles & state", Run: cmdProfile,
			Long: "A profile is a full copy of every module's configs (hypr, waybar, dunst, rofi …).\n" +
				"apply installs it over the live configs (snapshot first); switch also saves the\n" +
				"live state into the active profile first, so nothing is lost. Edit a profile's\n" +
				"Hyprland settings without touching the desktop: 'hyperspace --profile NAME bind …'\n" +
				"or 'hyperspace tui --profile NAME'.",
			Subs: []Sub{
				{"list", "", "Profiles (--json)", ""},
				{"save", "<name> [mods]", "Capture live configs (-m note, --from repo|profile:<name>)", "none"},
				{"update", "<name> [mods]", "Re-capture live configs into an existing profile", "profiles"},
				{"apply", "<name> [mods]", "Install a profile over the live configs", "profiles"},
				{"switch", "<name>", "Save the active profile, then apply another", "profiles"},
				{"diff", "<name> [mods]", "Diff profile → live", "profiles"},
				{"status", "<name>", "Compare a profile with live per module", "profiles"},
				{"show", "<name>", "Details and files", "profiles"},
				{"current", "", "Name of the active profile", ""},
				{"note", "<name> <text>", "Set the note", "profiles"},
				{"rename", "<name> <new>", "Rename", "profiles"},
				{"copy", "<name> <new>", "Duplicate", "profiles"},
				{"rm", "<name>", "Delete", "profiles"},
				{"export", "<name> [file]", "Write <name>.tar.gz", "profiles"},
				{"import", "<file> [name]", "Import an exported profile", "files"},
			}},
		&Command{Name: "prune", Args: "[keep]", Short: "Delete old snapshots, keep the newest (default 20)", Group: "Profiles & state", Run: cmdPrune},
		&Command{Name: "session", Args: "<action>", Short: "Save and relaunch the open windows of the desktop", Group: "Profiles & state", Run: cmdSession,
			Long: "save records every window (command, working dir, workspace, floating geometry).\n" +
				"restore launches the apps that are not open, each on its saved workspace\n" +
				"(silently, no focus stealing). Windows that are already open are left alone.",
			Subs: []Sub{
				{"list", "", "Saved sessions (--json)", ""},
				{"save", "[name]", "Save the open windows (-m note; same name replaces)", "none"},
				{"show", "<name>", "Windows in a session and what restore would do", "sessions"},
				{"restore", "<name>", "Launch the session's missing apps", "sessions"},
				{"rm", "<name>", "Delete a session", "sessions"},
			}},
		&Command{Name: "pkg", Args: "<action>", Short: "Packages the environment needs: status, install, extras", Group: "System", Run: cmdPkg,
			Long: "Install uses pkexec pacman (graphical password prompt, never sudo); AUR packages\n" +
				"go through paru/yay with --sudo pkexec.",
			Subs: []Sub{
				{"list", "", "Every package with its state (--json)", ""},
				{"missing", "", "Packages whose programs are missing", ""},
				{"install", "[names]", "Install names, or every missing package", "packages"},
				{"remove", "<names>", "Uninstall (pacman -Rns)", "packages"},
				{"add", "<name> [note]", "Track an extra package for this environment", "none"},
				{"forget", "<name>", "Stop tracking an extra package", "packages"},
				{"info", "<name>", "pacman -Qi / -Si", "packages"},
			}},
		&Command{Name: "__complete", Short: "internal: completion values", Group: "Meta", Run: cmdComplete},
	)
}

func cmdTUI(c *Ctx, args []string) error {
	if TUI == nil {
		return fmt.Errorf("TUI not available in this build")
	}
	tab := ""
	if len(args) > 0 {
		tab = args[0]
	}
	return TUI(c, tab)
}

// verifyRepo runs Hyprland --verify-config on the repo hypr config.
func (c *Ctx) verifyRepo() (string, error) {
	dir := filepath.Join(c.Env.Root, "config", "hypr")
	v := hypr.Verify(dir, nil)
	if !v.Ran {
		return "skipped", nil
	}
	if v.OK {
		return "", nil
	}
	return v.Output, fmt.Errorf("config error")
}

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

// ── profiles ──────────────────────────────────────────────────────────────

func cmdProfile(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	e := c.Env
	name := ""
	if len(args) > 1 {
		name = args[1]
	}
	mods := func(from int) ([]core.Module, error) {
		if len(args) > from {
			return core.SelectModules(args[from:])
		}
		return core.Modules, nil
	}
	switch args[0] {
	case "list", "ls":
		ps := e.Profiles()
		if c.Opt.JSON {
			if ps == nil {
				ps = []core.Profile{}
			}
			return printJSON(ps)
		}
		if len(ps) == 0 {
			ui.Info("no profiles yet — 'hyperspace profile save <name>' captures the live configs")
			return nil
		}
		rows := [][]string{{"", "PROFILE", "FILES", "UPDATED", "MODULES", "NOTE"}}
		for _, p := range ps {
			mark := " "
			if p.Active {
				mark = ui.BadgeOK("active")
			}
			rows = append(rows, []string{mark, ui.Bold(p.Name), fmt.Sprintf("%5d", p.Files), ago(p.Updated), ui.Dim(strings.Join(p.Modules, ",")), p.Note})
		}
		ui.Table(rows)
		return nil
	case "current":
		if a := e.ActiveProfile(); a != "" {
			fmt.Println(a)
			return nil
		}
		return exitCode(1)
	case "save", "update":
		if err := needArgs(args, 2, "profile "+args[0]+" <name> [mods]"); err != nil {
			return err
		}
		ms, err := mods(2)
		if err != nil {
			return err
		}
		from := c.Get("from")
		if from != "" && from != "live" && from != "repo" && !strings.HasPrefix(from, "profile:") {
			from = "profile:" + from
		}
		if args[0] == "update" {
			if _, err := e.ProfileSource(name); err != nil {
				return err
			}
			if len(args) == 2 {
				ms, _ = e.ProfileModules(name)
			}
		}
		p, err := e.SaveProfile(name, c.Get("note"), from, ms, args[0] == "update")
		if err != nil {
			return err
		}
		if !c.Opt.DryRun {
			ui.Info("%s profile %s — %d files (%s)", ui.BadgeOK("saved"), p.Name, p.Files, strings.Join(p.Modules, ", "))
		}
		return nil
	case "apply", "switch":
		if err := needArgs(args, 2, "profile "+args[0]+" <name>"); err != nil {
			return err
		}
		src, err := e.ProfileSource(name)
		if err != nil {
			return err
		}
		ms, _ := e.ProfileModules(name)
		if len(args) > 2 && args[0] == "apply" {
			if ms, err = core.SelectModules(args[2:]); err != nil {
				return err
			}
		}
		ops := e.Plan(src, ms, false)
		if cur := e.ActiveProfile(); args[0] == "switch" && cur != "" && cur != name {
			ui.Info("%s the live configs are saved into profile %s first", ui.Acc("switch"), cur)
		}
		if len(ops) == 0 && args[0] == "apply" {
			ui.Info("%s live configs already match %s", ui.BadgeOK("nothing to apply"), name)
			if !c.Opt.DryRun {
				return e.SetActive(name)
			}
			return nil
		}
		ui.Info("%s profile %s → %d file(s)", ui.Acc(args[0]), name, len(ops))
		for _, op := range ops {
			ui.Info("  %s %s", ui.Dim(fmt.Sprintf("%-9s", op.State)), e.Tilde(op.Dst))
		}
		if err := c.confirm("Proceed?"); err != nil {
			return err
		}
		var id string
		var n int
		if args[0] == "switch" {
			id, n, err = e.SwitchProfile(name)
		} else {
			id, n, err = e.ApplyProfile(name, ms)
		}
		if err != nil {
			return err
		}
		if c.Opt.DryRun {
			return nil
		}
		if id != "" {
			ui.Info("%s %s", ui.Dim("backup:"), id)
		}
		if rep, err := RerenderDesk(e, ms); err != nil {
			ui.Warn("desktop render: %v", err)
		} else if len(rep.Written) > 0 {
			ui.Info("  %s %d include file(s) from the desktop state", ui.Dim("rendered"), len(rep.Written))
		}
		if c.Opt.AutoReload {
			for _, m := range ms {
				if msg, _ := e.Reload(m); msg != "" {
					ui.Info("  %s %s", ui.Acc(m.Name), msg)
				}
			}
		}
		ui.Info("%s %s is active (%d files)", ui.BadgeOK("applied"), name, n)
		return nil
	case "diff", "status":
		if err := needArgs(args, 2, "profile "+args[0]+" <name> [mods]"); err != nil {
			return err
		}
		c.Flags["from"] = name
		if args[0] == "diff" {
			return cmdDiff(c, args[2:])
		}
		return cmdStatus(c, args[2:])
	case "show":
		if err := needArgs(args, 2, "profile show <name>"); err != nil {
			return err
		}
		p, err := e.GetProfile(name)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			return printJSON(p)
		}
		fmt.Printf("%s %s\n", ui.Badge("profile"), ui.Bold(p.Name))
		for _, kv := range [][2]string{{"note", p.Note}, {"created", p.Created}, {"updated", p.Updated}, {"origin", p.Origin},
			{"modules", strings.Join(p.Modules, ", ")}, {"active", strconv.FormatBool(p.Active)}, {"path", e.Tilde(p.Path)}} {
			if kv[1] != "" {
				fmt.Printf("  %s %s\n", ui.Dim(fmt.Sprintf("%-8s", kv[0])), kv[1])
			}
		}
		src, _ := e.ProfileSource(name)
		for _, m := range core.Modules {
			if files := core.ListFiles(src.Path(m), false); len(files) > 0 {
				st := e.Status(src, m)
				badge := ui.BadgeOK("= live")
				if st.Dirty() {
					badge = ui.BadgeBad(fmt.Sprintf("%d differ", st.Modified+st.Missing))
				}
				fmt.Printf("  %s %s %s\n", ui.Pad(ui.Acc(m.Name), 12), ui.Pad(fmt.Sprintf("%d files", len(files)), 10), badge)
			}
		}
		return nil
	case "note":
		if err := needArgs(args, 3, "profile note <name> <text>"); err != nil {
			return err
		}
		return e.SetProfileNote(name, strings.Join(args[2:], " "))
	case "rename", "copy", "cp", "mv":
		if err := needArgs(args, 3, "profile "+args[0]+" <name> <new>"); err != nil {
			return err
		}
		cp := args[0] == "copy" || args[0] == "cp"
		if err := e.RenameProfile(name, args[2], cp); err != nil {
			return err
		}
		ui.Info("%s %s → %s", ui.BadgeOK(map[bool]string{true: "copied", false: "renamed"}[cp]), name, args[2])
		return nil
	case "rm", "delete", "remove":
		if err := needArgs(args, 2, "profile rm <name>"); err != nil {
			return err
		}
		if _, err := e.ProfileSource(name); err != nil {
			return err
		}
		if err := c.confirm("Delete profile " + name + "?"); err != nil {
			return err
		}
		if c.Opt.DryRun {
			return nil
		}
		if err := e.DeleteProfile(name); err != nil {
			return err
		}
		ui.Info("%s profile %s", ui.BadgeOK("deleted"), name)
		return nil
	case "export":
		if err := needArgs(args, 2, "profile export <name> [file]"); err != nil {
			return err
		}
		out := name + ".tar.gz"
		if len(args) > 2 {
			out = args[2]
		}
		if err := e.ExportProfile(name, out); err != nil {
			return err
		}
		ui.Info("%s %s", ui.BadgeOK("exported"), out)
		return nil
	case "import":
		if err := needArgs(args, 2, "profile import <file> [name]"); err != nil {
			return err
		}
		as := ""
		if len(args) > 2 {
			as = args[2]
		}
		n, err := e.ImportProfile(args[1], as)
		if err != nil {
			return err
		}
		ui.Info("%s profile %s", ui.BadgeOK("imported"), n)
		return nil
	}
	return fmt.Errorf("unknown action 'profile %s' (see 'hyperspace help profile')", args[0])
}

func cmdPrune(c *Ctx, args []string) error {
	keep := 20
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 0 {
			return fmt.Errorf("keep must be a number")
		}
		keep = n
	}
	snaps := c.Env.Snapshots()
	if len(snaps) <= keep {
		ui.Info("%s %d snapshot(s), nothing to prune", ui.BadgeOK("ok"), len(snaps))
		return nil
	}
	old := snaps[:len(snaps)-keep]
	if err := c.confirm(fmt.Sprintf("Delete %d old snapshot(s)?", len(old))); err != nil {
		return err
	}
	for _, s := range old {
		if c.Opt.DryRun {
			core.Would("rm -r %s", c.Env.Tilde(s.Path))
			continue
		}
		if err := c.Env.DeleteSnapshot(s.ID); err != nil {
			return err
		}
	}
	ui.Info("%s %d snapshot(s) removed, %d kept", ui.BadgeOK("pruned"), len(old), keep)
	return nil
}

// ── sessions ──────────────────────────────────────────────────────────────

func cmdSession(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	e := c.Env
	switch args[0] {
	case "list", "ls":
		ss := session.List(e)
		if c.Opt.JSON {
			if ss == nil {
				ss = []session.Session{}
			}
			return printJSON(ss)
		}
		if len(ss) == 0 {
			ui.Info("no sessions yet — 'hyperspace session save <name>' records the open windows")
			return nil
		}
		rows := [][]string{{"SESSION", "WINDOWS", "SAVED", "NOTE"}}
		for _, s := range ss {
			rows = append(rows, []string{ui.Bold(s.Name), fmt.Sprintf("%7d", len(s.Windows)), ago(s.Created), s.Note})
		}
		ui.Table(rows)
		return nil
	case "save":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		s, err := session.Save(e, name, c.Get("note"))
		if err != nil {
			return err
		}
		if !c.Opt.DryRun {
			ui.Info("%s session %s — %d window(s)", ui.BadgeOK("saved"), s.Name, len(s.Windows))
		}
		return nil
	case "show":
		if err := needArgs(args, 2, "session show <name>"); err != nil {
			return err
		}
		s, err := session.Get(e, args[1])
		if err != nil {
			return err
		}
		open, _ := hypr.Clients()
		plan := session.Plan(s, open)
		if c.Opt.JSON {
			return printJSON(map[string]any{"session": s, "plan": plan})
		}
		rows := [][]string{{"WS", "CLASS", "COMMAND", "RESTORE"}}
		sort.SliceStable(plan, func(i, j int) bool { return plan[i].Window.Workspace < plan[j].Window.Workspace })
		for _, l := range plan {
			act := ui.AccPlain("launch")
			if l.Reason != "" {
				act = ui.Muted(l.Reason)
			}
			rows = append(rows, []string{l.Window.Workspace, ui.Bold(l.Window.Class), truncate(l.Window.Cmd, 60), act})
		}
		ui.Table(rows)
		return nil
	case "restore":
		if err := needArgs(args, 2, "session restore <name>"); err != nil {
			return err
		}
		plan, err := session.Restore(e, args[1])
		if err != nil {
			return err
		}
		n := 0
		for _, l := range plan {
			if l.Reason == "" {
				n++
				ui.Info("  %s %s → ws %s", ui.Acc("launch"), l.Window.Class, l.Window.Workspace)
			} else if strings.HasPrefix(l.Reason, "failed") {
				ui.Warn("%s: %s", l.Window.Class, l.Reason)
			}
		}
		ui.Info("%s %d app(s) launched, %d already open", ui.BadgeOK("restored"), n, len(plan)-n)
		return nil
	case "rm", "delete", "remove":
		if err := needArgs(args, 2, "session rm <name>"); err != nil {
			return err
		}
		if c.Opt.DryRun {
			core.Would("delete session %s", args[1])
			return nil
		}
		if err := session.Delete(e, args[1]); err != nil {
			return err
		}
		ui.Info("%s session %s", ui.BadgeOK("deleted"), args[1])
		return nil
	}
	return fmt.Errorf("unknown action 'session %s' (see 'hyperspace help session')", args[0])
}

// ── packages ──────────────────────────────────────────────────────────────

func cmdPkg(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	e := c.Env
	switch args[0] {
	case "list", "ls", "missing":
		ps := e.Packages()
		if args[0] == "missing" {
			ps = e.MissingPackages()
		}
		if c.Opt.JSON {
			if ps == nil {
				ps = []core.PkgState{}
			}
			return printJSON(ps)
		}
		rows := [][]string{{"", "PACKAGE", "VERSION", "SOURCE", "USED BY", "WHAT"}}
		for _, p := range ps {
			st := ui.BadgeOK("ok")
			switch {
			case !p.Installed && p.Required:
				st = ui.BadgeBad("missing")
			case !p.Installed:
				st = ui.Red("missing")
			case !p.BinsOK:
				st = ui.Red("no bin")
			}
			rows = append(rows, []string{st, ui.Bold(p.Name), ui.Dim(p.Version), p.Repo, ui.Dim(p.UsedBy), p.Desc})
		}
		ui.Table(rows)
		if args[0] == "missing" && len(ps) == 0 {
			ui.Info("%s every package is installed", ui.BadgeOK("ok"))
		}
		return nil
	case "install":
		names := args[1:]
		if len(names) == 0 {
			for _, p := range e.MissingPackages() {
				if p.Repo != "local" {
					names = append(names, p.Name)
				}
			}
		}
		if len(names) == 0 {
			ui.Info("%s nothing to install", ui.BadgeOK("ok"))
			return nil
		}
		cmd, err := core.InstallCommand(e.FindPackages(names))
		if err != nil {
			return err
		}
		if c.Opt.DryRun || e.Sandbox {
			core.Would("%s", strings.Join(cmd.Args, " "))
			return nil
		}
		if err := core.CanRun(cmd); err != nil {
			return err
		}
		return runInteractive(cmd.Args[0], cmd.Args[1:]...)
	case "remove", "rm":
		if err := needArgs(args, 2, "pkg remove <names>"); err != nil {
			return err
		}
		cmd := core.RemoveCommand(args[1:])
		if c.Opt.DryRun || e.Sandbox {
			core.Would("%s", strings.Join(cmd.Args, " "))
			return nil
		}
		return runInteractive(cmd.Args[0], cmd.Args[1:]...)
	case "add":
		if err := needArgs(args, 2, "pkg add <name> [note]"); err != nil {
			return err
		}
		if err := e.SetUserPackage(args[1], strings.Join(args[2:], " "), false); err != nil {
			return err
		}
		ui.Info("%s %s is tracked (install with 'hyperspace pkg install %s')", ui.BadgeOK("added"), args[1], args[1])
		return nil
	case "forget":
		if err := needArgs(args, 2, "pkg forget <name>"); err != nil {
			return err
		}
		if err := e.SetUserPackage(args[1], "", true); err != nil {
			return err
		}
		ui.Info("%s %s", ui.BadgeOK("forgotten"), args[1])
		return nil
	case "info":
		if err := needArgs(args, 2, "pkg info <name>"); err != nil {
			return err
		}
		fmt.Print(core.PackageInfo(args[1]))
		return nil
	}
	return fmt.Errorf("unknown action 'pkg %s' (see 'hyperspace help pkg')", args[0])
}

// ── completion values ─────────────────────────────────────────────────────

func cmdComplete(c *Ctx, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if v, ok := staticValues(args[0]); ok {
		fmt.Println(strings.Join(v, "\n"))
		return nil
	}
	var out []string
	switch args[0] {
	case "themes":
		for _, t := range desk.Themes(c.Env) {
			out = append(out, t.Name)
		}
	case "presets":
		for _, p := range desk.Presets(c.Env) {
			out = append(out, p.Name)
		}
	case "bars":
		if d, err := desk.Open(c.Env); err == nil {
			out = d.Layouts()
		}
	case "favs":
		if d, err := desk.Open(c.Env); err == nil {
			for _, f := range d.Favs() {
				out = append(out, f.ID)
			}
		}
	case "monitors":
		out = append(out, "all")
		for _, m := range desk.Monitors(c.Env) {
			out = append(out, m.Name)
		}
	case "profiles":
		for _, p := range c.Env.Profiles() {
			out = append(out, p.Name)
		}
	case "snapshots":
		for _, s := range c.Env.Snapshots() {
			out = append(out, s.ID)
		}
	case "sessions":
		for _, s := range session.List(c.Env) {
			out = append(out, s.Name)
		}
	case "packages":
		for _, p := range c.Env.Packages() {
			out = append(out, p.Name)
		}
	case "options":
		for _, o := range hypr.Options() {
			out = append(out, o.Path)
		}
	case "binds":
		if cfg, _, err := c.loadHypr(); err == nil {
			for _, b := range cfg.Entries(bindsCol()) {
				out = append(out, b.Get("keys").Text())
			}
		}
	}
	if len(out) > 0 {
		fmt.Println(strings.Join(out, "\n"))
	}
	_ = os.Stdout
	return nil
}
