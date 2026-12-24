// Package cli is the `hyperspace` command line: a command registry that also
// drives the help screens and the bash/zsh/fish completion scripts.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

// Command is one subcommand.
type Command struct {
	Name  string
	Args  string // usage after the name
	Short string
	Long  string // extra help lines
	Group string
	Comp  string // completion of positional args (see completeValues)
	Subs  []Sub  // nested actions (profile save, bind add, …)
	Run   func(c *Ctx, args []string) error
	NoEnv bool // runs without resolving the Hyperspace tree
	// FreeArgs: unknown -options after the command are arguments (bind
	// commands like "kitty --hold", option values like "-1").
	FreeArgs bool
}

// Sub is a nested action of a command.
type Sub struct {
	Name, Args, Short, Comp string
}

// Flag is a global option.
type Flag struct {
	Short, Long, Arg, Desc, Comp string
}

var flags = []Flag{
	{"n", "dry-run", "", "Print actions, change nothing", ""},
	{"j", "json", "", "JSON output where data is printed", ""},
	{"q", "quiet", "", "Less output", ""},
	{"y", "yes", "", "Do not ask for confirmation", ""},
	{"", "link", "", "Install as symlinks into the source", ""},
	{"", "copy", "", "Install as copies (default)", ""},
	{"", "no-backup", "", "Skip the snapshot before install/restore/apply", ""},
	{"", "from", "SRC", "Source for status/diff/install: repo or profile name", "profiles"},
	{"p", "profile", "NAME", "Edit hypr data of a profile instead of the live config", "profiles"},
	{"", "repo", "", "Edit hypr data in the repo tree instead of the live config", ""},
	{"m", "note", "TEXT", "Note for profile/session/snapshot", ""},
	{"d", "desc", "TEXT", "Description for binds and other entries", ""},
	{"o", "opts", "LIST", "Bind options, e.g. locked,repeating", ""},
	{"M", "monitor", "NAME", "Monitor for wall/menu commands (default: all)", "monitors"},
	{"", "fit", "MODE", "Wallpaper fit: cover|contain|tile|fill", "fits"},
	{"", "set", "", "wall add: also show the (last) added wallpaper", ""},
	{"", "icon", "NAME", "Icon name or image path for favorites", ""},
	{"", "no-verify", "", "Skip Hyprland --verify-config before writing", ""},
	{"", "no-reload", "", "Do not reload Hyprland after changes", ""},
	{"", "root", "DIR", "Hyperspace tree (default: autodetect)", "dirs"},
	{"", "target", "DIR", "Config base dir (default: $XDG_CONFIG_HOME)", "dirs"},
	{"", "home", "DIR", "Treat DIR as $HOME (sandbox, never reloads)", "dirs"},
	{"c", "config", "FILE", "Config file (default: ~/.config/hyperspace/config)", "files"},
	{"", "no-color", "", "Disable colors (also: NO_COLOR=1)", ""},
	{"", "color", "WHEN", "auto|always|never", "color"},
	{"h", "help", "", "Show help (also per command)", ""},
	{"V", "version", "", "Print version", ""},
}

// Ctx carries the parsed flags and the resolved environment.
type Ctx struct {
	Env   *core.Env
	Opt   core.Options
	Flags map[string]string // long name → value ("1" for switches)
	Cmd   *Command
}

// Has reports whether a switch was given.
func (c *Ctx) Has(long string) bool { _, ok := c.Flags[long]; return ok }

// Get returns a flag value.
func (c *Ctx) Get(long string) string { return c.Flags[long] }

var commands []*Command

func register(cs ...*Command) { commands = append(commands, cs...) }

func findCommand(name string) *Command {
	for _, c := range commands {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func isNumber(s string) bool { _, err := strconv.ParseFloat(s, 64); return err == nil }

// parse splits argv into flags, the command and its arguments.
func parse(argv []string) (map[string]string, string, []string, error) {
	fl := map[string]string{}
	var cmd string
	var args []string
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			args = append(args, argv[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' || isNumber(a) {
			if cmd == "" {
				cmd = a
			} else {
				args = append(args, a)
			}
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		var f *Flag
		for j := range flags {
			if (strings.HasPrefix(a, "--") && flags[j].Long == name) || (!strings.HasPrefix(a, "--") && flags[j].Short == name && name != "") {
				f = &flags[j]
				break
			}
		}
		if f == nil {
			// commands that take free text (bind commands, option values) keep it
			if c := findCommand(cmd); c != nil && c.FreeArgs {
				args = append(args, a)
				continue
			}
			return nil, "", nil, fmt.Errorf("unknown option '%s' (see 'hyperspace help')", a)
		}
		if f.Arg != "" && !hasVal {
			if i+1 >= len(argv) {
				return nil, "", nil, fmt.Errorf("--%s needs a value", f.Long)
			}
			i++
			val = argv[i]
		}
		if f.Arg == "" {
			val = "1"
		}
		fl[f.Long] = val
	}
	return fl, cmd, args, nil
}

// Main runs the CLI and returns the exit code.
func Main(argv []string) int {
	fl, cmd, args, err := parse(argv)
	if err != nil {
		setupColor("auto", false)
		fail(err)
		return 2
	}
	opt := core.DefaultOptions()
	if v, ok := fl["config"]; ok {
		opt.ConfigFile = v
	}
	if err := core.LoadConfig(&opt); err != nil {
		setupColor("auto", false)
		fail(err)
		return 1
	}
	// flags win over the config file
	_, opt.DryRun = fl["dry-run"]
	_, opt.JSON = fl["json"]
	_, opt.Quiet = fl["quiet"]
	_, opt.Yes = fl["yes"]
	if _, ok := fl["link"]; ok {
		opt.Mode = "link"
	}
	if _, ok := fl["copy"]; ok {
		opt.Mode = "copy"
	}
	if _, ok := fl["no-backup"]; ok {
		opt.Backup = false
	}
	if _, ok := fl["no-verify"]; ok {
		opt.Verify = false
	}
	if _, ok := fl["no-reload"]; ok {
		opt.AutoReload = false
	}
	for k, p := range map[string]*string{"root": &opt.Root, "target": &opt.Target, "home": &opt.Home} {
		if v, ok := fl[k]; ok {
			*p = v
		}
	}
	color := opt.Color
	if v, ok := fl["color"]; ok {
		color = v
	} else if _, ok := fl["no-color"]; ok {
		color = "never"
	} else if os.Getenv("NO_COLOR") != "" || opt.JSON {
		color = "never"
	}
	setupColor(color, true)
	ui.Quiet = opt.Quiet

	if _, ok := fl["version"]; ok {
		cmd = "version"
	}
	if _, ok := fl["help"]; ok {
		if cmd != "" && cmd != "help" {
			args = []string{cmd}
		}
		cmd = "help"
	}
	if cmd == "" {
		if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
			cmd = "tui"
		} else {
			cmd = "help"
		}
	}
	c := findCommand(cmd)
	if c == nil {
		fail(fmt.Errorf("unknown command '%s' (see 'hyperspace help')", cmd))
		return 1
	}
	ctx := &Ctx{Opt: opt, Flags: fl, Cmd: c}
	if !c.NoEnv {
		env, err := core.Resolve(opt)
		if err != nil {
			fail(err)
			return 1
		}
		ctx.Env = env
	}
	if err := c.Run(ctx, args); err != nil {
		var ec exitCode
		if errors.As(err, &ec) {
			return int(ec)
		}
		fail(err)
		return 1
	}
	return 0
}

// exitCode ends the command with a status but no message.
type exitCode int

func (e exitCode) Error() string { return "exit " + strconv.Itoa(int(e)) }

func setupColor(when string, _ bool) {
	switch when {
	case "always":
		ui.Color = true
	case "never":
		ui.Color = false
	default:
		ui.Color = os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && term.IsTerminal(int(os.Stdout.Fd()))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, ui.RedBold("hyperspace:")+" "+err.Error())
}

func printJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// confirm asks a yes/no question unless -y or -n.
func (c *Ctx) confirm(q string) error {
	if c.Opt.Yes || c.Opt.DryRun {
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("refusing to proceed without a terminal; pass -y")
	}
	fmt.Print(q + " [y/N] ")
	var a string
	fmt.Scanln(&a)
	if strings.HasPrefix(strings.ToLower(a), "y") {
		return nil
	}
	return errors.New("aborted")
}

func needArgs(args []string, n int, usage string) error {
	if len(args) < n {
		return fmt.Errorf("usage: hyperspace %s", usage)
	}
	return nil
}
