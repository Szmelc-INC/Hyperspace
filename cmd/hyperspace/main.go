// Command hyperspace manages the Hyperspace Hyprland environment: configs,
// modular Hyprland settings, profiles, snapshots, sessions and packages.
package main

import (
	"os"

	"github.com/sernik77/hyperspace/internal/cli"
	"github.com/sernik77/hyperspace/internal/core"
	"github.com/sernik77/hyperspace/internal/tui"
)

var version = ""

func main() {
	if version != "" {
		core.Version = version
	}
	cli.TUI = tui.Run
	os.Exit(cli.Main(os.Args[1:]))
}
