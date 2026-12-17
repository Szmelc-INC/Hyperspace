package desk

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// matugenMap turns Material You roles into Hyperspace roles.
var matugenMap = [][2]string{
	{"bg", "surface"}, {"bg_alt", "surface_container_low"}, {"surface", "surface_container_high"},
	{"line", "outline_variant"}, {"fg", "on_surface"}, {"fg_dim", "on_surface_variant"},
	{"accent", "primary_container"}, {"on_accent", "on_primary_container"}, {"accent_text", "primary"},
	{"accent_alt", "secondary"}, {"highlight", "tertiary"}, {"on_highlight", "on_tertiary"},
	{"danger", "error_container"}, {"on_danger", "on_error_container"}, {"danger_text", "error"},
}

// FromImage builds a dark theme from an image with matugen.
func FromImage(path, name string) (*Theme, error) {
	if _, err := exec.LookPath("matugen"); err != nil {
		return nil, fmt.Errorf("matugen is not installed")
	}
	if MediaKind(path) != KindImage {
		return nil, fmt.Errorf("%s: not an image", path)
	}
	out, err := exec.Command("matugen", "image", path, "--dry-run", "-q", "--json", "hex",
		"-m", "dark", "--source-color-index", "0").Output()
	if err != nil {
		var msg string
		if ee, ok := err.(*exec.ExitError); ok {
			msg = strings.TrimSpace(string(ee.Stderr))
		}
		return nil, fmt.Errorf("matugen: %v %s", err, msg)
	}
	var data struct {
		Colors map[string]map[string]struct {
			Color string `json:"color"`
		} `json:"colors"`
	}
	if err := json.Unmarshal(out, &data); err != nil {
		return nil, fmt.Errorf("matugen output: %w", err)
	}
	t := &Theme{Name: name, Origin: "user", Raw: map[string]string{}}
	for _, m := range matugenMap {
		if c := strings.ToLower(data.Colors[m[1]]["dark"].Color); ValidColor(c) {
			t.Raw[m[0]] = c
		}
	}
	if p := t.Raw["accent_text"]; p != "" {
		t.Raw["border_a"] = Hex6(p) + "ee"
	}
	if h := t.Raw["highlight"]; h != "" {
		t.Raw["border_b"] = Hex6(h) + "99"
	}
	if l := t.Raw["line"]; l != "" {
		t.Raw["border_inactive"] = Hex6(l) + "aa"
	}
	t.Raw["opacity"] = "0.95"
	t.Raw["bar_opacity"] = "0.60"
	return t, t.Validate()
}
