package desk

import (
	"fmt"
	"math"
	"strings"
)

// Renderers for applications outside the bar/menu layer (terminal and
// friends). They follow the same rule as the rest: ask only for roles.

// Mix blends color a toward b by t (0 = a, 1 = b) and returns #rrggbb.
func Mix(a, b string, t float64) string {
	ar, ag, ab, _ := RGBA(a)
	br, bg, bb, _ := RGBA(b)
	m := func(x, y int) int { return int(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return fmt.Sprintf("#%02x%02x%02x", m(ar, br), m(ag, bg), m(ab, bb))
}

// termColors are the 16 ANSI roles in palette order (color0 … color15).
var termColors = []string{
	"term_black", "term_red", "term_green", "term_yellow",
	"term_blue", "term_magenta", "term_cyan", "term_white",
	"term_bright_black", "term_bright_red", "term_bright_green", "term_bright_yellow",
	"term_bright_blue", "term_bright_magenta", "term_bright_cyan", "term_bright_white",
}

// kittyLines writes "key value" lines aligned like kitty.conf.
func kittyLines(b *strings.Builder, kv [][2]string) {
	for _, p := range kv {
		fmt.Fprintf(b, "%-24s %s\n", p[0], p[1])
	}
}

// KittyColors is kitty's colors.conf (included from kitty.conf).
func KittyColors(t *Theme) string {
	c := func(role string) string { return Hex6(t.Get(role)) }
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	kittyLines(&b, [][2]string{
		{"foreground", c("fg")},
		{"background", c("bg")},
		{"selection_foreground", c("fg")},
		{"selection_background", c("term_selection")},
		{"cursor", c("term_cursor")},
		{"cursor_text_color", c("bg")},
		{"url_color", c("accent_text")},
		{"active_border_color", c("accent_text")},
		{"inactive_border_color", c("line")},
		{"bell_border_color", c("warn")},
	})
	b.WriteString("\n# tabs\n")
	kittyLines(&b, [][2]string{
		{"tab_bar_background", c("bg")},
		{"active_tab_foreground", c("accent_text")},
		{"active_tab_background", c("surface")},
		{"inactive_tab_foreground", c("fg_dim")},
		{"inactive_tab_background", c("bg_alt")},
	})
	b.WriteString("\n# marks (kitty marks / search highlights)\n")
	kittyLines(&b, [][2]string{
		{"mark1_foreground", c("on_accent")}, {"mark1_background", c("accent")},
		{"mark2_foreground", c("on_highlight")}, {"mark2_background", c("highlight")},
		{"mark3_foreground", c("on_danger")}, {"mark3_background", c("danger")},
	})
	b.WriteString("\n# ANSI palette\n")
	for i, r := range termColors {
		fmt.Fprintf(&b, "%-24s %s\n", fmt.Sprintf("color%d", i), c(r))
	}
	return b.String()
}

// KittyDiff is the diff kitten's diff.conf: muted add/remove tints of the
// theme's ok/danger colors over the background. Every color is written for
// light and dark terminals (dark_ prefix) alike.
func KittyDiff(t *Theme) string {
	bg, fg := t.Get("bg"), t.Get("fg")
	add, del := t.Get("term_green"), t.Get("term_red")
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, p := range [][2]string{
		{"foreground", Hex6(fg)},
		{"background", Hex6(bg)},
		{"title_fg", Hex6(fg)},
		{"title_bg", Hex6(t.Get("bg_alt"))},
		{"margin_fg", Hex6(t.Get("fg_dim"))},
		{"margin_bg", Hex6(t.Get("bg_alt"))},
		{"removed_bg", Mix(bg, del, 0.12)},
		{"highlight_removed_bg", Mix(bg, del, 0.30)},
		{"removed_margin_bg", Mix(bg, del, 0.22)},
		{"added_bg", Mix(bg, add, 0.12)},
		{"highlight_added_bg", Mix(bg, add, 0.30)},
		{"added_margin_bg", Mix(bg, add, 0.22)},
		{"filler_bg", Hex6(t.Get("bg_alt"))},
		{"margin_filler_bg", Hex6(t.Get("bg_alt"))},
		{"hunk_margin_bg", Hex6(t.Get("surface"))},
		{"hunk_bg", Hex6(t.Get("bg_alt"))},
		{"search_fg", Hex6(t.Get("on_highlight"))},
		{"search_bg", Hex6(t.Get("highlight"))},
		{"select_fg", Hex6(fg)},
		{"select_bg", Hex6(t.Get("term_selection"))},
	} {
		fmt.Fprintf(&b, "%-26s %s\n", p[0], p[1])
		fmt.Fprintf(&b, "%-26s %s\n", "dark_"+p[0], p[1])
	}
	return b.String()
}
