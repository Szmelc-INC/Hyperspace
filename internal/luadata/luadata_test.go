package luadata

import (
	"strings"
	"testing"
)

const sample = `-- header comment
--[[ block
comment ]]
return {
    { keys = "$mainMod + Q", dsp = "exec_cmd", arg = "$terminal", desc = 'Terminal' },
    { keys = "XF86AudioStop", dsp = "exec_cmd", arg = [[bash -c '[ "$(hyprctl activewindow -j | jq -r .class)" = "spotify" ] && playerctl stop']] },
    { keys = "SUPER + V", dsp = "window.float", arg = { action = "toggle" }, opts = { locked = true, repeating = true } },
    nested = { color = 0xee031111, angle = 75, neg = -0.8, f = 1.0, e = 1e3, colors = {"rgba(3333ffee)", "rgba(00ff9999)"} },
    ["weird key"] = "tab\tquote\"and'apos\\",
    flag = false;
}
`

func TestRoundTrip(t *testing.T) {
	v, err := ParseFile(sample)
	if err != nil {
		t.Fatal(err)
	}
	out := Format("managed", v)
	v2, err := ParseFile(out)
	if err != nil {
		t.Fatalf("reparse: %v\n%s", err, out)
	}
	if !Equal(v, v2) {
		t.Fatalf("round trip changed value:\n%s\n%s", Inline(v), Inline(v2))
	}
	if out2 := Format("managed", v2); out2 != out {
		t.Fatalf("format not idempotent:\n%s\n---\n%s", out, out2)
	}
	n := v.T.Get("nested").T
	if n.Get("color").N != "0xee031111" || n.Get("neg").N != "-0.8" || n.Get("f").N != "1.0" {
		t.Fatalf("numbers lost their spelling: %s", Inline(v.T.Get("nested")))
	}
	if s := v.T.List()[1].T.Get("arg").S; !strings.Contains(s, `"$(hyprctl`) {
		t.Fatalf("long string: %q", s)
	}
	if v.T.Get("weird key").S != "tab\tquote\"and'apos\\" {
		t.Fatalf("escapes: %q", v.T.Get("weird key").S)
	}
}

func TestErrors(t *testing.T) {
	for _, src := range []string{
		"return { a = 1, a = 2 }",
		"return { f = function() end }",
		"return { 1, 2",
		"local x = 1",
		"return { a = os.getenv('HOME') }",
		"return {} junk",
	} {
		if _, err := ParseFile(src); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}

func TestParseValue(t *testing.T) {
	for in, want := range map[string]string{
		`"x"`:                   `"x"`,
		`{ action = "toggle" }`: `{ action = "toggle" }`,
		`-3`:                    `-3`,
		`true`:                  `true`,
		`{1,2,{a=1}}`:           `{ 1, 2, { a = 1 } }`,
	} {
		v, err := ParseValue(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got := Inline(v); got != want {
			t.Errorf("%s → %s, want %s", in, got, want)
		}
	}
}
