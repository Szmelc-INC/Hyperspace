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

// ── tmux ──────────────────────────────────────────────────────────────────

// TmuxColors is the look of tmux (status line, borders, messages, modes).
// It owns the whole status format strings because tmux colors are inline.
// Flat, no powerline glyphs: the session name is the only filled block.
func TmuxColors(t *Theme) string {
	c := func(role string) string { return Hex6(t.Get(role)) }
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	lines := []string{
		fmt.Sprintf(`set -g status-style "bg=%s,fg=%s"`, c("bg"), c("fg_dim")),
		`set -g status-left-length 30`,
		`set -g status-right-length 60`,
		fmt.Sprintf(`set -g status-left "#[bg=%s,fg=%s] #S #[default] "`, c("accent"), c("on_accent")),
		fmt.Sprintf(`set -g status-right "#{?client_prefix,#[fg=%s]prefix ,}#{?pane_synchronized,#[fg=%s]sync ,}#[fg=%s]%%H:%%M  #[fg=%s]#h "`,
			c("highlight"), c("danger_text"), c("fg_dim"), c("fg")),
		fmt.Sprintf(`setw -g window-status-format "#[fg=%s] #I #W "`, c("fg_dim")),
		fmt.Sprintf(`setw -g window-status-current-format "#[fg=%s,bold] #I #W#{?window_zoomed_flag, *,} "`, c("accent_text")),
		`setw -g window-status-separator ""`,
		fmt.Sprintf(`set -g pane-border-style "fg=%s"`, c("line")),
		fmt.Sprintf(`set -g pane-active-border-style "fg=%s"`, c("accent_text")),
		fmt.Sprintf(`set -g message-style "bg=%s,fg=%s"`, c("surface"), c("fg")),
		fmt.Sprintf(`set -g message-command-style "bg=%s,fg=%s"`, c("surface"), c("fg")),
		fmt.Sprintf(`setw -g mode-style "bg=%s,fg=%s"`, c("term_selection"), c("fg")),
		fmt.Sprintf(`setw -g copy-mode-match-style "bg=%s,fg=%s"`, c("surface"), c("fg")),
		fmt.Sprintf(`setw -g copy-mode-current-match-style "bg=%s,fg=%s"`, c("highlight"), c("on_highlight")),
		fmt.Sprintf(`set -g popup-border-style "fg=%s"`, c("line")),
		`set -g popup-border-lines rounded`,
		fmt.Sprintf(`set -g display-panes-active-colour "%s"`, c("accent_text")),
		fmt.Sprintf(`set -g display-panes-colour "%s"`, c("fg_dim")),
		fmt.Sprintf(`setw -g clock-mode-colour "%s"`, c("accent_text")),
	}
	b.WriteString(strings.Join(lines, "\n") + "\n")
	return b.String()
}

// ── mpv ───────────────────────────────────────────────────────────────────

// mpvColor is mpv's #RRGGBB (OSD options also take #AARRGGBB).
func mpvColor(s string) string { return strings.ToUpper(Hex6(s)) }

// MpvColors is included from mpv.conf: OSD text, outline and the selected
// item color (mpv's default selection is yellow).
func MpvColors(t *Theme) string {
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, p := range [][2]string{
		{"osd-color", mpvColor(t.Get("fg"))},
		{"osd-outline-color", mpvColor(t.Get("bg"))},
		{"osd-selected-color", mpvColor(t.Get("accent_text"))},
		{"osd-selected-outline-color", mpvColor(t.Get("bg"))},
	} {
		fmt.Fprintf(&b, "%s='%s'\n", p[0], p[1])
	}
	return b.String()
}

// MpvOSC is script-opts/osc.conf: on-screen controller colors only (other
// osc options go to mpv.conf as script-opts-append, which wins over this).
func MpvOSC(t *Theme) string {
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, p := range [][2]string{
		{"background_color", t.Get("bg")},
		{"timecode_color", t.Get("fg")},
		{"title_color", t.Get("fg")},
		{"time_pos_color", t.Get("fg")},
		{"time_pos_outline_color", t.Get("bg")},
		{"buttons_color", t.Get("fg")},
		{"small_buttonsL_color", t.Get("fg_dim")},
		{"small_buttonsR_color", t.Get("fg_dim")},
		{"top_buttons_color", t.Get("fg_dim")},
		{"held_element_color", t.Get("accent_text")},
	} {
		fmt.Fprintf(&b, "%s=%s\n", p[0], mpvColor(p[1]))
	}
	return b.String()
}

// MpvConsole is script-opts/console.conf: the console and select menus.
func MpvConsole(t *Theme) string {
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, p := range [][2]string{
		{"focused_color", t.Get("on_accent")},
		{"focused_back_color", t.Get("accent")},
		{"match_color", t.Get("accent_text")},
		{"menu_outline_color", t.Get("line")},
	} {
		fmt.Fprintf(&b, "%s=%s\n", p[0], mpvColor(p[1]))
	}
	return b.String()
}

// ── FeatherPad ────────────────────────────────────────────────────────────

// FeatherpadSyntax is FeatherPad's custom syntax colors for its dark scheme
// (fp.conf: darkColorScheme=true). Few hues: accent for keywords, greys for
// structure, the theme's ok/warn for strings and numbers.
func FeatherpadSyntax(t *Theme) string {
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "[General]\n")
	for _, p := range [][2]string{
		{"BuiltinFunction", "accent_alt"},
		{"comment", "fg_dim"},
		{"cssValue", "term_cyan"},
		{"function", "fg"},
		{"keyWord", "accent_text"},
		{"number", "warn"},
		{"other", "fg_dim"},
		{"quote", "ok"},
		{"regex", "term_cyan"},
		{"type", "term_blue"},
		{"xmlElement", "accent_text"},
	} {
		fmt.Fprintf(&b, "%s=%s\n", p[0], Hex6(t.Get(p[1])))
	}
	b.WriteString("\n[curLineHighlight]\nvalue=-1\n\n[whiteSpace]\nvalue=90\n")
	return b.String()
}

// ── GTK (Thunar and other GTK apps) ───────────────────────────────────────

// GTK3Colors overrides the named colors GTK 3 themes export and themes the
// Thunar window (class .thunar) directly, since compiled themes use literal
// colors in their rules. Apps pick it up on restart.
func GTK3Colors(t *Theme) string {
	c := func(role string) string { return CSS(t.Get(role), 1) }
	var b strings.Builder
	b.WriteString("/*\n" + header(" *", what(t)) + " */\n\n")
	for _, p := range [][2]string{
		{"theme_bg_color", "bg"}, {"theme_fg_color", "fg"},
		{"theme_base_color", "bg"}, {"theme_text_color", "fg"},
		{"theme_selected_bg_color", "accent"}, {"theme_selected_fg_color", "on_accent"},
		{"theme_unfocused_bg_color", "bg"}, {"theme_unfocused_fg_color", "fg"},
		{"theme_unfocused_base_color", "bg"}, {"theme_unfocused_text_color", "fg"},
		{"theme_unfocused_selected_bg_color", "surface"}, {"theme_unfocused_selected_fg_color", "fg"},
		{"insensitive_fg_color", "fg_dim"}, {"borders", "line"}, {"unfocused_borders", "line"},
		{"warning_color", "warn"}, {"error_color", "danger_text"}, {"success_color", "ok"},
		{"hs_bg", "bg"}, {"hs_bg_alt", "bg_alt"}, {"hs_surface", "surface"}, {"hs_line", "line"},
		{"hs_fg", "fg"}, {"hs_fg_dim", "fg_dim"}, {"hs_accent", "accent"}, {"hs_on_accent", "on_accent"},
		{"hs_accent_text", "accent_text"},
	} {
		fmt.Fprintf(&b, "@define-color %-34s %s;\n", p[0], c(p[1]))
	}
	b.WriteString(`
/* Thunar */
.thunar, .thunar .view, .thunar iconview, .thunar treeview.view {
    background-color: @hs_bg;
    color: @hs_fg;
}
.thunar placessidebar, .thunar placessidebar list, .thunar .sidebar,
.thunar .sidebar .view, .thunar toolbar, .thunar menubar, .thunar statusbar {
    background-color: @hs_bg_alt;
    color: @hs_fg;
}
.thunar .view:selected, .thunar iconview:selected, .thunar treeview.view:selected,
.thunar row:selected, .thunar .sidebar row:selected {
    background-color: @hs_accent;
    color: @hs_on_accent;
}
.thunar .view:hover, .thunar row:hover { background-color: @hs_surface; }
.thunar entry {
    background-color: @hs_surface;
    color: @hs_fg;
    border-color: @hs_line;
}
.thunar entry:focus { border-color: @hs_accent_text; }
.thunar .path-bar button:checked { color: @hs_accent_text; }
.thunar paned > separator { background-color: @hs_line; }
`)
	return b.String()
}

// GTK4Colors sets libadwaita's named colors (and its CSS variables, GTK
// 4.16+), which GTK 4 apps honor without per-app rules.
func GTK4Colors(t *Theme) string {
	c := func(role string) string { return CSS(t.Get(role), 1) }
	pairs := [][2]string{
		{"accent_color", "accent_text"}, {"accent_bg_color", "accent"}, {"accent_fg_color", "on_accent"},
		{"destructive_color", "danger_text"}, {"destructive_bg_color", "danger"}, {"destructive_fg_color", "on_danger"},
		{"success_color", "ok"}, {"warning_color", "warn"}, {"error_color", "danger_text"},
		{"window_bg_color", "bg"}, {"window_fg_color", "fg"},
		{"view_bg_color", "bg"}, {"view_fg_color", "fg"},
		{"headerbar_bg_color", "bg_alt"}, {"headerbar_fg_color", "fg"},
		{"headerbar_backdrop_color", "bg"}, {"headerbar_border_color", "line"},
		{"sidebar_bg_color", "bg_alt"}, {"sidebar_fg_color", "fg"}, {"sidebar_backdrop_color", "bg_alt"},
		{"card_bg_color", "bg_alt"}, {"card_fg_color", "fg"},
		{"popover_bg_color", "bg_alt"}, {"popover_fg_color", "fg"},
		{"dialog_bg_color", "bg_alt"}, {"dialog_fg_color", "fg"},
	}
	var b strings.Builder
	b.WriteString("/*\n" + header(" *", what(t)) + " */\n\n")
	for _, p := range pairs {
		fmt.Fprintf(&b, "@define-color %-26s %s;\n", p[0], c(p[1]))
	}
	b.WriteString("\n:root {\n")
	for _, p := range pairs {
		fmt.Fprintf(&b, "    --%s: %s;\n", strings.ReplaceAll(strings.TrimSuffix(p[0], "_color"), "_", "-")+"-color", c(p[1]))
	}
	b.WriteString("}\n")
	return b.String()
}

// ── Qt (qt5ct / qt6ct: FeatherPad and other Qt apps) ──────────────────────

// QtColors is a qt5ct/qt6ct color scheme: 21 QPalette roles in Qt's order
// (WindowText, Button, Light, Midlight, Dark, Mid, Text, BrightText,
// ButtonText, Base, Window, Shadow, Highlight, HighlightedText, Link,
// LinkVisited, AlternateBase, NoRole, ToolTipBase, ToolTipText,
// PlaceholderText) as #aarrggbb.
func QtColors(t *Theme) string {
	argb := func(s string, a float64) string {
		r, g, bb, _ := RGBA(s)
		return fmt.Sprintf("#%02x%02x%02x%02x", alphaByte(a), r, g, bb)
	}
	bg, fg := t.Get("bg"), t.Get("fg")
	row := func(text string) string {
		cols := []string{
			argb(text, 1), argb(t.Get("surface"), 1), argb(Mix(t.Get("surface"), fg, 0.25), 1),
			argb(Mix(t.Get("surface"), fg, 0.12), 1), argb(Mix(bg, "#000000", 0.4), 1), argb(t.Get("line"), 1),
			argb(text, 1), argb("#ffffff", 1), argb(text, 1),
			argb(t.Get("bg_alt"), 1), argb(bg, 1), argb("#000000", 1),
			argb(t.Get("accent"), 1), argb(t.Get("on_accent"), 1), argb(t.Get("accent_text"), 1),
			argb(t.Get("accent_alt"), 1), argb(t.Get("surface"), 1), argb(bg, 1),
			argb(t.Get("surface"), 1), argb(fg, 1), argb(fg, 0.5),
		}
		return strings.Join(cols, ", ")
	}
	var b strings.Builder
	b.WriteString(header(";", what(t)))
	b.WriteString("[ColorScheme]\n")
	fmt.Fprintf(&b, "active_colors=%s\n", row(fg))
	fmt.Fprintf(&b, "disabled_colors=%s\n", row(t.Get("fg_dim")))
	fmt.Fprintf(&b, "inactive_colors=%s\n", row(fg))
	return b.String()
}

// ── btop ──────────────────────────────────────────────────────────────────

// BtopTheme is a btop theme: one hue (accent) for boxes and graphs, the
// theme's warn/danger only at the hot end of meters.
func BtopTheme(t *Theme) string {
	c := func(role string) string { return Hex6(t.Get(role)) }
	bg, acc := t.Get("bg"), t.Get("accent_text")
	dim := Mix(bg, acc, 0.45)
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, p := range [][2]string{
		{"main_bg", c("bg")}, {"main_fg", c("fg")}, {"title", c("fg")}, {"hi_fg", c("accent_text")},
		{"selected_bg", c("surface")}, {"selected_fg", c("fg")}, {"inactive_fg", c("fg_dim")},
		{"graph_text", c("fg_dim")}, {"meter_bg", c("surface")}, {"proc_misc", c("accent_text")},
		{"cpu_box", c("line")}, {"mem_box", c("line")}, {"net_box", c("line")}, {"proc_box", c("line")},
		{"div_line", c("line")},
		{"followed_bg", c("surface")}, {"followed_fg", c("fg")},
		{"proc_banner_bg", c("surface")}, {"proc_banner_fg", c("fg")},
		{"proc_follow_bg", c("accent")}, {"proc_pause_bg", c("danger")},
		{"temp_start", dim}, {"temp_mid", c("accent_text")}, {"temp_end", c("danger_text")},
		{"cpu_start", dim}, {"cpu_mid", c("accent_text")}, {"cpu_end", c("highlight")},
		{"free_start", dim}, {"free_mid", c("accent_text")}, {"free_end", c("accent_text")},
		{"cached_start", dim}, {"cached_mid", c("accent_alt")}, {"cached_end", c("accent_alt")},
		{"available_start", dim}, {"available_mid", c("accent_text")}, {"available_end", c("highlight")},
		{"used_start", dim}, {"used_mid", c("warn")}, {"used_end", c("danger_text")},
		{"download_start", dim}, {"download_mid", c("accent_text")}, {"download_end", c("highlight")},
		{"upload_start", dim}, {"upload_mid", c("accent_alt")}, {"upload_end", c("fg")},
		{"process_start", dim}, {"process_mid", c("accent_text")}, {"process_end", c("highlight")},
	} {
		fmt.Fprintf(&b, "theme[%s]=%q\n", p[0], p[1])
	}
	return b.String()
}

// ── cava ──────────────────────────────────────────────────────────────────

// CavaTheme is a cava theme file: bars rise from a dim accent through the
// accent to the highlight. The background stays unset so the terminal
// (and its opacity) shows through.
func CavaTheme(t *Theme) string {
	c := func(role string) string { return Hex6(t.Get(role)) }
	var b strings.Builder
	b.WriteString(header(";", what(t)) + "\n[color]\n")
	for _, p := range [][2]string{
		{"foreground", c("accent_text")},
		{"gradient_color_1", Mix(t.Get("bg"), t.Get("accent_text"), 0.45)},
		{"gradient_color_2", c("accent_text")},
		{"gradient_color_3", Mix(t.Get("accent_text"), t.Get("highlight"), 0.5)},
		{"gradient_color_4", c("highlight")},
	} {
		fmt.Fprintf(&b, "%s = '%s'\n", p[0], p[1])
	}
	b.WriteString("gradient = 1\n")
	return b.String()
}

// ── dircolors ─────────────────────────────────────────────────────────────

// dircolorsGroups are file name patterns colored by one theme role each
// ("mix:a:b" is halfway between two roles).
var dircolorsGroups = []struct{ sgr, role, names string }{
	{"", "warn", ".tar .tgz .arc .arj .taz .lzh .lzma .tlz .txz .zip .z .Z .dz .gz .bz .bz2 .tbz .tbz2 .tz .xz .zst .deb .rpm .jar .7z .rz .apk .iso .squashfs .pkg.tar.zst"},
	{"1;", "danger_text", ".pem .key .p12 .pfx .kdbx .asc .gpg .age .env"},
	{"", "highlight", ".jpg .jpeg .png .gif .bmp .ppm .tga .xbm .xpm .tif .tiff .svg .webp .heic .avif .mkv .mp4 .m4v .mov .avi .wmv .webm"},
	{"", "mix:accent_text:highlight", ".mp3 .flac .ogg .wav .m4a .opus .aac"},
	{"", "fg", ".c .cpp .h .hpp .rs .go .py .rb .php .java .kt .sh .zsh .bash .fish .lua .ts .tsx .js .jsx .css .scss .less .html .md .json .jsonc .yaml .yml .toml .ini .conf .Dockerfile .Makefile .mk"},
	{"", "fg_dim", ".bak .tmp .swp .swo .old .orig *~"},
}

// Dircolors is a dircolors database in 24-bit color: directories in the
// accent, executables in ok, broken links in danger, then file groups.
// msh evals it into LS_COLORS, which ls, eza and zsh completion read.
func Dircolors(t *Theme) string {
	color := func(role string) string {
		if parts := strings.Split(role, ":"); len(parts) == 3 && parts[0] == "mix" {
			return Mix(t.Get(parts[1]), t.Get(parts[2]), 0.5)
		}
		return t.Get(role)
	}
	fg := func(role string) string {
		r, g, b, _ := RGBA(color(role))
		return fmt.Sprintf("38;2;%d;%d;%d", r, g, b)
	}
	bg := func(role string) string {
		r, g, b, _ := RGBA(t.Get(role))
		return fmt.Sprintf("48;2;%d;%d;%d", r, g, b)
	}
	var b strings.Builder
	b.WriteString(header("#", what(t)) + "\n")
	for _, term := range []string{"xterm*", "screen*", "tmux*", "*kitty*", "foot*", "alacritty", "wezterm", "linux", "*color*"} {
		fmt.Fprintf(&b, "TERM %s\n", term)
	}
	for _, p := range [][2]string{
		{"NORMAL", "00"}, {"FILE", "00"}, {"RESET", "0"},
		{"DIR", "1;" + fg("accent_text")}, {"LINK", "3;" + fg("accent_alt")}, {"EXEC", "1;" + fg("ok")},
		{"FIFO", fg("warn")}, {"SOCK", fg("warn")}, {"DOOR", fg("warn")},
		{"BLK", "1;" + fg("warn")}, {"CHR", "1;" + fg("warn")},
		{"ORPHAN", "1;" + fg("danger_text")}, {"MISSING", "1;" + fg("danger_text")},
		{"SETUID", fg("on_danger") + ";" + bg("danger")}, {"SETGID", fg("on_accent") + ";" + bg("warn")},
		{"CAPABILITY", "1;" + fg("fg")},
		{"STICKY", fg("accent_text") + ";" + bg("surface")}, {"OTHER_WRITABLE", fg("warn") + ";" + bg("surface")},
		{"STICKY_OTHER_WRITABLE", fg("danger_text") + ";" + bg("surface")},
	} {
		fmt.Fprintf(&b, "%-22s %s\n", p[0], p[1])
	}
	for _, g := range dircolorsGroups {
		b.WriteString("\n")
		for _, n := range strings.Fields(g.names) {
			fmt.Fprintf(&b, "%-14s %s%s\n", n, g.sgr, fg(g.role))
		}
	}
	return b.String()
}

// ── settings the apps own ─────────────────────────────────────────────────

// PatchOutputs point settings files that apps own (and rewrite) at the
// rendered files: one key changes, everything else is kept. Only for files
// that exist live; a missing file means the app is not set up here. The
// values do not depend on the theme, so after the first apply these are
// no-ops.
func (d *Desk) PatchOutputs() []Output {
	var out []Output
	for _, q := range []string{"qt5ct", "qt6ct"} {
		old := d.readLive(q, q+".conf")
		if old == "" {
			continue
		}
		c := SetINI(old, "Appearance", "color_scheme_path", d.Env.GeneratedPath(q, "colors/hyperspace.conf"))
		c = SetINI(c, "Appearance", "custom_palette", "true")
		out = append(out, Output{q, q + ".conf", c})
	}
	if old := d.readLive("btop", "btop.conf"); old != "" {
		out = append(out, Output{"btop", "btop.conf", SetConfLine(old, "color_theme", `"hyperspace"`)})
	}
	if old := d.readLive("cava", "config"); old != "" {
		out = append(out, Output{"cava", "config", SetINI(old, "color", "theme", "'hyperspace'")})
	}
	return out
}

// SetINI sets key=value inside [section] of an INI text, adding the key or
// the section when missing. Other lines are kept as they are.
func SetINI(text, section, key, value string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	head := "[" + section + "]"
	in, secAt := false, -1
	for i, l := range lines {
		s := strings.TrimSpace(l)
		if strings.HasPrefix(s, "[") {
			in = s == head
			if in {
				secAt = i
			}
			continue
		}
		if in {
			if k, _, ok := strings.Cut(s, "="); ok && strings.TrimSpace(k) == key {
				lines[i] = key + "=" + value
				return strings.Join(lines, "\n") + "\n"
			}
		}
	}
	if secAt < 0 {
		if len(lines) > 0 && lines[0] != "" {
			lines = append(lines, "")
		} else if len(lines) == 1 {
			lines = nil
		}
		lines = append(lines, head, key+"="+value)
		return strings.Join(lines, "\n") + "\n"
	}
	rest := append([]string{key + "=" + value}, lines[secAt+1:]...)
	lines = append(lines[:secAt+1], rest...)
	return strings.Join(lines, "\n") + "\n"
}

// SetConfLine sets a "key = value" line (btop.conf style), appending it
// when missing.
func SetConfLine(text, key, value string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, l := range lines {
		if k, _, ok := strings.Cut(l, "="); ok && strings.TrimSpace(k) == key && !strings.HasPrefix(strings.TrimSpace(l), "#") {
			lines[i] = key + " = " + value
			return strings.Join(lines, "\n") + "\n"
		}
	}
	return strings.Join(append(lines, key+" = "+value), "\n") + "\n"
}
