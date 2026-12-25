package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/desk"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

func init() {
	register(&Command{Name: "random", Args: "[action]", Short: "Randomize the look to experiment — safely, with undo", Group: "Desktop", Run: cmdRandom, FreeArgs: true,
		Long: "Rolls random values for a curated set of look-and-feel options (gaps, borders and their\n" +
			"gradients, rounding, opacity, dimming, blur, shadows, animations) within safe ranges — never\n" +
			"input, monitors or keyboard. Before anything changes, every module's live files and the desktop\n" +
			"state are snapshotted, so `random undo` brings back exactly what you had; `random keep NAME`\n" +
			"saves the result as a profile. Every change is also in `hyperspace history`.\n" +
			"Options: --count N (default 6) or --all, --seed S (repeat a roll), --theme (random theme too),\n" +
			"--wall (random wallpaper too), --wild (also layout and animation curves). -n shows the roll\n" +
			"without applying it; -p NAME rolls into a profile and leaves the desktop alone.",
		Subs: []Sub{
			{"roll", "[--count N|--all] [--seed S] [--theme] [--wall] [--wild]", "Apply a random look (default action)", "none"},
			{"undo", "", "Put back what the last roll replaced", ""},
			{"again", "[flags]", "Undo the last roll, then roll again", "none"},
			{"show", "", "What the last roll changed (--json)", ""},
			{"keep", "<name>", "Save the current look as a profile (-m note)", "none"},
			{"list", "", "The options a roll may touch and their ranges", ""},
		}})
}

// knob is one option a roll may set.
type knob struct {
	Option string
	Range  string // human description
	Wild   bool   // only with --wild
	Gen    func(r *rand.Rand, theme []string) string
}

func intIn(lo, hi int) func(*rand.Rand, []string) string {
	return func(r *rand.Rand, _ []string) string { return strconv.Itoa(lo + r.Intn(hi-lo+1)) }
}

func floatIn(lo, hi float64) func(*rand.Rand, []string) string {
	return func(r *rand.Rand, _ []string) string {
		return strconv.FormatFloat(lo+r.Float64()*(hi-lo), 'f', 2, 64)
	}
}

func boolP(p float64) func(*rand.Rand, []string) string {
	return func(r *rand.Rand, _ []string) string { return strconv.FormatBool(r.Float64() < p) }
}

func oneOf(v ...string) func(*rand.Rand, []string) string {
	return func(r *rand.Rand, _ []string) string { return v[r.Intn(len(v))] }
}

// randomColor returns rrggbb: half the time a color of the active theme,
// otherwise a random hue that is never purple (the palette rule).
func randomColor(r *rand.Rand, theme []string) string {
	if len(theme) > 0 && r.Intn(2) == 0 {
		return strings.TrimPrefix(theme[r.Intn(len(theme))], "#")
	}
	var h float64
	for {
		h = r.Float64() * 360
		if h < 255 || h > 325 {
			break
		}
	}
	s, l := 0.45+r.Float64()*0.5, 0.35+r.Float64()*0.35
	return hsl(h, s, l)
}

func hsl(h, s, l float64) string {
	c := (1 - abs(2*l-1)) * s
	x := c * (1 - abs(mod(h/60, 2)-1))
	m := l - c/2
	var rr, gg, bb float64
	switch {
	case h < 60:
		rr, gg = c, x
	case h < 120:
		rr, gg = x, c
	case h < 180:
		gg, bb = c, x
	case h < 240:
		gg, bb = x, c
	case h < 300:
		rr, bb = x, c
	default:
		rr, bb = c, x
	}
	return fmt.Sprintf("%02x%02x%02x", int((rr+m)*255+0.5), int((gg+m)*255+0.5), int((bb+m)*255+0.5))
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func mod(a, b float64) float64 { return a - b*float64(int(a/b)) }

func gradient(r *rand.Rand, theme []string) string {
	n := 1 + r.Intn(3)
	var cs []string
	for i := 0; i < n; i++ {
		cs = append(cs, fmt.Sprintf(`"rgba(%see)"`, randomColor(r, theme)))
	}
	return fmt.Sprintf("{ colors = { %s }, angle = %d }", strings.Join(cs, ", "), r.Intn(360))
}

var knobs = []knob{
	{"general.gaps_in", "0-12", false, intIn(0, 12)},
	{"general.gaps_out", "0-24", false, intIn(0, 24)},
	{"general.border_size", "0-4", false, intIn(0, 4)},
	{"general.col.active_border", "gradient of 1-3 colors (theme or random hue, never purple), any angle", false, gradient},
	{"general.col.inactive_border", "one dim color", false, func(r *rand.Rand, t []string) string {
		return fmt.Sprintf(`"rgba(%s66)"`, randomColor(r, t))
	}},
	{"decoration.rounding", "0-16", false, intIn(0, 16)},
	{"decoration.rounding_power", "2.0-4.0", false, floatIn(2, 4)},
	{"decoration.active_opacity", "0.88-1.00", false, floatIn(0.88, 1)},
	{"decoration.inactive_opacity", "0.75-1.00", false, floatIn(0.75, 1)},
	{"decoration.dim_inactive", "true 35%", false, boolP(0.35)},
	{"decoration.dim_strength", "0.00-0.30", false, floatIn(0, 0.3)},
	{"decoration.blur.enabled", "true 80%", false, boolP(0.8)},
	{"decoration.blur.size", "2-12", false, intIn(2, 12)},
	{"decoration.blur.passes", "1-4", false, intIn(1, 4)},
	{"decoration.blur.noise", "0.00-0.05", false, floatIn(0, 0.05)},
	{"decoration.blur.contrast", "0.80-1.20", false, floatIn(0.8, 1.2)},
	{"decoration.blur.brightness", "0.80-1.20", false, floatIn(0.8, 1.2)},
	{"decoration.blur.vibrancy", "0.00-0.40", false, floatIn(0, 0.4)},
	{"decoration.shadow.enabled", "true 70%", false, boolP(0.7)},
	{"decoration.shadow.range", "4-30", false, intIn(4, 30)},
	{"decoration.shadow.render_power", "1-4", false, intIn(1, 4)},
	{"decoration.shadow.color", "black, alpha 0x33-0xcc", false, func(r *rand.Rand, _ []string) string {
		return fmt.Sprintf(`"rgba(000000%02x)"`, 0x33+r.Intn(0x99))
	}},
	{"animations.enabled", "true 90%", false, boolP(0.9)},
	{"general.layout", "dwindle | master", true, oneOf(`"dwindle"`, `"master"`)},
	{"dwindle.pseudotile", "true 50%", true, boolP(0.5)},
	{"misc.animate_manual_resizes", "true 50%", true, boolP(0.5)},
}

// rollChange is one option a roll set.
type rollChange struct {
	Option string `json:"option"`
	Old    string `json:"old,omitempty"` // "" = was the Hyprland default
	New    string `json:"new"`
}

// rollState is the last roll (and the snapshot that undoes it).
type rollState struct {
	Seed     int64        `json:"seed"`
	Time     time.Time    `json:"time"`
	Snapshot string       `json:"snapshot"`
	Profile  string       `json:"profile,omitempty"`
	Theme    string       `json:"theme,omitempty"`
	Wall     bool         `json:"wall,omitempty"`
	Changes  []rollChange `json:"changes"`
}

func rollPath(e *core.Env) string { return filepath.Join(e.State, "random-last.json") }

func lastRoll(e *core.Env) (rollState, error) {
	var st rollState
	b, err := os.ReadFile(rollPath(e))
	if errors.Is(err, os.ErrNotExist) {
		return st, errors.New("no roll yet — 'hyperspace random' rolls one")
	}
	if err != nil {
		return st, err
	}
	return st, json.Unmarshal(b, &st)
}

type rollOpts struct {
	count            int
	all, theme, wall bool
	wild             bool
	seed             int64
	seeded           bool
}

func parseRollOpts(args []string) (rollOpts, error) {
	o := rollOpts{count: 6}
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := func() (string, error) {
			if k, v, ok := strings.Cut(a, "="); ok && strings.HasPrefix(k, "--") {
				return v, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", a)
			}
			i++
			return args[i], nil
		}
		switch k, _, _ := strings.Cut(a, "="); k {
		case "--count", "-c":
			v, err := val()
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return o, fmt.Errorf("--count %q: want a number >= 1", v)
			}
			o.count = n
		case "--seed":
			v, err := val()
			if err != nil {
				return o, err
			}
			s, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return o, fmt.Errorf("--seed %q: want a number", v)
			}
			o.seed, o.seeded = s, true
		case "--all":
			o.all = true
		case "--theme":
			o.theme = true
		case "--wall":
			o.wall = true
		case "--wild":
			o.wild = true
		default:
			return o, fmt.Errorf("unknown random option %q (hyperspace help random)", a)
		}
	}
	return o, nil
}

func cmdRandom(c *Ctx, args []string) error {
	action := "roll"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		action, args = args[0], args[1:]
	}
	switch action {
	case "roll":
		o, err := parseRollOpts(args)
		if err != nil {
			return err
		}
		return roll(c, o)
	case "again":
		o, err := parseRollOpts(args)
		if err != nil {
			return err
		}
		if _, err := lastRoll(c.Env); err == nil {
			if err := undoRoll(c); err != nil {
				return err
			}
		}
		return roll(c, o)
	case "undo":
		return undoRoll(c)
	case "show":
		st, err := lastRoll(c.Env)
		if err != nil {
			return err
		}
		if c.Opt.JSON {
			return printJSON(st)
		}
		where := "live desktop"
		if st.Profile != "" {
			where = "profile " + st.Profile
		}
		ui.Info("%s seed %d · %s · %s · snapshot %s", ui.Acc("roll"), st.Seed, agoTime(st.Time), where, st.Snapshot)
		showChanges(st)
		return nil
	case "keep":
		if err := needArgs(args, 1, "random keep <name>"); err != nil {
			return err
		}
		note := c.Get("note")
		if st, err := lastRoll(c.Env); err == nil && note == "" {
			note = fmt.Sprintf("random seed %d", st.Seed)
		}
		if c.Flags == nil {
			c.Flags = map[string]string{}
		}
		c.Flags["note"] = note
		return cmdProfile(c, []string{"save", args[0]})
	case "list":
		cfg, _, err := c.loadHypr()
		if err != nil {
			return err
		}
		rows := [][]string{{"OPTION", "RANGE", "NOW", ""}}
		for _, k := range knobs {
			now := "default"
			if v := cfg.GetSetting(k.Option); v != nil {
				now = L.Inline(v)
			}
			tag := ""
			if k.Wild {
				tag = ui.Dim("--wild")
			}
			if _, ok := hypr.FindOption(k.Option); !ok && len(hypr.Options()) > 0 {
				tag = ui.Red("unknown to this Hyprland: skipped")
			}
			rows = append(rows, []string{k.Option, k.Range, oneLine(now, 40), tag})
		}
		ui.Table(rows)
		return nil
	}
	return fmt.Errorf("unknown random action %q (roll undo again show keep list)", action)
}

func showChanges(st rollState) {
	rows := [][]string{{"OPTION", "WAS", "NOW"}}
	for _, ch := range st.Changes {
		old := ch.Old
		if old == "" {
			old = ui.Dim("default")
		}
		rows = append(rows, []string{ch.Option, oneLine(old, 44), ui.AccPlain(oneLine(ch.New, 44))})
	}
	ui.Table(rows)
	if st.Theme != "" {
		ui.Info("  theme → %s", st.Theme)
	}
	if st.Wall {
		ui.Info("  wallpaper → random")
	}
}

// pick chooses the knobs of one roll.
func pick(r *rand.Rand, o rollOpts) []knob {
	var pool []knob
	for _, k := range knobs {
		if k.Wild && !o.wild {
			continue
		}
		if _, ok := hypr.FindOption(k.Option); !ok && len(hypr.Options()) > 0 {
			continue
		}
		pool = append(pool, k)
	}
	if o.all || o.count >= len(pool) {
		return pool
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	sel := pool[:o.count]
	sort.SliceStable(sel, func(i, j int) bool { return sel[i].Option < sel[j].Option })
	return sel
}

func themeColors(e *core.Env) []string {
	d, err := desk.Open(e)
	if err != nil {
		return nil
	}
	t, err := desk.LoadTheme(e, d.Get("theme"))
	if err != nil {
		return nil
	}
	var out []string
	for _, v := range t.Raw {
		if ui.ValidHex(v) {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func roll(c *Ctx, o rollOpts) error {
	e := c.Env
	if !o.seeded {
		o.seed = time.Now().UnixNano() % 1_000_000_000
	}
	r := rand.New(rand.NewSource(o.seed))
	_, h, err := c.loadHypr()
	if err != nil {
		return err
	}
	st := rollState{Seed: o.seed, Time: time.Now(), Profile: h.Profile, Wall: o.wall && h.Live}
	knobsNow := pick(r, o)
	if o.theme && h.Live {
		if ts := desk.Themes(e); len(ts) > 0 {
			st.Theme = ts[r.Intn(len(ts))].Name
		}
	}
	if c.Opt.DryRun {
		cfg, _, err := c.loadHypr()
		if err != nil {
			return err
		}
		if err := applyKnobs(cfg, knobsNow, r, themeColors(e), &st); err != nil {
			return err
		}
		ui.Info("%s seed %d (repeat it: hyperspace random --seed %d)", ui.Acc("roll"), o.seed, o.seed)
		showChanges(st)
		core.Would("snapshot every module and the desktop state, then apply")
		return nil
	}

	// The working copy: everything a roll may touch, before it touches it.
	snap := e.NewSnapshot("random roll", fmt.Sprintf("seed %d", o.seed))
	if h.Live {
		for _, m := range core.Modules {
			if m.Base == "cfg" {
				if err := snap.AddTree(e, e.Target(m)); err != nil {
					return err
				}
			}
		}
		if err := snap.AddTree(e, e.DeskDir()); err != nil {
			return err
		}
	}
	id, err := snap.Commit()
	if err != nil {
		return err
	}
	st.Snapshot = id
	if err := saveRoll(e, st); err != nil { // undo works even if a later step fails
		return err
	}
	if st.Theme != "" {
		if err := cmdTheme(c, []string{"use", st.Theme}); err != nil {
			ui.Warn("theme %s: %v", st.Theme, err)
		}
	}
	cfg, h, err := c.loadHypr() // after the theme, so the roll wins over theme colors
	if err != nil {
		return err
	}
	if err := applyKnobs(cfg, knobsNow, r, themeColors(e), &st); err != nil {
		return err
	}
	ui.Info("%s seed %d (repeat it: hyperspace random --seed %d)", ui.Acc("roll"), o.seed, o.seed)
	showChanges(st)
	if _, err := CommitHypr(e, cfg, h, nil); err != nil {
		return fmt.Errorf("Hyprland refused the roll (nothing written; hyperspace random undo restores the rest): %w", err)
	}
	if err := saveRoll(e, st); err != nil {
		return err
	}
	if st.Wall {
		if err := cmdWall(c, []string{"random"}); err != nil {
			ui.Warn("wallpaper: %v", err)
		}
	}
	ui.Info("%s undo: hyperspace random undo · keep: hyperspace random keep NAME · again: hyperspace random again", ui.BadgeOK("rolled"))
	return nil
}

// applyKnobs rolls and sets every knob, recording old and new values.
func applyKnobs(cfg *hypr.Config, ks []knob, r *rand.Rand, theme []string, st *rollState) error {
	st.Changes = st.Changes[:0]
	for _, k := range ks {
		raw := k.Gen(r, theme)
		opt, _ := hypr.FindOption(k.Option)
		v, err := hypr.ParseInput(raw, opt.Type)
		if err != nil {
			return fmt.Errorf("%s = %s: %w", k.Option, raw, err)
		}
		old := ""
		if cur := cfg.GetSetting(k.Option); cur != nil {
			old = L.Inline(cur)
		}
		if err := cfg.SetSetting(k.Option, v); err != nil {
			return err
		}
		st.Changes = append(st.Changes, rollChange{Option: k.Option, Old: old, New: L.Inline(v)})
	}
	return nil
}

func saveRoll(e *core.Env, st rollState) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(e.State, 0o755); err != nil {
		return err
	}
	return os.WriteFile(rollPath(e), append(b, '\n'), 0o644)
}

func undoRoll(c *Ctx) error {
	e := c.Env
	st, err := lastRoll(e)
	if err != nil {
		return err
	}
	if st.Snapshot == "" {
		return errors.New("the last roll has no snapshot (it was rolled into a profile or nothing changed): nothing to undo")
	}
	if st.Profile != "" {
		return fmt.Errorf("the last roll went into profile %s: re-apply or edit that profile instead", st.Profile)
	}
	ui.Info("%s seed %d → snapshot %s", ui.Acc("undo"), st.Seed, st.Snapshot)
	if c.Opt.DryRun {
		core.Would("restore snapshot %s and reload", st.Snapshot)
		return nil
	}
	if _, err := e.Restore(st.Snapshot); err != nil {
		return err
	}
	if !e.Sandbox && e.Opt.AutoReload {
		for _, m := range core.Modules {
			if m.Reload != "" {
				_, _ = e.Reload(m)
			}
		}
		if st.Wall {
			_ = cmdWall(c, []string{"restore"})
		}
	}
	if err := os.Remove(rollPath(e)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ui.Info("%s back to the look before seed %d", ui.BadgeOK("undone"), st.Seed)
	return nil
}
