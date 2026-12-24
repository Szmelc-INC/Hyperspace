// Command hyperspace manages the Hyperspace Hyprland environment: configs,
// modular Hyprland settings, profiles, snapshots, sessions and packages.
package main

import (
	"os"

	"github.com/Szmelc-INC/Hyperspace/internal/cli"
	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/tui"
)

var version = ""

func main() {
	if version != "" {
		core.Version = version
	}
	cli.TUI = tui.Run
	os.Exit(cli.Main(os.Args[1:]))
}
