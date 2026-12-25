package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/history"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

func init() {
	register(&Command{Name: "history", Args: "<action>", Short: "Edit history of every tracked config: log, diff, restore", Group: "Profiles & state", Run: cmdHistory,
		Long: "Every change of a tracked config file becomes a version — made by hyperspace, msh or\n" +
			"you in an editor (`history watch`, or `history service enable` to run it in the background).\n" +
			"Tracked by default: every module's live files, ~/.config/hyperspace, ~/.config/msh, ~/.zshrc;\n" +
			"add more with `history track PATH`. Nothing is deleted on its own: the newest history_keep\n" +
			"versions (10) of a file are always kept, older ones become prune candidates after history_days\n" +
			"(30) and go only with `history prune -y`. A notification fires past history_alert_mb (256).\n" +
			"Versions: 1 = newest, 2 = the one before, … or a sha prefix.",
		Subs: []Sub{
			{"list", "[filter]", "Tracked files with history (--json)", ""},
			{"log", "<file>", "Versions of a file, newest first (--json)", "files"},
			{"show", "<file> [ver]", "Print a stored version", "files"},
			{"diff", "<file> [ver] [ver]", "Diff a version against the live file (or two versions)", "files"},
			{"restore", "<file> [ver]", "Put a version back (the current state is kept as a version)", "files"},
			{"snap", "[paths]", "Store changed tracked files now (-m note)", "files"},
			{"watch", "", "Version every change until stopped (foreground)", ""},
			{"service", "enable|disable|status", "Run the watcher as a systemd user service", "none"},
			{"track", "<paths>", "Add files or directories to the tracked roots", "files"},
			{"untrack", "<paths>", "Stop tracking (also default roots)", "files"},
			{"roots", "", "Tracked roots (--json)", ""},
			{"du", "", "Size of the history per file (--json)", ""},
			{"check", "", "Size alert: notify when over history_alert_mb", ""},
			{"prune", "", "List deletable old versions; -y deletes them", ""},
			{"forget", "<file>", "Delete every version of a file (-y)", "files"},
			{"export", "<file.tar.gz> [paths]", "Write the history (of paths) to an archive", "files"},
			{"import", "<file.tar.gz>", "Merge an exported history", "files"},
		}})
}

// historyStore opens the store with the configured rules.
func historyStore(e *core.Env) *history.Store {
	s := history.Open(filepath.Join(e.Data, "history"))
	s.Keep = max(1, e.Opt.HistoryKeep)
	s.MinAge = time.Duration(max(1, e.Opt.HistoryDays)) * 24 * time.Hour
	return s
}

// historyDefaults are the roots tracked without being asked.
func historyDefaults(e *core.Env) []string {
	var out []string
	for _, m := range core.Modules {
		if m.Base == "cfg" || m.Base == "bin" {
			out = append(out, e.Target(m))
		}
	}
	return append(out, e.DeskDir(), filepath.Join(e.CfgBase, "msh"), filepath.Join(e.Home, ".zshrc"))
}

func historyRoots(e *core.Env) []string { return historyStore(e).Tracked(historyDefaults(e)) }

// moduleOf finds the module a live path belongs to (for reload after a restore).
func moduleOf(e *core.Env, path string) (core.Module, bool) {
	for _, m := range core.Modules {
		t := e.Target(m)
		if m.Base != "wall" && (path == t || strings.HasPrefix(path, t+string(os.PathSeparator))) {
			return m, true
		}
	}
	return core.Module{}, false
}

func cmdHistory(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	e := c.Env
	s := historyStore(e)
	path := func(i int) (string, error) {
		if len(args) <= i {
			return "", fmt.Errorf("usage: hyperspace history %s <file>", args[0])
		}
		return history.Clean(e.Expand(args[i])), nil
	}
	arg := func(i int) string {
		if len(args) > i {
			return args[i]
		}
		return ""
	}
	switch args[0] {
	case "list", "ls":
		return historyList(c, s, arg(1))
	case "log":
		p, err := path(1)
		if err != nil {
			return err
		}
		vs, err := s.Versions(p)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			if vs == nil {
				vs = []history.Version{}
			}
			return printJSON(vs)
		}
		if len(vs) == 0 {
			return fmt.Errorf("no history for %s (tracked roots: hyperspace history roots)", e.Tilde(p))
		}
		rows := [][]string{{"#", "VERSION", "WHEN", "SIZE", "SOURCE", "NOTE"}}
		for i, v := range vs {
			id, size := short(v.SHA), history.Human(v.Size)
			if v.Gone {
				id, size = ui.Red("deleted"), "-"
			}
			rows = append(rows, []string{ui.Bold(strconv.Itoa(i + 1)), id, v.Time.Local().Format("2006-01-02 15:04:05") + " " + ui.Dim(agoTime(v.Time)),
				size, v.Source, v.Note})
		}
		ui.Info("%s %s", ui.Acc("history"), e.Tilde(p))
		ui.Table(rows)
		return nil
	case "show", "cat":
		p, err := path(1)
		if err != nil {
			return err
		}
		v, err := s.Resolve(p, arg(2))
		if err != nil {
			return err
		}
		data, err := s.Read(v)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(data)
		return err
	case "diff":
		p, err := path(1)
		if err != nil {
			return err
		}
		return historyDiff(c, s, p, arg(2), arg(3))
	case "restore":
		p, err := path(1)
		if err != nil {
			return err
		}
		v, err := s.Resolve(p, arg(2))
		if err != nil {
			return err
		}
		if v.Gone {
			return fmt.Errorf("that version records the deletion of %s: pick one with content (hyperspace history log %s)", e.Tilde(p), e.Tilde(p))
		}
		ui.Info("%s %s ← %s from %s (%s)", ui.Acc("restore"), e.Tilde(p), short(v.SHA), v.Time.Local().Format("2006-01-02 15:04"), v.Source)
		if c.Opt.DryRun {
			core.Would("write %s (%s)", e.Tilde(p), history.Human(v.Size))
			return nil
		}
		if err := c.confirm("Proceed?"); err != nil {
			return err
		}
		if err := s.Restore(v, c.Get("note")); err != nil {
			return err
		}
		ui.Info("%s %s (the previous state is version 2: hyperspace history restore %s 2)", ui.BadgeOK("restored"), e.Tilde(p), e.Tilde(p))
		if m, ok := moduleOf(e, p); ok && !c.Has("no-reload") && e.Opt.AutoReload {
			if msg, err := e.Reload(m); err != nil {
				ui.Warn("reload %s: %v", m.Name, err)
			} else if msg != "" {
				ui.Info("%s", ui.Dim(msg))
			}
		}
		return nil
	case "snap":
		roots := historyRoots(e)
		if len(args) > 1 {
			roots = nil
			for _, a := range args[1:] {
				roots = append(roots, history.Clean(e.Expand(a)))
			}
		}
		if c.Opt.DryRun {
			core.Would("version %d tracked file(s) that changed", len(s.Files(roots)))
			return nil
		}
		vs, err := s.Snap(roots, "snap", c.Get("note"))
		for _, v := range vs {
			if !c.Opt.Quiet {
				ui.Info("  %s %s", versionWord(v), e.Tilde(v.Path))
			}
		}
		ui.Info("%s %d new version(s), %d file(s) tracked", ui.BadgeOK("snap"), len(vs), len(s.Files(roots)))
		historyAlert(c, s, false)
		return err
	case "watch":
		return historyWatch(c, s)
	case "service":
		return historyService(c, arg(1))
	case "track", "untrack":
		if len(args) < 2 {
			return fmt.Errorf("usage: hyperspace history %s <paths>", args[0])
		}
		var ps []string
		for _, a := range args[1:] {
			p := history.Clean(e.Expand(a))
			if _, err := os.Stat(p); err != nil && args[0] == "track" {
				ui.Warn("%s does not exist yet: tracked anyway", e.Tilde(p))
			}
			ps = append(ps, p)
		}
		if c.Opt.DryRun {
			core.Would("%s %s", args[0], strings.Join(ps, " "))
			return nil
		}
		if err := s.Track(ps, args[0] == "untrack"); err != nil {
			return err
		}
		ui.Info("%s %d root(s); now tracking %d", ui.BadgeOK(args[0]), len(ps), len(historyRoots(e)))
		if args[0] == "track" {
			vs, _ := s.Snap(ps, "snap", "track")
			ui.Info("  %d first version(s) stored", len(vs))
		}
		return nil
	case "roots":
		roots := historyRoots(e)
		if c.Opt.JSON {
			return printJSON(roots)
		}
		for _, r := range roots {
			mark := ui.Dim("missing")
			if fi, err := os.Stat(r); err == nil {
				mark = "file"
				if fi.IsDir() {
					mark = fmt.Sprintf("dir, %d file(s)", len(s.Files([]string{r})))
				}
			}
			fmt.Printf("%s  %s\n", ui.Pad(e.Tilde(r), 44), ui.Dim(mark))
		}
		return nil
	case "du":
		return historyDu(c, s)
	case "check":
		historyAlert(c, s, true)
		return nil
	case "prune":
		cs, err := s.Candidates()
		if err != nil {
			return err
		}
		if len(cs) == 0 {
			ui.Info("nothing to prune: every file keeps its newest %d versions, and nothing younger than %d days goes", s.Keep, int(s.MinAge.Hours()/24))
			return nil
		}
		per := map[string]int{}
		for _, v := range cs {
			per[v.Path]++
		}
		rows := [][]string{{"FILE", "OLD VERSIONS"}}
		for p, n := range per {
			rows = append(rows, []string{e.Tilde(p), strconv.Itoa(n)})
		}
		ui.Info("%s %d version(s) of %d file(s) are older than %d days and beyond the newest %d:", ui.Acc("prune"), len(cs), len(per), int(s.MinAge.Hours()/24), s.Keep)
		ui.Table(rows)
		if !c.Opt.Yes || c.Opt.DryRun {
			ui.Info("%s", ui.Dim("nothing deleted: hyperspace history prune -y deletes them"))
			return nil
		}
		freed, err := s.Delete(cs)
		if err != nil {
			return err
		}
		ui.Info("%s %d version(s), %s freed", ui.BadgeOK("pruned"), len(cs), history.Human(freed))
		return nil
	case "forget":
		p, err := path(1)
		if err != nil {
			return err
		}
		vs, err := s.Versions(p)
		if err != nil {
			return err
		}
		if len(vs) == 0 {
			return fmt.Errorf("no history for %s", e.Tilde(p))
		}
		ui.Info("%s %d version(s) of %s", ui.RedBold("forget"), len(vs), e.Tilde(p))
		if !c.Opt.Yes || c.Opt.DryRun {
			ui.Info("%s", ui.Dim("nothing deleted: add -y to delete them for good"))
			return nil
		}
		freed, err := s.Delete(vs)
		if err != nil {
			return err
		}
		ui.Info("%s %s freed", ui.BadgeOK("forgotten"), history.Human(freed))
		return nil
	case "export":
		if len(args) < 2 {
			return errors.New("usage: hyperspace history export <file.tar.gz> [paths]")
		}
		out := e.Expand(args[1])
		var ps []string
		for _, a := range args[2:] {
			ps = append(ps, history.Clean(e.Expand(a)))
		}
		if c.Opt.DryRun {
			core.Would("write %s", out)
			return nil
		}
		f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		n, err := s.Export(f, ps)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(out)
			return err
		}
		ui.Info("%s %d version(s) → %s", ui.BadgeOK("export"), n, e.Tilde(out))
		return nil
	case "import":
		if len(args) < 2 {
			return errors.New("usage: hyperspace history import <file.tar.gz>")
		}
		f, err := os.Open(e.Expand(args[1]))
		if err != nil {
			return err
		}
		defer f.Close()
		if c.Opt.DryRun {
			core.Would("merge %s", args[1])
			return nil
		}
		n, err := s.Import(f)
		if err != nil {
			return err
		}
		ui.Info("%s %d new version(s)", ui.BadgeOK("import"), n)
		return nil
	}
	return fmt.Errorf("unknown history action %q (hyperspace help history)", args[0])
}

func short(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}

func versionWord(v history.Version) string {
	if v.Gone {
		return ui.Red("deleted")
	}
	return ui.AccPlain(short(v.SHA))
}

func historyList(c *Ctx, s *history.Store, filter string) error {
	e := c.Env
	total, us, err := s.Usage()
	if err != nil {
		return err
	}
	var sel []history.PathUsage
	for _, u := range us {
		if filter == "" || strings.Contains(u.Path, filter) {
			sel = append(sel, u)
		}
	}
	if c.Opt.JSON {
		if sel == nil {
			sel = []history.PathUsage{}
		}
		return printJSON(sel)
	}
	if len(sel) == 0 {
		ui.Info("no history yet — 'hyperspace history snap' stores the tracked files now, 'hyperspace history service enable' keeps watching")
		return nil
	}
	// most recently changed first
	for i := 1; i < len(sel); i++ {
		for j := i; j > 0 && sel[j].Last.After(sel[j-1].Last); j-- {
			sel[j], sel[j-1] = sel[j-1], sel[j]
		}
	}
	rows := [][]string{{"FILE", "VERSIONS", "CHANGED", "STORED"}}
	for _, u := range sel {
		name := e.Tilde(u.Path)
		if u.Gone {
			name += ui.Red(" (deleted)")
		}
		rows = append(rows, []string{name, fmt.Sprintf("%8d", u.Versions), agoTime(u.Last), history.Human(u.Bytes)})
	}
	ui.Table(rows)
	ui.Info("%s", ui.Dim(fmt.Sprintf("%d file(s), %s on disk in %s", len(sel), history.Human(total), e.Tilde(s.Dir))))
	return nil
}

func historyDiff(c *Ctx, s *history.Store, p, a, b string) error {
	e := c.Env
	tmp, err := os.MkdirTemp("", "hyperspace-history-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	dump := func(ref, name string) (string, string, error) {
		v, err := s.Resolve(p, ref)
		if err != nil {
			return "", "", err
		}
		f := filepath.Join(tmp, name)
		data := []byte{}
		if !v.Gone {
			if data, err = s.Read(v); err != nil {
				return "", "", err
			}
		}
		label := fmt.Sprintf("%s@%s (%s)", e.Tilde(p), short(v.SHA), v.Time.Local().Format("2006-01-02 15:04"))
		return f, label, os.WriteFile(f, data, 0o600)
	}
	if a == "" {
		a = "1"
	}
	fa, la, err := dump(a, "a")
	if err != nil {
		return err
	}
	fb, lb := p, e.Tilde(p)+" (live)"
	if b != "" {
		if fb, lb, err = dump(b, "b"); err != nil {
			return err
		}
	} else if _, err := os.Stat(p); err != nil {
		fb, lb = os.DevNull, e.Tilde(p)+" (deleted)"
	}
	d := core.Diff(fa, fb, la, lb, ui.Color)
	if d == "" {
		ui.Info("%s", ui.Dim("no difference"))
		return nil
	}
	fmt.Print(d)
	return nil
}

func historyDu(c *Ctx, s *history.Store) error {
	total, us, err := s.Usage()
	if err != nil {
		return err
	}
	if c.Opt.JSON {
		if us == nil {
			us = []history.PathUsage{}
		}
		return printJSON(map[string]any{"total": total, "dir": s.Dir, "alert_mb": c.Env.Opt.HistoryAlertMB, "files": us})
	}
	rows := [][]string{{"STORED", "VERSIONS", "FILE"}}
	for i, u := range us {
		if i == 25 {
			rows = append(rows, []string{"", "", ui.Dim(fmt.Sprintf("… %d more (--json)", len(us)-25))})
			break
		}
		rows = append(rows, []string{fmt.Sprintf("%10s", history.Human(u.Bytes)), fmt.Sprintf("%8d", u.Versions), c.Env.Tilde(u.Path)})
	}
	ui.Table(rows)
	ui.Info("%s %s in %s (alert at %d MiB)", ui.Acc("total"), history.Human(total), c.Env.Tilde(s.Dir), c.Env.Opt.HistoryAlertMB)
	return nil
}

// historyAlert notifies (once a day at most, unless forced) when the store is over the limit.
func historyAlert(c *Ctx, s *history.Store, force bool) {
	e := c.Env
	total, us, err := s.Usage()
	if err != nil {
		ui.Warn("history size: %v", err)
		return
	}
	limit := int64(max(1, e.Opt.HistoryAlertMB)) << 20
	if total <= limit {
		if force {
			ui.Info("%s %s of %d MiB", ui.BadgeOK("ok"), history.Human(total), e.Opt.HistoryAlertMB)
		}
		return
	}
	stamp := filepath.Join(e.State, "history-alert")
	if !force {
		if fi, err := os.Stat(stamp); err == nil && time.Since(fi.ModTime()) < 24*time.Hour {
			return
		}
	}
	var top []string
	for i, u := range us {
		if i == 3 {
			break
		}
		top = append(top, fmt.Sprintf("%s %s (%d versions)", history.Human(u.Bytes), e.Tilde(u.Path), u.Versions))
	}
	msg := fmt.Sprintf("%s in %s (limit %d MiB). Biggest: %s. Review: hyperspace history du · hyperspace history prune",
		history.Human(total), e.Tilde(s.Dir), e.Opt.HistoryAlertMB, strings.Join(top, "; "))
	ui.Warn("history is big: %s", msg)
	if !e.Sandbox {
		if p, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command(p, "-a", "hyperspace", "-u", "normal", "hyperspace history is big", msg).Run()
		}
		_ = os.MkdirAll(e.State, 0o755)
		_ = os.WriteFile(stamp, []byte(time.Now().Format(time.RFC3339)+"\n"), 0o644)
	}
}

func historyWatch(c *Ctx, s *history.Store) error {
	e := c.Env
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := func(format string, a ...any) {
		if !c.Opt.Quiet {
			fmt.Printf("%s %s\n", ui.Dim(time.Now().Format("15:04:05")), fmt.Sprintf(format, a...))
		}
	}
	return s.Watch(ctx, history.WatchOpts{
		Roots: func() []string { return historyRoots(e) },
		Ready: func(n int) {
			log("%s watching %d director(ies) of %d root(s)", ui.Acc("history"), n, len(historyRoots(e)))
		},
		OnVersion: func(v history.Version) {
			log("%-8s %s %s", v.Source, versionWord(v), e.Tilde(v.Path))
		},
		OnError: func(err error) { fmt.Fprintf(os.Stderr, "hyperspace history: %v\n", err) },
		OnRescan: func(int) {
			historyAlert(c, s, false)
		},
	})
}

const serviceName = "hyperspace-history.service"

func historyService(c *Ctx, action string) error {
	e := c.Env
	if e.Sandbox {
		return errors.New("history service: not in a --home sandbox")
	}
	unit := filepath.Join(e.CfgBase, "systemd", "user", serviceName)
	sysctl := func(args ...string) (string, error) {
		out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	switch action {
	case "", "status":
		active, _ := sysctl("is-active", serviceName)
		enabled, _ := sysctl("is-enabled", serviceName)
		if c.Opt.JSON {
			return printJSON(map[string]string{"unit": unit, "active": active, "enabled": enabled})
		}
		ui.Info("%s %s: %s, %s (%s)", ui.Acc("history"), serviceName, active, enabled, e.Tilde(unit))
		if active != "active" {
			ui.Info("%s", ui.Dim("start it: hyperspace history service enable"))
		}
		return nil
	case "enable", "install":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		body := fmt.Sprintf(`[Unit]
Description=hyperspace history: version every edit of tracked configs
Documentation=man:hyperspace(1)
After=default.target

[Service]
ExecStart=%s history watch --quiet
Restart=on-failure
RestartSec=10
Nice=10
IOSchedulingClass=idle

[Install]
WantedBy=default.target
`, exe)
		if c.Opt.DryRun {
			core.Would("write %s and enable it", e.Tilde(unit))
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(unit, []byte(body), 0o644); err != nil {
			return err
		}
		if out, err := sysctl("daemon-reload"); err != nil {
			return fmt.Errorf("systemctl --user daemon-reload: %v %s", err, out)
		}
		if out, err := sysctl("enable", "--now", serviceName); err != nil {
			return fmt.Errorf("systemctl --user enable --now %s: %v %s", serviceName, err, out)
		}
		if out, err := sysctl("restart", serviceName); err != nil { // pick up a new binary path
			return fmt.Errorf("restart: %v %s", err, out)
		}
		ui.Info("%s %s running (%s)", ui.BadgeOK("enabled"), serviceName, e.Tilde(unit))
		return nil
	case "disable", "uninstall":
		if c.Opt.DryRun {
			core.Would("disable --now %s", serviceName)
			return nil
		}
		if out, err := sysctl("disable", "--now", serviceName); err != nil && !strings.Contains(out, "not loaded") && !strings.Contains(out, "does not exist") {
			return fmt.Errorf("systemctl --user disable --now: %v %s", err, out)
		}
		if action == "uninstall" {
			_ = os.Remove(unit)
			_, _ = sysctl("daemon-reload")
		}
		ui.Info("%s %s", ui.BadgeOK("disabled"), serviceName)
		return nil
	}
	return fmt.Errorf("usage: hyperspace history service enable|disable|status|uninstall")
}
