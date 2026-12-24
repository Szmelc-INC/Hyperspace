package desk

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/hypr"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

func repoRoot(t *testing.T) string {
	r, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// repoEnv maps module targets onto the repo's config/ tree, so renders land
// on the files the repo ships.
func repoEnv(t *testing.T) *core.Env {
	root := repoRoot(t)
	return &core.Env{Root: root, Home: "/home/user", CfgBase: filepath.Join(root, "config"),
		State: t.TempDir(), Data: t.TempDir(), Sandbox: true}
}

func sandboxEnv(t *testing.T) *core.Env {
	home := t.TempDir()
	return &core.Env{Root: repoRoot(t), Home: home, CfgBase: filepath.Join(home, ".config"),
		State: filepath.Join(home, ".local/state/hyperspace"), Data: filepath.Join(home, ".local/share/hyperspace"), Sandbox: true}
}

func TestKVKeepsComments(t *testing.T) {
	src := "# head\ntheme = midnight   # note\n\nwall.* = \"~/a b.png\"\ncolor = #112233\n"
	kv := ParseKV("x", src)
	if v, _ := kv.Get("theme"); v != "midnight" {
		t.Fatalf("theme = %q", v)
	}
	if v, _ := kv.Get("color"); v != "#112233" {
		t.Fatalf("color = %q", v)
	}
	if v, _ := kv.Get("wall.*"); v != "~/a b.png" {
		t.Fatalf("wall = %q", v)
	}
	kv.Set("theme", "szmelc")
	kv.Set("bar", "full")
	kv.Unset("color")
	want := "# head\ntheme = szmelc\n\nwall.* = ~/a b.png\nbar = full\n"
	if got := kv.String(); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if v := ParseKV("x", "k = \" pad\"\n"); v.String() != "k = \" pad\"\n" {
		t.Fatalf("quoting lost: %q", v.String())
	}
}

func TestBuiltinThemesValid(t *testing.T) {
	e := sandboxEnv(t)
	ts := Themes(e)
	if len(ts) < 5 {
		t.Fatalf("only %d themes", len(ts))
	}
	for _, th := range ts {
		if _, err := ParseTheme(th.Path, "builtin"); err != nil {
			t.Error(err)
		}
		for _, r := range Roles {
			if r.Name == "shadow" {
				continue
			}
			if th.Get(r.Name) == "" {
				t.Errorf("%s: role %s resolves to nothing", th.Name, r.Name)
			}
		}
	}
}

func TestColorFormats(t *testing.T) {
	if got := HyprRGBA("#3333ffee"); got != "rgba(3333ffee)" {
		t.Error(got)
	}
	if got := HyprARGB("#031111ee"); got != "0xee031111" {
		t.Error(got)
	}
	if got := CSS("#1e1e2e", 0.4); got != "rgba(30, 30, 46, 0.4)" {
		t.Error(got)
	}
	if got := CSS("#1e1e2e", 1); got != "#1e1e2e" {
		t.Error(got)
	}
	if got := Hex8("#fff", 0.5); got != "ffffff80" {
		t.Error(got)
	}
	th := &Theme{Raw: map[string]string{"bg": "#000000", "fg": "#ffffff", "accent": "#7fffd4"}}
	if th.Get("on_accent") != "#000000" || th.Get("on_danger") != "#ffffff" {
		t.Errorf("auto contrast: %s %s", th.Get("on_accent"), th.Get("on_danger"))
	}
}

// The repo ships the default renders; they must match the renderer so a
// fresh tree and a fresh render agree. UPDATE_GOLDEN=1 rewrites them.
func TestRepoRendersAreCurrent(t *testing.T) {
	e := repoEnv(t)
	d, err := Open(e)
	if err != nil {
		t.Fatal(err)
	}
	outs, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, o := range outs {
		seen[o.Module+"/"+o.Rel] = true
		path := e.GeneratedPath(o.Module, o.Rel)
		if os.Getenv("UPDATE_GOLDEN") != "" {
			if err := WriteFile(path, o.Content); err != nil {
				t.Fatal(err)
			}
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil || string(b) != o.Content {
			t.Errorf("%s/%s is stale: run UPDATE_GOLDEN=1 go test ./internal/desk", o.Module, o.Rel)
		}
	}
	for mod, rels := range core.Generated {
		for _, rel := range rels {
			if !seen[mod+"/"+rel] {
				t.Errorf("core.Generated lists %s/%s but nothing renders it", mod, rel)
			}
		}
	}
}

// Applying the default theme to the shipped Hyprland config changes nothing.
func TestDefaultThemeMatchesHyprSettings(t *testing.T) {
	e := repoEnv(t)
	th, err := LoadTheme(e, Defaults["theme"])
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := hypr.Load(filepath.Join(e.CfgBase, "hypr"))
	if err != nil {
		t.Fatal(err)
	}
	for path, lit := range HyprSettings(th) {
		v, err := L.ParseValue(lit)
		if err != nil {
			t.Fatal(err)
		}
		if cur := cfg.GetSetting(path); cur == nil || !L.Equal(cur, v) {
			t.Errorf("%s: theme %s, settings.lua %s", path, L.Inline(v), L.Inline(cur))
		}
	}
}

func TestWallsAndHyprpaper(t *testing.T) {
	e := sandboxEnv(t)
	walls := filepath.Join(e.Home, "Pictures", "Wallpapers")
	os.MkdirAll(filepath.Join(walls, "slides"), 0o755)
	for _, f := range []string{"a.png", "b.mp4", "c.gif", "page.html", "slides/x.jpg"} {
		os.WriteFile(filepath.Join(walls, f), []byte("x"), 0o644)
	}
	d, _ := Open(e)
	if err := d.SetWall("all", filepath.Join(walls, "a.png")); err != nil {
		t.Fatal(err)
	}
	if err := d.SetWall("DP-2", filepath.Join(walls, "b.mp4")); err != nil {
		t.Fatal(err)
	}
	if err := d.SetWall("DP-3", filepath.Join(walls, "slides")); err != nil {
		t.Fatal(err)
	}
	d.Set("wall.DP-3.timeout", "300")
	os.WriteFile(filepath.Join(walls, "a,b.png"), []byte("x"), 0o644)
	if err := d.SetWall("DP-1", filepath.Join(walls, "a,b.png")); err == nil {
		t.Error("comma in path accepted")
	}
	if err := d.SetWall("DP-1", filepath.Join(walls, "page.html")); err == nil {
		t.Error("html accepted as wallpaper")
	}
	if w, _ := d.WallFor("DP-9"); w.Monitor != "*" || w.Kind != KindImage {
		t.Errorf("fallback: %+v", w)
	}
	if w, _ := d.WallFor("DP-2"); w.Kind != KindVideo {
		t.Errorf("video: %+v", w)
	}
	conf := d.RenderHyprpaper()
	if strings.Contains(conf, "b.mp4") {
		t.Error("video in hyprpaper.conf")
	}
	for _, want := range []string{"monitor = \n    path = ~/Pictures/Wallpapers/a.png", "monitor = DP-3", "timeout = 300", "splash = false"} {
		if !strings.Contains(conf, want) {
			t.Errorf("hyprpaper.conf lacks %q:\n%s", want, conf)
		}
	}
	lib := d.Library("")
	if len(lib) != 5 {
		t.Errorf("library: %v", lib)
	}
	if v := d.Library(KindVideo); len(v) != 2 {
		t.Errorf("videos: %v", v)
	}
	if !d.ClearWall("DP-3") || d.Get("wall.DP-3.timeout") != "" {
		t.Error("clear left options behind")
	}
}

func TestPresetsAndFavs(t *testing.T) {
	e := sandboxEnv(t)
	d, _ := Open(e)
	d.Set("theme", "nord")
	d.Set("dunst.global.timeout", "3")
	if _, err := d.SavePreset("mine", "test", []string{"theme", "dunst"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := d.SavePreset("mine", "", nil, false); err == nil {
		t.Error("overwrite without -y")
	}
	d.Set("theme", "szmelc")
	d.Unset("dunst.global.timeout")
	d.Set("dunst.global.width", "500")
	p, err := GetPreset(e, "mine")
	if err != nil {
		t.Fatal(err)
	}
	parts := d.ApplyPreset(p)
	if d.Get("theme") != "nord" || d.Get("dunst.global.timeout") != "3" || d.Get("dunst.global.width") != "" {
		t.Errorf("after apply: theme=%s timeout=%s width=%s", d.Get("theme"), d.Get("dunst.global.timeout"), d.Get("dunst.global.width"))
	}
	if strings.Join(parts, ",") != "theme,dunst" {
		t.Errorf("parts %v", parts)
	}
	for _, bp := range Presets(e) {
		for _, k := range bp.Keys {
			if ValidKey(k) != nil {
				t.Errorf("preset %s: bad key %s", bp.Name, k)
			}
		}
		if th, ok := bp.Values["theme"]; ok {
			if _, err := LoadTheme(e, th); err != nil {
				t.Errorf("preset %s: %v", bp.Name, err)
			}
		}
	}

	if len(d.Favs()) != len(DefaultFavs) {
		t.Fatal("defaults")
	}
	if err := d.AddFav(Fav{ID: "btop", Cmd: "kitty -e btop"}); err != nil {
		t.Fatal(err)
	}
	if n := len(d.Favs()); n != len(DefaultFavs)+1 {
		t.Errorf("favs after add: %d", n)
	}
	if err := d.RemoveFav("files"); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveFav("nope"); err == nil {
		t.Error("removed a missing favorite")
	}
	s := d.RenderDunstSettings()
	if !strings.Contains(s, "[global]\n    timeout = 3") {
		t.Errorf("dunst drop-in:\n%s", s)
	}
}

func TestHyprlockKeepsVariables(t *testing.T) {
	th := &Theme{Name: "x", Raw: map[string]string{"bg": "#000000", "fg": "#ffffff", "accent": "#105c5c"}}
	old := "$text_color = rgba(ffffffff)\n$font_family = Fira Sans\n$background_image = ~/x.png\n"
	got := HyprlockColors(th, old)
	if !strings.Contains(got, "$font_family = Fira Sans") || !strings.Contains(got, "$background_image = ~/x.png") {
		t.Errorf("lost variables:\n%s", got)
	}
	if strings.Count(got, "$text_color") != 1 {
		t.Errorf("duplicated color:\n%s", got)
	}
}

// A theme with only the required roles still gives kitty a full, valid
// ANSI palette through the term_* fallbacks.
func TestTermPaletteFallbacks(t *testing.T) {
	th := &Theme{Name: "min", Raw: map[string]string{"bg": "#101010", "fg": "#e0e0e0", "accent": "#105c5c"}}
	out := KittyColors(th)
	for i := 0; i < 16; i++ {
		var key, val string
		for _, line := range strings.Split(out, "\n") {
			f := strings.Fields(line)
			if len(f) == 2 && f[0] == fmt.Sprintf("color%d", i) {
				key, val = f[0], f[1]
			}
		}
		if key == "" || !ValidColor(val) {
			t.Fatalf("color%d missing or invalid in:\n%s", i, out)
		}
	}
	if got := th.Get("term_bright_black"); got != th.Get("fg_dim") {
		t.Errorf("term_bright_black = %s, want fg_dim", got)
	}
	if Mix("#000000", "#ffffff", 0.5) != "#808080" {
		t.Errorf("Mix midpoint = %s", Mix("#000000", "#ffffff", 0.5))
	}
}

func TestIgnoredPaths(t *testing.T) {
	tm, _ := core.GetModule("kitty")
	for rel, want := range map[string]bool{".git/HEAD": true, "x/.git/config": true, "kitty.conf": false, "colors.conf": false} {
		if got := core.IsIgnored(tm, rel); got != want {
			t.Errorf("IsIgnored(kitty, %s) = %v, want %v", rel, got, want)
		}
	}
}

func TestSetINIAndConfLine(t *testing.T) {
	in := "[Appearance]\ncolor_scheme_path=/usr/share/qt6ct/colors/darker.conf\nstyle=Fusion\n\n[Fonts]\nfixed=x\n"
	got := SetINI(in, "Appearance", "color_scheme_path", "/h/qt6ct/colors/hyperspace.conf")
	want := "[Appearance]\ncolor_scheme_path=/h/qt6ct/colors/hyperspace.conf\nstyle=Fusion\n\n[Fonts]\nfixed=x\n"
	if got != want {
		t.Errorf("replace:\n%s", got)
	}
	if got := SetINI("[Fonts]\nfixed=x\n", "Appearance", "custom_palette", "true"); got != "[Fonts]\nfixed=x\n\n[Appearance]\ncustom_palette=true\n" {
		t.Errorf("new section:\n%q", got)
	}
	if got := SetINI("[Appearance]\nstyle=Fusion\n", "Appearance", "custom_palette", "true"); got != "[Appearance]\ncustom_palette=true\nstyle=Fusion\n" {
		t.Errorf("new key:\n%q", got)
	}
	if got := SetINI(SetINI(in, "Appearance", "k", "v"), "Appearance", "k", "v"); got != SetINI(in, "Appearance", "k", "v") {
		t.Errorf("not idempotent")
	}
	b := "#* comment color_theme = x\ncolor_theme = \"Default\"\ntheme_background = True\n"
	if got := SetConfLine(b, "color_theme", `"hyperspace"`); got != "#* comment color_theme = x\ncolor_theme = \"hyperspace\"\ntheme_background = True\n" {
		t.Errorf("btop:\n%s", got)
	}
}

// Every built-in theme has its own value for every color role, so no app
// falls back to a shared default when the global theme changes.
func TestBuiltinThemesDefineEveryColor(t *testing.T) {
	derived := map[string]bool{"opacity": true, "bar_opacity": true, "border_angle": true}
	for _, th := range Themes(sandboxEnv(t)) {
		for _, r := range Roles {
			if !derived[r.Name] && th.Raw[r.Name] == "" {
				t.Errorf("%s: no own color for %s", th.Name, r.Name)
			}
		}
	}
}

// Every rendered app file changes with the theme: an output identical for
// two themes means some app ignores the global theme.
func TestEveryOutputFollowsTheTheme(t *testing.T) {
	ts := Themes(sandboxEnv(t))
	base := ThemeOutputs(ts[0], "")
	for _, th := range ts[1:] {
		for i, o := range ThemeOutputs(th, "") {
			strip := func(s string) string { return strings.ReplaceAll(s, "\""+th.Name+"\"", "\""+ts[0].Name+"\"") }
			if strip(o.Content) == base[i].Content {
				t.Errorf("%s/%s is the same for %s and %s", o.Module, o.Rel, ts[0].Name, th.Name)
			}
		}
	}
}

// cava's own config only gets the theme key in [color]; the rest is kept.
func TestCavaConfigPatch(t *testing.T) {
	in := "[general]\nframerate = 60\n\n[color]\n; theme = 'none'\n; gradient = 1\n\n[smoothing]\n"
	out := SetINI(in, "color", "theme", "'hyperspace'")
	if !strings.Contains(out, "[color]\ntheme='hyperspace'\n; theme = 'none'") || !strings.Contains(out, "framerate = 60") {
		t.Fatalf("unexpected patch:\n%s", out)
	}
	if again := SetINI(out, "color", "theme", "'hyperspace'"); again != out {
		t.Errorf("patch is not idempotent:\n%s", again)
	}
}

// Every theme's dircolors database is accepted by dircolors and gives
// directories a 24-bit color.
func TestDircolorsEveryTheme(t *testing.T) {
	bin, err := exec.LookPath("dircolors")
	if err != nil {
		t.Skip("dircolors not installed")
	}
	for _, th := range Themes(sandboxEnv(t)) {
		f := filepath.Join(t.TempDir(), "db")
		if err := os.WriteFile(f, []byte(Dircolors(th)), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin, "-b", f).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "di=1;38;2;") {
			t.Errorf("%s: dircolors rejected it or no 24-bit dir color: %v\n%s", th.Name, err, out)
		}
	}
}
