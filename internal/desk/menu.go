package desk

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sernik77/hyperspace/internal/core"
)

// Item is one row of a rofi menu.
type Item struct {
	Label string
	Icon  string // icon name or image path
	Info  string // shown dimmed after the label
}

// ErrCancel is returned when the user closes the menu.
var ErrCancel = errors.New("cancelled")

// MenuTheme is the rofi theme for Hyperspace menus (falls back to rofi's).
func MenuTheme(e *core.Env, name string) string {
	m, _ := core.GetModule("rofi")
	p := filepath.Join(e.Target(m), name)
	if exists(p) {
		return p
	}
	return ""
}

// Rofi shows items and returns the chosen index (ErrCancel on escape).
// theme is a file name in ~/.config/rofi ("menu.rasi", "wall.rasi").
func Rofi(e *core.Env, prompt, mesg, theme string, items []Item, selected int) (int, error) {
	if e.Sandbox {
		return -1, fmt.Errorf("no menus from a --home sandbox")
	}
	if _, err := exec.LookPath("rofi"); err != nil {
		return -1, fmt.Errorf("rofi is not installed")
	}
	args := []string{"-dmenu", "-i", "-markup-rows", "-format", "i", "-p", prompt, "-show-icons"}
	if t := MenuTheme(e, theme); t != "" {
		args = append(args, "-theme", t)
	}
	if mesg != "" {
		args = append(args, "-mesg", mesg)
	}
	if selected > 0 {
		args = append(args, "-selected-row", strconv.Itoa(selected))
	}
	var in strings.Builder
	for _, it := range items {
		label := escapeMarkup(it.Label)
		if it.Info != "" {
			label += "  <span alpha=\"55%\">" + escapeMarkup(it.Info) + "</span>"
		}
		in.WriteString(strings.ReplaceAll(label, "\n", " "))
		if it.Icon != "" {
			in.WriteString("\x00icon\x1f" + it.Icon)
		}
		in.WriteByte('\n')
	}
	cmd := exec.Command("rofi", args...)
	cmd.Stdin = strings.NewReader(in.String())
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return -1, ErrCancel
		}
		return -1, err
	}
	i, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || i < 0 || i >= len(items) {
		return -1, ErrCancel
	}
	return i, nil
}

// Confirm asks yes/no in rofi.
func Confirm(e *core.Env, question string) bool {
	i, err := Rofi(e, question, "", "menu.rasi", []Item{{Label: "No", Icon: "window-close"}, {Label: "Yes", Icon: "dialog-ok"}}, 0)
	return err == nil && i == 1
}

func escapeMarkup(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
