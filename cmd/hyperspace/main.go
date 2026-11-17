// Command hyperspace manages the Hyperspace Hyprland environment: configs,
// modular Hyprland settings, profiles, snapshots, sessions and packages.
package main

import (
	"os"

	"github.com/sernik77/hyperspace/internal/cli"
	"github.com/sernik77/hyperspace/internal/core"
)

var version = ""

func main() {
	if version != "" {
		core.Version = version
	}
	os.Exit(cli.Main(os.Args[1:]))
}
