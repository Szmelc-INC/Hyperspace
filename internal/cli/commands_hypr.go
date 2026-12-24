package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

func init() {
	register(
		&Command{Name: "bind", Args: "<action>", Short: "Key bindings: list, add, set, rm, toggle, run, move", Group: "Hyprland", Run: cmdBind, FreeArgs: true,
			Long: "Keys use Hyprland syntax with variables: \"$mainMod + SHIFT + Q\". Dispatchers are\n" +
				"hl.dsp functions (exec_cmd, window.close, focus, window.move …; see 'bind dispatchers').\n" +
				"ARG is text, a number or a Lua table: kitty, 3, '{ workspace = 2 }'.\n" +
				"-d sets the description, -o the options (locked,repeating,release,mouse …).\n" +
				"A key may also be given as #N (position in 'bind list').\n" +
				"Quote a command with flags as one argument: exec_cmd 'grep -n foo' (an unquoted -n would\n" +
				"be read as --dry-run).\n" +
				"Changes are checked with Hyprland --verify-config and Hyprland is reloaded.",
			Subs: []Sub{
				{"list", "", "List binds (--json)", ""},
				{"show", "<keys>", "Show one bind with its dispatcher call", "binds"},
				{"add", "<keys> <dispatcher> [arg]", "Add a bind", "none"},
				{"set", "<keys> field=value…", "Change fields (keys, dsp, arg, opts, desc)", "binds"},
				{"rm", "<keys>", "Remove a bind", "binds"},
				{"toggle", "<keys>", "Switch a bind on/off (skip = true)", "binds"},
				{"run", "<keys>", "Run the bind's dispatcher now (hyprctl dispatch)", "binds"},
				{"move", "<keys> up|down", "Reorder", "binds"},
				{"conflicts", "", "Keys bound more than once", ""},
				{"dispatchers", "", "List hl.dsp dispatchers", ""},
			}},
		&Command{Name: "set", Args: "<option> <value>", Short: "Set a Hyprland option (general.gaps_in 4)", Group: "Hyprland", Comp: "options", Run: cmdSet, FreeArgs: true,
			Long: "Values: numbers, true/false, text, or Lua literals: '{ colors = { \"rgba(33ccffee)\" }, angle = 45 }'.\n'hyperspace options' lists every key Hyprland knows."},
		&Command{Name: "get", Args: "[option]", Short: "Show option values (all when no option)", Group: "Hyprland", Comp: "options", Run: cmdGet},
		&Command{Name: "unset", Args: "<option>", Short: "Remove an option (back to Hyprland's default)", Group: "Hyprland", Comp: "options", Run: cmdUnset},
		&Command{Name: "options", Args: "[filter]", Short: "List every hl.config option with its type and value", Group: "Hyprland", Run: cmdOptions,
			Long: "Read from Hyprland's API stubs (/usr/share/hypr/stubs/hl.meta.lua). Supports --json."},
		&Command{Name: "hypr", Args: "<action>", Short: "Monitors, env, vars, autostart, rules, curves, animations, devices …", Group: "Hyprland", Run: cmdHypr, FreeArgs: true,
			Long: "Generic editor for the data files in ~/.config/hypr/hyperspace/. Collections:\n" +
				"  " + strings.Join(collectionNames(), ", ") + "\n" +
				"Entries are addressed by their key (name, output, leaf, keys …) or #N.\n" +
				"field=value sets a field; field= removes it. Values follow 'set' rules.\n" +
				"--profile NAME edits a profile, --repo the repo tree, default is live.",
			Subs: []Sub{
				{"list", "[collection]", "Collections with counts, or the entries of one (--json)", "collections"},
				{"show", "<collection> <key>", "Show one entry", "collections"},
				{"add", "<collection> field=value…", "Add an entry", "collections"},
				{"set", "<collection> <key> field=value…", "Change fields of an entry", "collections"},
				{"rm", "<collection> <key>", "Remove an entry", "collections"},
				{"toggle", "<collection> <key>", "Switch an entry on/off", "collections"},
				{"move", "<collection> <key> up|down", "Reorder an entry", "collections"},
				{"verify", "", "Run Hyprland --verify-config on the config", ""},
				{"fmt", "", "Rewrite the data files in canonical form", ""},
				{"files", "", "Show where the data files are", ""},
				{"upgrade", "", "Update loader.lua to this version of hyperspace", ""},
				{"cat", "<file>", "Print a data file as hyperspace would write it", "none"},
			}},
	)
}

// HyprCtx says which hypr dir commands edit.
type HyprCtx struct {
	Dir, Label, Profile string
	Live                bool
}

func (c *Ctx) hyprCtx() (HyprCtx, error) {
	if p := c.Get("profile"); p != "" {
		src, err := c.Env.ProfileSource(p)
		if err != nil {
			return HyprCtx{}, err
		}
		m, _ := core.GetModule("hypr")
		return HyprCtx{Dir: src.Path(m), Label: "profile " + p, Profile: p}, nil
	}
	if c.Has("repo") {
		return HyprCtx{Dir: filepath.Join(c.Env.Root, "config", "hypr"), Label: "repo"}, nil
	}
	return HyprCtx{Dir: c.Env.HyprDir(), Label: "live", Live: true}, nil
}

func (c *Ctx) loadHypr() (*hypr.Config, HyprCtx, error) {
	h, err := c.hyprCtx()
	if err != nil {
		return nil, h, err
	}
	cfg, err := hypr.Load(h.Dir)
	return cfg, h, err
}

// CommitHypr snapshots (live), verifies, writes, then reloads Hyprland or
// touches the profile. Shared by the CLI and the TUI.
func CommitHypr(env *core.Env, cfg *hypr.Config, h HyprCtx, snap *core.Snapshot) (hypr.SaveResult, error) {
	files := cfg.Dirty()
	if len(files) == 0 {
		return hypr.SaveResult{}, nil
	}
	if env.Opt.DryRun {
		for _, f := range files {
			core.Would("write %s", env.Tilde(filepath.Join(cfg.DataDir(), f)))
		}
		return hypr.SaveResult{Files: files}, nil
	}
	if h.Live && env.Opt.Backup && snap != nil {
		for _, f := range files {
			if err := snap.Add(env, filepath.Join(cfg.DataDir(), f)); err != nil {
				return hypr.SaveResult{}, err
			}
		}
	}
	res, err := cfg.Save(env.Opt.Verify)
	if err != nil {
		return res, err
	}
	if snap != nil {
		snap.Commit()
	}
	if h.Live && env.Opt.AutoReload && !env.Sandbox {
		hypr.Reload()
	}
	if h.Profile != "" {
		env.TouchProfile(h.Profile)
	}
	return res, nil
}

func (c *Ctx) saveHypr(cfg *hypr.Config, h HyprCtx, what string) error {
	snap := c.Env.NewSnapshot("hypr: "+what, "")
	res, err := CommitHypr(c.Env, cfg, h, snap)
	if err != nil {
		return err
	}
	if c.Opt.DryRun || len(res.Files) == 0 {
		return nil
	}
	extra := ""
	if res.Verified {
		extra = " · verified by Hyprland"
	}
	if h.Live && c.Opt.AutoReload && !c.Env.Sandbox && hypr.Running() {
		extra += " · reloaded"
	}
	ui.Info("%s %s (%s: %s%s)", ui.BadgeOK("saved"), what, h.Label, strings.Join(res.Files, ", "), extra)
	return nil
}

// ── binds ─────────────────────────────────────────────────────────────────

func bindsCol() *hypr.Collection { c, _ := hypr.GetCollection("binds"); return c }

// BindSummary is "dispatcher arg" for display.
func BindSummary(b *L.Tab) string {
	s := b.Get("dsp").Text()
	if a := b.Get("args"); a != nil {
		s += " " + L.Inline(a)
	} else if a := b.Get("arg"); a != nil {
		s += " " + a.Text()
	}
	return s
}

func optsFromFlag(s string) (*L.Value, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if strings.HasPrefix(s, "{") {
		return L.ParseValue(s)
	}
	t := L.NewTab()
	for _, o := range strings.Split(s, ",") {
		o = strings.TrimSpace(o)
		if !L.IsIdent(o) {
			return nil, fmt.Errorf("invalid bind option %q", o)
		}
		t.T.Set(o, L.Boolean(true))
	}
	return t, nil
}

func argValue(dsp, s string) (*L.Value, error) {
	if dsp == "exec_cmd" || dsp == "exec_raw" {
		t := strings.TrimSpace(s)
		if strings.HasPrefix(t, "{") {
			return nil, fmt.Errorf("exec_cmd takes a command string")
		}
		return L.Str(s), nil
	}
	return hypr.ParseInput(s, "")
}

func checkDispatcher(d string) error {
	if !hypr.KnownDispatcher(d) {
		return fmt.Errorf("unknown dispatcher '%s' (see 'hyperspace bind dispatchers')", d)
	}
	return nil
}

func cmdBind(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	if args[0] == "dispatchers" {
		for _, d := range hypr.Dispatchers() {
			fmt.Println(d)
		}
		return nil
	}
	cfg, h, err := c.loadHypr()
	if err != nil {
		return err
	}
	col := bindsCol()
	vars := cfg.Vars()
	switch args[0] {
	case "list", "ls":
		ents := cfg.Entries(col)
		conf := cfg.Conflicts()
		if c.Opt.JSON {
			type jb struct {
				N        int    `json:"n"`
				Keys     string `json:"keys"`
				Expanded string `json:"expanded"`
				Dsp      string `json:"dispatcher"`
				Arg      string `json:"arg,omitempty"`
				Opts     string `json:"opts,omitempty"`
				Desc     string `json:"desc,omitempty"`
				Active   bool   `json:"active"`
				Conflict bool   `json:"conflict"`
				Call     string `json:"call"`
			}
			out := []jb{}
			for i, b := range ents {
				j := jb{N: i + 1, Keys: b.Get("keys").Text(), Expanded: hypr.Expand(b.Get("keys").Text(), vars), Dsp: b.Get("dsp").Text(),
					Desc: b.Get("desc").Text(), Active: hypr.Active(b), Conflict: len(conf[i]) > 0, Call: hypr.DispatchExpr(b, vars)}
				if a := b.Get("arg"); a != nil {
					j.Arg = L.Inline(a)
				}
				if o := b.Get("opts"); o != nil {
					j.Opts = L.Inline(o)
				}
				out = append(out, j)
			}
			return printJSON(out)
		}
		rows := [][]string{{"#", "KEYS", "ACTION", "DESCRIPTION", ""}}
		for i, b := range ents {
			state := ""
			if !hypr.Active(b) {
				state = ui.Muted("off")
			}
			if len(conf[i]) > 0 {
				state = ui.BadgeBad("conflict")
			}
			flags := ""
			if o := b.Get("opts"); o != nil && o.Kind == L.Table {
				flags = ui.Muted(" [" + strings.Join(o.T.Keys(), ",") + "]")
			}
			rows = append(rows, []string{ui.Muted(fmt.Sprint(i + 1)), ui.Bold(b.Get("keys").Text()), truncate(BindSummary(b), 60) + flags, ui.Dim(b.Get("desc").Text()), state})
		}
		ui.Table(rows)
		return nil
	case "conflicts":
		conf := cfg.Conflicts()
		ents := cfg.Entries(col)
		if len(conf) == 0 {
			ui.Info("%s", ui.BadgeOK("no conflicts"))
			return nil
		}
		for i, b := range ents {
			if len(conf[i]) > 0 {
				fmt.Printf("  #%-3d %s  %s\n", i+1, ui.Bold(b.Get("keys").Text()), BindSummary(b))
			}
		}
		return exitCode(1)
	case "dispatchers":
		return nil
	case "add":
		if err := needArgs(args, 3, "bind add <keys> <dispatcher> [arg]"); err != nil {
			return err
		}
		if err := checkDispatcher(args[2]); err != nil {
			return err
		}
		b := &L.Tab{}
		b.Set("keys", L.Str(args[1]))
		b.Set("dsp", L.Str(args[2]))
		if len(args) > 3 {
			v, err := argValue(args[2], strings.Join(args[3:], " "))
			if err != nil {
				return err
			}
			b.Set("arg", v)
		}
		if o, err := optsFromFlag(c.Get("opts")); err != nil {
			return err
		} else if o != nil {
			b.Set("opts", o)
		}
		if d := c.Get("desc"); d != "" {
			b.Set("desc", L.Str(d))
		}
		if err := cfg.Put(col, -1, b); err != nil {
			return err
		}
		if conf := cfg.Conflicts()[len(cfg.Entries(col))-1]; len(conf) > 0 {
			ui.Warn("%s is already bound (#%d) — both will fire", args[1], conf[0]+1)
		}
		return c.saveHypr(cfg, h, "bind "+args[1])
	}
	if err := needArgs(args, 2, "bind "+args[0]+" <keys>"); err != nil {
		return err
	}
	idx, b, err := cfg.Lookup(col, args[1])
	if err != nil {
		return err
	}
	switch args[0] {
	case "show":
		if c.Opt.JSON {
			return printJSON(map[string]any{"n": idx + 1, "entry": L.Inline(&L.Value{Kind: L.Table, T: b}), "call": hypr.DispatchExpr(b, vars)})
		}
		fmt.Printf("%s %s\n", ui.Acc(fmt.Sprintf("#%d", idx+1)), ui.Bold(b.Get("keys").Text()))
		fmt.Printf("  %s %s\n", ui.Dim("keys    "), hypr.Expand(b.Get("keys").Text(), vars))
		fmt.Printf("  %s %s\n", ui.Dim("call    "), hypr.DispatchExpr(b, vars))
		if o := b.Get("opts"); o != nil {
			fmt.Printf("  %s %s\n", ui.Dim("options "), L.Inline(o))
		}
		if d := b.Get("desc"); d != nil {
			fmt.Printf("  %s %s\n", ui.Dim("desc    "), d.Text())
		}
		fmt.Printf("  %s %v\n", ui.Dim("active  "), hypr.Active(b))
		return nil
	case "rm", "remove", "delete":
		if err := cfg.Remove(col, idx); err != nil {
			return err
		}
		return c.saveHypr(cfg, h, "removed bind "+b.Get("keys").Text())
	case "toggle":
		on, err := cfg.Toggle(col, idx)
		if err != nil {
			return err
		}
		return c.saveHypr(cfg, h, fmt.Sprintf("bind %s %s", b.Get("keys").Text(), onWord(on)))
	case "move":
		if err := needArgs(args, 3, "bind move <keys> up|down"); err != nil {
			return err
		}
		d := map[string]int{"up": -1, "down": 1}[args[2]]
		if d == 0 {
			return fmt.Errorf("direction must be up or down")
		}
		cfg.Move(col, idx, d)
		return c.saveHypr(cfg, h, "moved bind "+b.Get("keys").Text())
	case "run":
		expr := hypr.DispatchExpr(b, vars)
		if c.Opt.DryRun || c.Env.Sandbox {
			core.Would("hyprctl dispatch %s", expr)
			return nil
		}
		if _, err := hypr.Dispatch(expr); err != nil {
			return err
		}
		ui.Info("%s %s", ui.BadgeOK("ran"), expr)
		return nil
	case "set":
		nb := b
		if err := applyFields(col, nb, args[2:]); err != nil {
			return err
		}
		if err := checkDispatcher(nb.Get("dsp").Text()); err != nil {
			return err
		}
		if d := c.Get("desc"); d != "" {
			nb.Set("desc", L.Str(d))
		}
		if o, err := optsFromFlag(c.Get("opts")); err != nil {
			return err
		} else if o != nil {
			nb.Set("opts", o)
		}
		if err := cfg.Put(col, idx, nb); err != nil {
			return err
		}
		return c.saveHypr(cfg, h, "bind "+nb.Get("keys").Text())
	}
	return fmt.Errorf("unknown action 'bind %s' (see 'hyperspace help bind')", args[0])
}

func onWord(on bool) string {
	if on {
		return "enabled"
	}
	return "disabled"
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// applyFields sets field=value pairs on an entry ("field=" deletes).
func applyFields(col *hypr.Collection, e *L.Tab, pairs []string) error {
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		k = strings.TrimSpace(k)
		if !ok || !L.IsIdent(k) {
			return fmt.Errorf("expected field=value, got %q", p)
		}
		if strings.TrimSpace(v) == "" {
			e.Delete(k)
			continue
		}
		kind := hypr.FLua
		for _, f := range col.Fields {
			if f.Key == k {
				kind = f.Kind
			}
		}
		if col.ID == "binds" && k == "arg" {
			val, err := argValue(e.Get("dsp").Text(), v)
			if err != nil {
				return err
			}
			e.Set(k, val)
			continue
		}
		if kind == hypr.FText {
			e.Set(k, L.Str(v))
			continue
		}
		val, err := hypr.ParseInput(v, "")
		if err != nil {
			return fmt.Errorf("%s: %v", k, err)
		}
		e.Set(k, val)
	}
	return nil
}

// ── settings ──────────────────────────────────────────────────────────────

func cmdSet(c *Ctx, args []string) error {
	if err := needArgs(args, 2, "set <option> <value>"); err != nil {
		return err
	}
	cfg, h, err := c.loadHypr()
	if err != nil {
		return err
	}
	opt, known := hypr.FindOption(args[0])
	if !known && len(hypr.Options()) > 0 {
		ui.Warn("%s is not in Hyprland's option list — the config check will tell", args[0])
	}
	v, err := hypr.ParseInput(strings.Join(args[1:], " "), opt.Type)
	if err != nil {
		return err
	}
	if err := cfg.SetSetting(args[0], v); err != nil {
		return err
	}
	return c.saveHypr(cfg, h, args[0]+" = "+L.Inline(v))
}

func cmdGet(c *Ctx, args []string) error {
	cfg, _, err := c.loadHypr()
	if err != nil {
		return err
	}
	if len(args) > 0 {
		v := cfg.GetSetting(args[0])
		if v == nil {
			return fmt.Errorf("%s is not set (Hyprland default applies)", args[0])
		}
		if c.Opt.JSON {
			return printJSON(map[string]string{"option": args[0], "value": L.Inline(v)})
		}
		fmt.Println(L.Inline(v))
		return nil
	}
	set := cfg.Settings()
	if c.Opt.JSON {
		out := map[string]string{}
		for _, s := range set {
			out[s.Path] = L.Inline(s.Value)
		}
		return printJSON(out)
	}
	rows := [][]string{{"OPTION", "VALUE"}}
	for _, s := range set {
		rows = append(rows, []string{ui.Bold(s.Path), L.Inline(s.Value)})
	}
	ui.Table(rows)
	return nil
}

func cmdUnset(c *Ctx, args []string) error {
	if err := needArgs(args, 1, "unset <option>"); err != nil {
		return err
	}
	cfg, h, err := c.loadHypr()
	if err != nil {
		return err
	}
	if err := cfg.UnsetSetting(args[0]); err != nil {
		return err
	}
	return c.saveHypr(cfg, h, "unset "+args[0])
}

func cmdOptions(c *Ctx, args []string) error {
	opts := hypr.Options()
	if len(opts) == 0 {
		return fmt.Errorf("no option list: %s not found (is Hyprland >= 0.57 installed?)", hypr.StubsPath)
	}
	var cfg *hypr.Config
	if cc, _, err := c.loadHypr(); err == nil {
		cfg = cc
	}
	filter := ""
	if len(args) > 0 {
		filter = strings.ToLower(args[0])
	}
	type jo struct {
		Option string `json:"option"`
		Type   string `json:"type"`
		Value  string `json:"value,omitempty"`
		Desc   string `json:"description,omitempty"`
	}
	var out []jo
	for _, o := range opts {
		if filter != "" && !strings.Contains(strings.ToLower(o.Path+" "+o.Desc), filter) {
			continue
		}
		j := jo{Option: o.Path, Type: o.Type, Desc: o.Desc}
		if cfg != nil {
			if v := cfg.GetSetting(o.Path); v != nil {
				j.Value = L.Inline(v)
			}
		}
		out = append(out, j)
	}
	if c.Opt.JSON {
		return printJSON(out)
	}
	rows := [][]string{{"OPTION", "TYPE", "VALUE", "DESCRIPTION"}}
	for _, j := range out {
		v := j.Value
		if v != "" {
			v = ui.AccPlain(v)
		}
		rows = append(rows, []string{j.Option, ui.Muted(truncate(j.Type, 28)), v, ui.Dim(j.Desc)})
	}
	ui.Table(rows)
	return nil
}

// ── generic collections ───────────────────────────────────────────────────

// EntrySummary is the non-key fields of an entry, inline.
func EntrySummary(col *hypr.Collection, e *L.Tab) string {
	if col.ID == "binds" {
		return BindSummary(e)
	}
	var parts []string
	for _, f := range e.Fields {
		skip := f.Key == "desc" || f.Key == "skip" || f.Key == ""
		for _, k := range col.Key {
			skip = skip || f.Key == k
		}
		if !skip {
			parts = append(parts, f.Key+"="+f.Val.Text())
		}
	}
	return strings.Join(parts, "  ")
}

func cmdHypr(c *Ctx, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "files":
		h, err := c.hyprCtx()
		if err != nil {
			return err
		}
		fmt.Printf("%s %s (%s)\n", ui.Acc("hypr dir"), c.Env.Tilde(h.Dir), h.Label)
		for _, f := range append([]string{"../hyprland.lua", "loader.lua"}, append(hypr.DataFiles, "../user.lua")...) {
			p := filepath.Join(h.Dir, "hyperspace", f)
			st := ui.BadgeOK("ok")
			if _, err := os.Stat(p); err != nil {
				st = ui.Muted("absent")
			}
			fmt.Printf("  %s %s\n", st, c.Env.Tilde(filepath.Clean(p)))
		}
		return nil
	case "upgrade":
		h, err := c.hyprCtx()
		if err != nil {
			return err
		}
		if hypr.LoaderCurrent(h.Dir) {
			ui.Info("%s loader.lua is current", ui.BadgeOK("ok"))
			return nil
		}
		if c.Opt.DryRun {
			core.Would("write %s", filepath.Join(h.Dir, "hyperspace", "loader.lua"))
			return nil
		}
		if err := hypr.WriteLoader(h.Dir); err != nil {
			return err
		}
		ui.Info("%s loader.lua updated in %s", ui.BadgeOK("upgraded"), c.Env.Tilde(h.Dir))
		return nil
	}
	cfg, h, err := c.loadHypr()
	if err != nil {
		return err
	}
	for f, e := range cfg.Errs {
		ui.Warn("%s: %v", f, e)
	}
	switch args[0] {
	case "verify":
		v := hypr.Verify(h.Dir, nil)
		switch {
		case !v.Ran:
			ui.Info("%s Hyprland is not installed here", ui.Muted("skipped"))
		case v.OK:
			ui.Info("%s %s config passes Hyprland --verify-config", ui.BadgeOK("ok"), h.Label)
		default:
			fmt.Println(ui.BadgeBad("config error"))
			fmt.Println(v.Output)
			return exitCode(1)
		}
		return nil
	case "fmt":
		changed := cfg.Format()
		if len(changed) == 0 {
			ui.Info("%s data files are canonical", ui.BadgeOK("ok"))
			return nil
		}
		return c.saveHypr(cfg, h, "formatted "+strings.Join(changed, ", "))
	case "cat":
		if err := needArgs(args, 2, "hypr cat <file>"); err != nil {
			return err
		}
		f := strings.TrimSuffix(args[1], ".lua") + ".lua"
		if cfg.Root(f) == nil {
			return fmt.Errorf("unknown data file %s (%s)", f, strings.Join(hypr.DataFiles, ", "))
		}
		fmt.Print(cfg.Render(f))
		return nil
	case "list", "ls":
		if len(args) == 1 {
			rows := [][]string{{"COLLECTION", "ENTRIES", "FILE", "WHAT"}}
			type jc struct {
				ID      string `json:"collection"`
				Entries int    `json:"entries"`
				File    string `json:"file"`
			}
			var js []jc
			for _, col := range hypr.Collections {
				n := len(cfg.Entries(col))
				js = append(js, jc{col.ID, n, col.File})
				rows = append(rows, []string{ui.Bold(col.ID), fmt.Sprintf("%5d", n), col.File, ui.Dim(truncate(col.Help, 70))})
			}
			rows = append(rows, []string{ui.Bold("settings"), fmt.Sprintf("%5d", len(cfg.Settings())), "settings.lua", ui.Dim("hl.config options — hyperspace get/set")})
			if c.Opt.JSON {
				return printJSON(js)
			}
			ui.Table(rows)
			return nil
		}
		col, err := hypr.GetCollection(args[1])
		if err != nil {
			return err
		}
		ents := cfg.Entries(col)
		if c.Opt.JSON {
			var out []map[string]string
			for i, e := range ents {
				m := map[string]string{"n": fmt.Sprint(i + 1), "key": hypr.EntryKey(col, e), "entry": L.Inline(&L.Value{Kind: L.Table, T: e})}
				out = append(out, m)
			}
			if out == nil {
				out = []map[string]string{}
			}
			return printJSON(out)
		}
		rows := [][]string{{"#", strings.ToUpper(strings.Join(col.Key, " ")), "VALUES", "DESCRIPTION", ""}}
		for i, e := range ents {
			st := ""
			if !hypr.Active(e) {
				st = ui.Muted("off")
			}
			rows = append(rows, []string{ui.Muted(fmt.Sprint(i + 1)), ui.Bold(hypr.EntryKey(col, e)), truncate(EntrySummary(col, e), 70), ui.Dim(e.Get("desc").Text()), st})
		}
		ui.Table(rows)
		return nil
	}
	if err := needArgs(args, 2, "hypr "+args[0]+" <collection> …"); err != nil {
		return err
	}
	col, err := hypr.GetCollection(args[1])
	if err != nil {
		return err
	}
	if args[0] == "add" {
		e := &L.Tab{}
		if err := applyFields(col, e, args[2:]); err != nil {
			return err
		}
		if d := c.Get("desc"); d != "" {
			e.Set("desc", L.Str(d))
		}
		if err := cfg.Put(col, -1, e); err != nil {
			return err
		}
		return c.saveHypr(cfg, h, "added "+col.Title+" "+hypr.EntryKey(col, e))
	}
	if err := needArgs(args, 3, "hypr "+args[0]+" <collection> <key>"); err != nil {
		return err
	}
	idx, e, err := cfg.Lookup(col, args[2])
	if err != nil {
		return err
	}
	key := hypr.EntryKey(col, e)
	switch args[0] {
	case "show":
		if c.Opt.JSON {
			return printJSON(map[string]string{"n": fmt.Sprint(idx + 1), "entry": L.Inline(&L.Value{Kind: L.Table, T: e})})
		}
		fmt.Println(L.Format("", &L.Value{Kind: L.Table, T: e}))
		return nil
	case "set":
		if err := applyFields(col, e, args[3:]); err != nil {
			return err
		}
		if d := c.Get("desc"); d != "" {
			e.Set("desc", L.Str(d))
		}
		if err := cfg.Put(col, idx, e); err != nil {
			return err
		}
		return c.saveHypr(cfg, h, col.Title+" "+hypr.EntryKey(col, e))
	case "rm", "remove", "delete":
		if err := cfg.Remove(col, idx); err != nil {
			return err
		}
		return c.saveHypr(cfg, h, "removed "+col.Title+" "+key)
	case "toggle":
		on, err := cfg.Toggle(col, idx)
		if err != nil {
			return err
		}
		return c.saveHypr(cfg, h, fmt.Sprintf("%s %s %s", col.Title, key, onWord(on)))
	case "move":
		if err := needArgs(args, 4, "hypr move <collection> <key> up|down"); err != nil {
			return err
		}
		d := map[string]int{"up": -1, "down": 1}[args[3]]
		if d == 0 {
			return fmt.Errorf("direction must be up or down")
		}
		cfg.Move(col, idx, d)
		return c.saveHypr(cfg, h, "moved "+col.Title+" "+key)
	}
	return fmt.Errorf("unknown action 'hypr %s' (see 'hyperspace help hypr')", args[0])
}

func collectionNames() []string {
	var out []string
	for _, c := range hypr.Collections {
		out = append(out, c.ID)
	}
	return out
}

func dispatcherNames() []string { return hypr.Dispatchers() }

// runInteractive runs a command attached to the terminal.
func runInteractive(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
