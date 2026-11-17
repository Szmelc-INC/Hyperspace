// Package ui holds the Szmelc palette and the terminal output helpers shared
// by the CLI and the TUI. Only the accents carry color; surfaces are neutral.
package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Palette is the set of colors every view uses. All values are #rrggbb.
type Palette struct {
	Accent     string // dirty cyan, used as a fill with white text
	AccentText string // cyan lifted for text on dark backgrounds
	Danger     string // dark red fill (experimental, destructive, errors)
	DangerText string // red lifted for text on dark backgrounds
	Silver     string // labels, secondary text, outlines
	Highlight  string // aquamarine, one or two highlights per screen (black text)
	Bg         string
	Surface    string
	Surface2   string
	Line       string
	Fg         string
	Muted      string
}

// P is the active palette; Configure overrides it from the config file.
var P = Palette{
	Accent:     "#105c5c",
	AccentText: "#1f8a8a",
	Danger:     "#750f0f",
	DangerText: "#b83a3a",
	Silver:     "#c0c0c0",
	Highlight:  "#7fffd4",
	Bg:         "#0b0b0b",
	Surface:    "#131313",
	Surface2:   "#1b1b1b",
	Line:       "#262626",
	Fg:         "#e4e4e4",
	Muted:      "#8a8a8a",
}

// ColorKeys maps config keys to palette fields.
var ColorKeys = map[string]*string{
	"accent":      &P.Accent,
	"accent_text": &P.AccentText,
	"danger":      &P.Danger,
	"danger_text": &P.DangerText,
	"silver":      &P.Silver,
	"highlight":   &P.Highlight,
	"background":  &P.Bg,
	"surface":     &P.Surface,
	"surface_alt": &P.Surface2,
	"line":        &P.Line,
	"foreground":  &P.Fg,
	"muted":       &P.Muted,
}

// ValidHex reports whether s is a #rrggbb color.
func ValidHex(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 32)
	return err == nil
}

// Color reports whether CLI output is colored (set by the CLI after flags).
var Color bool

func rgb(hex string) string {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return "255;255;255"
	}
	return fmt.Sprintf("%d;%d;%d", v>>16&0xff, v>>8&0xff, v&0xff)
}

func paint(code, s string) string {
	if !Color || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func Bold(s string) string     { return paint("1", s) }
func Acc(s string) string      { return paint("1;38;2;"+rgb(P.AccentText), s) }
func AccPlain(s string) string { return paint("38;2;"+rgb(P.AccentText), s) }
func Red(s string) string      { return paint("38;2;"+rgb(P.DangerText), s) }
func RedBold(s string) string  { return paint("1;38;2;"+rgb(P.DangerText), s) }
func Dim(s string) string      { return paint("38;2;"+rgb(P.Silver), s) }
func Muted(s string) string    { return paint("38;2;"+rgb(P.Muted), s) }

// Badge renders s as white text on the accent fill.
func Badge(s string) string { return paint("97;48;2;"+rgb(P.Accent), " "+s+" ") }

// BadgeOK renders s as black text on aquamarine (use sparingly).
func BadgeOK(s string) string { return paint("30;48;2;"+rgb(P.Highlight), " "+s+" ") }

// BadgeBad renders s as white text on the danger fill.
func BadgeBad(s string) string { return paint("97;48;2;"+rgb(P.Danger), " "+s+" ") }

// Quiet suppresses Info output.
var Quiet bool

// Info prints a normal progress line unless quiet.
func Info(format string, a ...any) {
	if !Quiet {
		fmt.Printf(format+"\n", a...)
	}
}

// Warn prints a warning to stderr.
func Warn(format string, a ...any) {
	fmt.Fprintln(os.Stderr, Red("warn:")+" "+fmt.Sprintf(format, a...))
}

// Pad pads s (which may contain ANSI escapes) to width w.
func Pad(s string, w int) string {
	n := VisibleLen(s)
	if n >= w {
		return s
	}
	return s + strings.Repeat(" ", w-n)
}

// VisibleLen is the number of runes in s without ANSI escape sequences.
func VisibleLen(s string) int {
	n, in := 0, false
	for _, c := range s {
		switch {
		case c == '\x1b':
			in = true
		case in && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'):
			in = false
		case !in:
			n++
		}
	}
	return n
}

// Table prints rows aligned in columns; the first row is the header.
func Table(rows [][]string) {
	if len(rows) == 0 {
		return
	}
	widths := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) && VisibleLen(c) > widths[i] {
				widths[i] = VisibleLen(c)
			}
		}
	}
	for ri, r := range rows {
		var b strings.Builder
		for i, c := range r {
			if ri == 0 {
				c = Acc(c)
			}
			if i == len(r)-1 {
				b.WriteString(c)
			} else {
				b.WriteString(Pad(c, widths[i]) + "  ")
			}
		}
		fmt.Println(strings.TrimRight(b.String(), " "))
	}
}
