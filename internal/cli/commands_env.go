package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

func init() {
	register(
		&Command{Name: "list", Short: "List modules and where they install", Group: "Components", Run: cmdList,
			Long: "Module, file count, install target and description. Supports --json."},
		&Command{Name: "status", Args: "[mods]", Short: "Compare the source (repo or --from profile) with live configs", Group: "Components", Comp: "modules", Run: cmdStatus,
			Long: "Per module: files in sync, modified, missing or linked. Supports --json.\nExit code 1 when anything differs."},
		&Command{Name: "diff", Args: "[mods]", Short: "Unified diff source → live", Group: "Components", Comp: "modules", Run: cmdDiff,
			Long: "Unified diff from the source (---) to live (+++) for modified files."},
		&Command{Name: "install", Args: "[mods]", Short: "Deploy configs (snapshots what it replaces)", Group: "Components", Comp: "modules", Run: cmdInstall,
			Long: "Deploy source files to their targets. Every file that would be replaced is\nsaved first into a timestamped snapshot (see 'backups'). Asks for\nconfirmation unless -y. --link makes symlinks into the source instead.\n--from <profile> installs a profile's files (same as 'profile apply')."},
		&Command{Name: "sync", Args: "[mods]", Short: "Pull live edits back into the repo", Group: "Components", Comp: "modules", Run: cmdSync,
			Long: "Copy live files back into the repo, for files the repo already tracks.\nUntracked live files are listed, not added. Commit the result with git."},
		&Command{Name: "edit", Args: "[module|file]", Short: "Open a module's main config in $EDITOR", Group: "Components", Comp: "modules", Run: cmdEdit,
			Long: "Without an argument opens the live hyprland.lua. A module name opens its\nmain file; a path relative to ~/.config opens that file."},
		&Command{Name: "reload", Args: "[mods]", Short: "Reload running components", Group: "Components", Comp: "modules", Run: cmdReload,
			Long: "hypr: hyprctl reload; waybar: SIGUSR2; dunst: dunstctl reload; kitty: SIGUSR1;\ntmux: source-file (when a server runs); cava: SIGUSR2 (colors).\nNever signals anything with --home (sandbox)."},
		&Command{Name: "backup", Args: "[mods]", Short: "Snapshot live configs", Group: "Profiles & state", Comp: "modules", Run: cmdBackup,
			Long: "Snapshot the live files of the modules into $XDG_STATE_HOME/hyperspace/backups.\n-m sets a label."},
		&Command{Name: "backups", Short: "List snapshots", Group: "Profiles & state", Run: cmdBackups,
			Long: "List snapshots with id, file count, reason and label. Supports --json."},
		&Command{Name: "restore", Args: "<id>", Short: "Restore a snapshot", Group: "Profiles & state", Comp: "snapshots", Run: cmdRestore,
			Long: "Put a snapshot back in place. The current state is snapshotted first."},
		&Command{Name: "wizard", Short: "Check programs, Hyprland version, config and dead paths", Group: "System", Run: cmdWizard,
			Long: "Check programs, Hyprland >= 0.57 (Lua config), Hyprland --verify-config on the\nrepo config, and paths referenced by configs that do not exist.\nSupports --json. Exit code 1 on problems."},
		&Command{Name: "completion", Args: "bash|zsh|fish", Short: "Print a completion script", Group: "Meta", Comp: "shells", Run: cmdCompletion, NoEnv: true},
		&Command{Name: "version", Short: "Print version", Group: "Meta", NoEnv: true, Run: func(*Ctx, []string) error {
			fmt.Println("hyperspace " + core.Version)
			return nil
		}},
		&Command{Name: "help", Args: "[command]", Short: "Show help (per command too)", Group: "Meta", Comp: "commands", NoEnv: true, Run: cmdHelp},
	)
}

// source resolves --from (repo by default).
func (c *Ctx) source() (core.Source, error) {
	from := c.Get("from")
	if from == "" || from == "repo" {
		return c.Env.RepoSource(), nil
	}
	return c.Env.ProfileSource(strings.TrimPrefix(from, "profile:"))
}

func cmdList(c *Ctx, _ []string) error {
	src := c.Env.RepoSource()
	type item struct {
		Name        string `json:"name"`
		Source      string `json:"source"`
		Target      string `json:"target"`
		Files       int    `json:"files"`
		Description string `json:"description"`
	}
	var items []item
	for _, m := range core.Modules {
		items = append(items, item{m.Name, src.Path(m), c.Env.Target(m), len(core.ListFiles(src.Path(m), false)), m.Desc})
	}
	if c.Opt.JSON {
		return printJSON(items)
	}
	rows := [][]string{{"MODULE", "FILES", "TARGET", "DESCRIPTION"}}
	for _, it := range items {
		rows = append(rows, []string{ui.Bold(it.Name), fmt.Sprintf("%5d", it.Files), c.Env.Tilde(it.Target), ui.Dim(it.Description)})
	}
	ui.Table(rows)
	return nil
}

func cmdStatus(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	src, err := c.source()
	if err != nil {
		return err
	}
	var all []core.ModStatus
	dirty := false
	for _, m := range mods {
		st := c.Env.Status(src, m)
		dirty = dirty || st.Dirty()
		all = append(all, st)
	}
	if c.Opt.JSON {
		printJSON(all)
	} else {
		rows := [][]string{{"MODULE", "  OK", " MOD", "MISS", "LINK", "STATE"}}
		for _, st := range all {
			badge := ui.BadgeOK("in sync")
			if st.Dirty() {
				badge = ui.BadgeBad("drift")
			}
			rows = append(rows, []string{ui.Bold(st.Name), fmt.Sprintf("%4d", st.OK), fmt.Sprintf("%4d", st.Modified),
				fmt.Sprintf("%4d", st.Missing), fmt.Sprintf("%4d", st.Linked), badge})
		}
		ui.Table(rows)
		if !c.Opt.Quiet {
			for _, st := range all {
				for _, ch := range st.Changes {
					fmt.Printf("  %s %s %s\n", ui.Red(fmt.Sprintf("%-9s", ch.State)), ui.Dim(st.Name+":"), ch.File)
				}
			}
		}
	}
	if dirty {
		return exitCode(1)
	}
	return nil
}

func cmdDiff(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	src, err := c.source()
	if err != nil {
		return err
	}
	any := false
	for _, m := range mods {
		if d := c.Env.ModuleDiff(src, m, ui.Color); d != "" {
			any = true
			fmt.Print(d)
		}
	}
	if !any {
		ui.Info("%s", ui.BadgeOK("no differences"))
	}
	return nil
}

func cmdInstall(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	src, err := c.source()
	if err != nil {
		return err
	}
	link := c.Opt.Mode == "link"
	ops := c.Env.Plan(src, mods, link)
	if len(ops) == 0 {
		ui.Info("%s everything already matches", ui.BadgeOK("nothing to install"))
		if rep, err := RerenderDesk(c.Env, mods); err != nil {
			ui.Warn("desktop render: %v", err)
		} else if len(rep.Written) > 0 {
			ui.Info("  %s %d include file(s) from the desktop state", ui.Dim("rendered"), len(rep.Written))
		}
		return nil
	}
	ui.Info("%s (%s, from %s) → %d file(s):", ui.Acc("install"), c.Opt.Mode, src.Name, len(ops))
	for _, op := range ops {
		ui.Info("  %s %s", ui.Dim(fmt.Sprintf("%-9s", op.State)), c.Env.Tilde(op.Dst))
	}
	if err := c.confirm("Proceed?"); err != nil {
		return err
	}
	id, err := c.Env.Apply(ops, link, "install from "+src.Name)
	if err != nil {
		return err
	}
	if c.Opt.DryRun {
		return nil
	}
	if id != "" {
		ui.Info("%s %s", ui.Dim("backup:"), id)
	}
	if rep, err := RerenderDesk(c.Env, mods); err != nil {
		ui.Warn("desktop render: %v", err)
	} else if len(rep.Written) > 0 {
		ui.Info("  %s %d include file(s) from the desktop state", ui.Dim("rendered"), len(rep.Written))
	}
	ui.Info("%s run 'hyperspace reload' to apply", ui.BadgeOK("done"))
	return nil
}

func cmdSync(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	src, err := c.source()
	if err != nil {
		return err
	}
	if !src.Profile {
		if f, err := os.CreateTemp(c.Env.Root, ".hs-w"); err != nil {
			return fmt.Errorf("repo tree %s is not writable; use a git checkout (--root)", c.Env.Root)
		} else {
			f.Close()
			os.Remove(f.Name())
		}
	}
	ops := c.Env.SyncOps(src, mods)
	for _, op := range ops {
		if !c.Opt.DryRun {
			ui.Info("  %s %s → %s", ui.Acc("sync"), c.Env.Tilde(op.Dst), op.Src)
		}
	}
	if err := c.Env.Sync(ops); err != nil {
		return err
	}
	for _, m := range mods {
		for _, u := range c.Env.Untracked(src, m) {
			ui.Info("  %s %s", ui.Dim("untracked:"), c.Env.Tilde(filepath.Join(c.Env.Target(m), u)))
		}
	}
	if c.Opt.DryRun {
		ui.Info("%s %d file(s) would sync", ui.BadgeOK("dry run"), len(ops))
	} else {
		ui.Info("%s %d file(s)", ui.BadgeOK("synced"), len(ops))
	}
	return nil
}

func cmdBackup(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	snap := c.Env.NewSnapshot("manual backup", c.Get("note"))
	n := 0
	for _, m := range mods {
		base, dst := c.Env.RepoSource().Path(m), c.Env.Target(m)
		for _, rel := range core.ListFiles(base, false) {
			_, d := core.Pair(base, dst, rel)
			if _, err := os.Lstat(d); err != nil {
				continue
			}
			if err := snap.Add(c.Env, d); err != nil {
				return err
			}
			n++
		}
	}
	id, err := snap.Commit()
	if err != nil {
		return err
	}
	if id == "" {
		id = snap.ID()
	}
	ui.Info("%s %s (%d files)", ui.BadgeOK("backup"), id, n)
	return nil
}

func cmdBackups(c *Ctx, _ []string) error {
	snaps := c.Env.Snapshots()
	if c.Opt.JSON {
		if snaps == nil {
			snaps = []core.SnapInfo{}
		}
		return printJSON(snaps)
	}
	rows := [][]string{{"ID", "FILES", "REASON", "PATH"}}
	for _, s := range snaps {
		reason := s.Reason
		if s.Label != "" {
			reason += " — " + s.Label
		}
		rows = append(rows, []string{ui.Bold(s.ID), fmt.Sprintf("%5d", s.Files), reason, ui.Dim(c.Env.Tilde(s.Path))})
	}
	ui.Table(rows)
	return nil
}

func cmdRestore(c *Ctx, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: hyperspace restore <id>  (see 'hyperspace backups')")
	}
	files, err := c.Env.SnapshotFiles(args[0])
	if err != nil {
		return err
	}
	ui.Info("%s %s → %d file(s):", ui.Acc("restore"), args[0], len(files))
	for _, f := range files {
		ui.Info("  %s", c.Env.Tilde(f))
	}
	if err := c.confirm("Proceed?"); err != nil {
		return err
	}
	if _, err := c.Env.Restore(args[0]); err != nil {
		return err
	}
	ui.Info("%s %s", ui.BadgeOK("restored"), args[0])
	return nil
}

func cmdWizard(c *Ctx, _ []string) error {
	r := c.Env.Wizard(c.verifyRepo)
	if c.Opt.JSON {
		printJSON(r)
	} else {
		mark := func(ok bool) string {
			if ok {
				return ui.BadgeOK("ok")
			}
			return ui.BadgeBad("!!")
		}
		sec("HYPRLAND")
		if r.Hyprland.Supported {
			fmt.Printf("  %s %s (Lua config supported)\n", mark(true), r.Hyprland.Version)
		} else {
			v := r.Hyprland.Version
			if v == "" {
				v = "not found"
			}
			fmt.Printf("  %s %s (hyprland.lua needs >= 0.57)\n", mark(false), v)
		}
		if r.Config != nil {
			switch r.Config.State {
			case "ok":
				fmt.Printf("  %s repo config passes Hyprland --verify-config\n", mark(true))
			case "skipped":
				fmt.Printf("  %s config verification skipped (Hyprland not installed)\n", ui.Dim(" -- "))
			default:
				fmt.Printf("  %s repo config fails --verify-config:\n%s\n", mark(false), ui.Red(r.Config.Output))
			}
		}
		sec("PROGRAMS")
		for _, p := range r.Programs {
			fmt.Printf("  %s %s %s\n", mark(p.State == "ok"), ui.Pad(p.Name, 15), ui.Dim(p.Package+" · "+p.UsedBy))
		}
		sec("PATHS REFERENCED BY CONFIGS")
		for _, p := range r.Paths {
			if p.State == "ok" {
				fmt.Printf("  %s %s\n", mark(true), p.Path)
			} else {
				fmt.Printf("  %s %s %s\n", mark(false), p.Path, ui.Red("(missing)"))
			}
		}
		fmt.Println()
		if r.Problems == 0 {
			fmt.Println(ui.BadgeOK("all good"))
		} else {
			fmt.Println(ui.BadgeBad(fmt.Sprintf("%d problem(s)", r.Problems)))
		}
	}
	if r.Problems > 0 {
		return exitCode(1)
	}
	return nil
}

func cmdReload(c *Ctx, args []string) error {
	mods, err := core.SelectModules(args)
	if err != nil {
		return err
	}
	for _, m := range mods {
		msg, err := c.Env.Reload(m)
		if err != nil {
			ui.Warn("%s: %v", m.Name, err)
			continue
		}
		if msg != "" {
			ui.Info("  %s %s", ui.Acc(m.Name), msg)
		}
	}
	return nil
}

// Editor returns the editor command (config, $VISUAL, $EDITOR, nano).
func Editor(o core.Options) []string {
	for _, e := range []string{o.Editor, os.Getenv("VISUAL"), os.Getenv("EDITOR")} {
		if strings.TrimSpace(e) != "" {
			return strings.Fields(e)
		}
	}
	return []string{"nano"}
}

func cmdEdit(c *Ctx, args []string) error {
	path := filepath.Join(c.Env.HyprDir(), "hyprland.lua")
	if len(args) > 0 {
		if m, err := core.GetModule(args[0]); err == nil {
			path = c.Env.Target(m)
			if m.Main != "." && m.Main != "" {
				path = filepath.Join(path, m.Main)
			}
		} else {
			path = c.Env.Expand(args[0])
			if !filepath.IsAbs(path) {
				path = filepath.Join(c.Env.CfgBase, args[0])
			}
		}
	}
	ed := Editor(c.Opt)
	if c.Opt.DryRun {
		core.Would("%s %s", strings.Join(ed, " "), path)
		return nil
	}
	cmd := exec.Command(ed[0], append(ed[1:], path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
