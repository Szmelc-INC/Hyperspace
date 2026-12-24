package desk

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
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

// Prompt asks for one line of text in rofi (ErrCancel on escape or empty).
func Prompt(e *core.Env, prompt, mesg string) (string, error) {
	if e.Sandbox {
		return "", fmt.Errorf("no menus from a --home sandbox")
	}
	if _, err := exec.LookPath("rofi"); err != nil {
		return "", fmt.Errorf("rofi is not installed")
	}
	args := []string{"-dmenu", "-p", prompt, "-l", "0", "-format", "s"}
	if t := MenuTheme(e, "menu.rasi"); t != "" {
		args = append(args, "-theme", t)
	}
	if mesg != "" {
		args = append(args, "-mesg", mesg)
	}
	cmd := exec.Command("rofi", args...)
	cmd.Stdin = strings.NewReader("")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	s := strings.TrimSpace(string(out))
	if err != nil || s == "" {
		var ee *exec.ExitError
		if err == nil || errors.As(err, &ee) && ee.ExitCode() == 1 {
			return "", ErrCancel
		}
		return "", err
	}
	return s, nil
}

// PickFiles opens a graphical file chooser (zenity, else yad) for images,
// videos and gifs, starting in dir.
func PickFiles(e *core.Env, title, dir string) ([]string, error) {
	if e.Sandbox {
		return nil, fmt.Errorf("no dialogs from a --home sandbox")
	}
	var pats []string
	for _, m := range []map[string]bool{imageExt, videoExt} {
		for ext := range m {
			pats = append(pats, "*"+ext, "*"+strings.ToUpper(ext))
		}
	}
	filter := "Images, videos, gifs | " + strings.Join(pats, " ")
	start := strings.TrimSuffix(dir, "/") + "/"
	var cmd *exec.Cmd
	switch {
	case lookPath("zenity"):
		cmd = exec.Command("zenity", "--file-selection", "--multiple", "--separator=\n",
			"--title="+title, "--filename="+start, "--file-filter="+filter, "--file-filter=All files | *")
	case lookPath("yad"):
		cmd = exec.Command("yad", "--file", "--multiple", "--separator=\n",
			"--title="+title, "--filename="+start, "--file-filter="+filter, "--width=900", "--height=600")
	default:
		return nil, fmt.Errorf("install zenity or yad to pick files (or use 'hyperspace wall add <file>')")
	}
	out, err := cmd.Output()
	if err != nil {
		return nil, ErrCancel
	}
	var files []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			files = append(files, l)
		}
	}
	if len(files) == 0 {
		return nil, ErrCancel
	}
	return files, nil
}

func lookPath(name string) bool { _, err := exec.LookPath(name); return err == nil }
