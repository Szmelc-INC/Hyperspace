package hypr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

func repoConfig(t *testing.T) *Config {
	t.Helper()
	dir := t.TempDir()
	src, _ := filepath.Abs("../../config/hypr")
	filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(src, p)
		os.MkdirAll(filepath.Join(dir, filepath.Dir(rel)), 0o755)
		b, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for f, e := range c.Errs {
		t.Fatalf("%s: %v", f, e)
	}
	return c
}

func TestRepoDataIsCanonical(t *testing.T) {
	c := repoConfig(t)
	if ch := c.Format(); len(ch) > 0 {
		t.Fatalf("not canonical (run 'hyperspace --repo hypr fmt'): %v", ch)
	}
	if !LoaderCurrent(c.Dir) {
		t.Fatal("config/hypr/hyperspace/loader.lua differs from the embedded loader")
	}
}

func TestSettings(t *testing.T) {
	c := repoConfig(t)
	if v := c.GetSetting("general.col.active_border"); v == nil || v.Kind != L.Table {
		t.Fatal("gradient should be one leaf")
	}
	found := false
	for _, s := range c.Settings() {
		if s.Path == "decoration.shadow.color" && s.Value.N == "0xee031111" {
			found = true
		}
	}
	if !found {
		t.Fatal("decoration.shadow.color not flattened with its hex spelling")
	}
	if err := c.SetSetting("cursor.inactive_timeout", L.Int(5)); err != nil {
		t.Fatal(err)
	}
	if err := c.UnsetSetting("cursor.inactive_timeout"); err != nil {
		t.Fatal(err)
	}
	if c.Root("settings.lua").T.Get("cursor") != nil {
		t.Fatal("empty section left behind")
	}
	if _, err := c.Save(false); err != nil {
		t.Fatal(err)
	}
}

func TestParseInput(t *testing.T) {
	for in, want := range map[string]string{
		"4": "4", "true": "true", "kitty": `"kitty"`, "-0.8": "-0.8", "rgba(33ccffee)": `"rgba(33ccffee)"`,
		`{ action = "toggle" }`: `{ action = "toggle" }`, "0xee031111": "0xee031111", `"1"`: `"1"`,
	} {
		v, err := ParseInput(in, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := L.Inline(v); got != want {
			t.Errorf("%s → %s, want %s", in, got, want)
		}
	}
	if v, _ := ParseInput("true", "string"); v.Kind != L.String {
		t.Error("string options keep 'true' as text")
	}
}

func TestBindsAndVars(t *testing.T) {
	c := repoConfig(t)
	vars := c.Vars()
	if Expand("$mainMod + Q runs $terminal, keeps $HOME and $(x)", vars) != "SUPER + Q runs kitty, keeps $HOME and $(x)" {
		t.Fatal(Expand("$mainMod + Q runs $terminal, keeps $HOME and $(x)", vars))
	}
	if NormalizeKeys("$mainMod + shift + q", vars) != NormalizeKeys("SHIFT+SUPER+Q", nil) {
		t.Fatal("key normalization")
	}
	if len(c.Conflicts()) != 0 {
		t.Fatalf("repo binds conflict: %v", c.Conflicts())
	}
	col, _ := GetCollection("binds")
	b := &L.Tab{}
	b.Set("keys", L.Str("SUPER + q"))
	b.Set("dsp", L.Str("window.close"))
	if err := c.Put(col, -1, b); err != nil {
		t.Fatal(err)
	}
	if len(c.Conflicts()) != 2 {
		t.Fatalf("expected a conflict pair, got %v", c.Conflicts())
	}
	_, e, err := c.Lookup(col, "$mainMod + V")
	if err != nil {
		t.Fatal(err)
	}
	if got := DispatchExpr(e, vars); got != `hl.dsp.window.float({ action = "toggle" })` {
		t.Fatal(got)
	}
	if _, err := c.Toggle(col, 0); err != nil || Active(c.Entries(col)[0]) {
		t.Fatal("toggle")
	}
	if !strings.Contains(c.Render("binds.lua"), "skip = true }") {
		t.Fatal("skip not written")
	}
}

func TestDispatchers(t *testing.T) {
	if !KnownDispatcher("exec_cmd") || !KnownDispatcher("window.close") || KnownDispatcher("window") {
		t.Fatal("dispatcher catalog")
	}
}
