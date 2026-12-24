package cli

import (
	"fmt"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

var groupOrder = []string{"Interface", "Components", "Hyprland", "Profiles & state", "System", "Meta"}

func helpHead() {
	fmt.Printf("%s %s — all-in-one Hyprland environment\n\n", ui.Badge("HYPERSPACE"), ui.Dim("v"+core.Version))
}

func sec(s string) { fmt.Println(ui.Acc(s)) }

func row(a, b string, w int) { fmt.Printf("  %s %s\n", ui.Pad(ui.Bold(a), w), b) }

func flagLabel(f Flag) string {
	s := "    --" + f.Long
	if f.Short != "" {
		s = "-" + f.Short + ", --" + f.Long
	}
	if f.Arg != "" {
		s += " " + f.Arg
	}
	return s
}

func usage() {
	helpHead()
	sec("USAGE")
	fmt.Println("  hyperspace [command] [options] [args...]")
	fmt.Println("  " + ui.Dim("no command in a terminal opens the TUI; 'hyperspace help <command>' for details"))
	fmt.Println()
	sec("COMMANDS")
	for _, g := range groupOrder {
		fmt.Println("  " + ui.Dim(strings.ToUpper(g)))
		for _, c := range commands {
			if c.Group != g {
				continue
			}
			row(strings.TrimSpace(c.Name+" "+c.Args), c.Short, 30)
		}
	}
	fmt.Println()
	sec("OPTIONS")
	for _, f := range flags {
		row(flagLabel(f), f.Desc, 30)
	}
	fmt.Println()
	sec("MODULES")
	fmt.Println("  " + strings.Join(core.ModuleNames(), " "))
	fmt.Println()
	sec("CONFIG FILE")
	fmt.Println("  " + ui.Dim("~/.config/hyperspace/config — root, target, mode = copy|link, backup, verify, autoreload,"))
	fmt.Println("  " + ui.Dim("editor, tui_tab, color = auto|always|never, color.accent = #105c5c, color.danger = …"))
}

func cmdHelp(c *Ctx, args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	cmd := findCommand(args[0])
	if cmd == nil || cmd.Name == "__complete" {
		return fmt.Errorf("no help for '%s'", args[0])
	}
	if cmd.Name == "help" || cmd.Name == "version" {
		usage()
		return nil
	}
	helpHead()
	sec(strings.TrimSpace(cmd.Name + " " + cmd.Args))
	fmt.Println("  " + cmd.Short)
	if cmd.Long != "" {
		for _, l := range strings.Split(strings.TrimRight(cmd.Long, "\n"), "\n") {
			fmt.Println("  " + l)
		}
	}
	if len(cmd.Subs) > 0 {
		fmt.Println()
		sec("ACTIONS")
		for _, s := range cmd.Subs {
			row(strings.TrimSpace(cmd.Name+" "+s.Name+" "+s.Args), s.Short, 40)
		}
	}
	fmt.Println()
	fmt.Println(ui.Dim("  Global options: see 'hyperspace help'."))
	return nil
}
