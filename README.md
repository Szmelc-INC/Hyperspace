# Hyperspace

[![CI](https://github.com/sernik77/hyperspace/actions/workflows/ci.yml/badge.svg)](https://github.com/sernik77/hyperspace/actions/workflows/ci.yml)
![Hyprland](https://img.shields.io/badge/Hyprland-0.57%2B%20(Lua)-105c5c)
![Go](https://img.shields.io/badge/Go-TUI%20%2B%20CLI-105c5c)
![Arch](https://img.shields.io/badge/Arch-PKGBUILD-c0c0c0)
![Nix](https://img.shields.io/badge/Nix-flake-c0c0c0)
[![License: MIT](https://img.shields.io/badge/license-MIT-7fffd4)](LICENSE)

All-in-one Hyprland environment: the configs of a working desktop and one
tool, `hyperspace`, to manage all of it — a **TUI** for everyday use and a
**CLI** for scripts.

- **Modular Hyprland config.** `hyprland.lua` is a tiny loader; binds,
  options, monitors, env, autostart, rules and animations are plain Lua data
  files that you, the TUI and the CLI all edit.
- **Safe edits.** Every Hyprland change is checked by `Hyprland
  --verify-config` in a staged copy first, snapshotted, written, then
  Hyprland reloads. A rejected change writes nothing.
- **Profiles.** Save the whole environment under a name, switch between
  profiles, edit a profile without touching the desktop, export/import it.
- **Snapshots, sessions, packages.** Automatic backups before anything is
  replaced; save and relaunch the open windows; install missing programs
  through `pkexec`.

## Install

```sh
# Arch
git clone https://github.com/sernik77/hyperspace && cd hyperspace
makepkg -si

# Nix
nix run github:sernik77/hyperspace
nix profile install github:sernik77/hyperspace

# From a checkout
make build && ./build/hyperspace
```

Then deploy the configs (everything they replace is snapshotted):

```sh
hyperspace install -n      # what would change
hyperspace install         # deploy, then: hyperspace reload
```

## The TUI

`hyperspace` with no arguments opens it (`hyperspace tui binds` opens a tab).

| Tab | What you manage |
|-----|-----------------|
| **1 Components** | hypr, waybar, dunst, rofi, wlogout, fuzzel, clip, wallpapers: repo vs live, install, sync, diff, reload |
| **2 Packages** | programs the configs call, install (`pkexec pacman` / paru / yay), uninstall, extra packages |
| **3 Binds** | key bindings: add, edit, on/off, reorder, run now, conflict detection |
| **4 Settings** | `hl.config` options; `A` lists every option the installed Hyprland knows, with types |
| **5 Displays** | monitors, input devices, touchpad gestures |
| **6 Startup** | `$variables`, environment variables, autostart commands |
| **7 Rules** | window, workspace and layer rules |
| **8 Look** | bezier curves and animations |
| **9 Profiles** | profiles (save, apply, switch, edit, diff, copy, export) and snapshots (restore) |
| **0 Sessions** | saved window layouts, relaunch missing apps on their workspaces |

Keys: `1`–`0` tabs · `j`/`k` move · `a` add · `e` edit · `space` on/off ·
`d` delete · `J`/`K` reorder · `/` filter · `:` command palette · `F1` help
for the tab (also inside dialogs) · `?` all keys · `L` back to the live
config · `q` quit. Mouse wheel and clicks work.

The badge in the top right says what the Hyprland tabs edit: **LIVE** (your
desktop), **PROFILE name** (`e` on a profile) or **REPO** (`--repo`).

## The CLI

```sh
hyperspace bind list                                   # every bind, variables expanded with --json
hyperspace bind add '$mainMod + T' exec_cmd kitty --hold -d "Kitty" -o locked
hyperspace bind toggle '$mainMod + T'                  # switch off without deleting
hyperspace bind run '$mainMod + R'                     # run its action now
hyperspace set general.gaps_in 6                       # verified by Hyprland, then reloaded
hyperspace set general.col.active_border '{ colors = { "rgba(105c5cff)" }, angle = 45 }'
hyperspace options blur                                # every option with type and current value
hyperspace hypr add env name=EDITOR value=nvim
hyperspace hypr add window-rules name=float-mpv 'match={ class = "^mpv$" }' float=true
hyperspace profile save work -m "two monitors"         # capture everything
hyperspace --profile work set general.gaps_in 12       # edit a profile, desktop untouched
hyperspace profile switch work                         # save the active profile, apply work
hyperspace session save music && hyperspace session restore music
hyperspace pkg missing && hyperspace pkg install
```

| Group | Commands |
|-------|----------|
| Interface | `tui [tab]` |
| Components | `list` · `status [mods]` · `diff [mods]` · `install [mods]` · `sync [mods]` · `edit [mod]` · `reload [mods]` |
| Hyprland | `bind list\|show\|add\|set\|rm\|toggle\|run\|move\|conflicts\|dispatchers` · `set` · `get` · `unset` · `options` · `hypr list\|show\|add\|set\|rm\|toggle\|move\|verify\|fmt\|files\|upgrade\|cat` |
| Profiles & state | `profile list\|save\|update\|apply\|switch\|diff\|status\|show\|current\|note\|rename\|copy\|rm\|export\|import` · `backup` · `backups` · `restore <id>` · `prune [keep]` · `session list\|save\|show\|restore\|rm` |
| System | `doctor` · `pkg list\|missing\|install\|remove\|add\|forget\|info` |
| Meta | `completion bash\|zsh\|fish` · `version` · `help [command]` |

Quote a bind command that has its own flags as one argument —
`exec_cmd 'grep -n foo'` — otherwise `-n` is read as `--dry-run`.

Options: `-n/--dry-run`, `-j/--json`, `-q/--quiet`, `-y/--yes`, `--link`,
`--copy`, `--no-backup`, `--from SRC`, `-p/--profile NAME`, `--repo`,
`-m/--note`, `-d/--desc`, `-o/--opts`, `--no-verify`, `--no-reload`,
`--root`, `--target`, `--home DIR` (sandbox: never touches the running
session), `-c/--config`, `--no-color`, `--color WHEN`. `hyperspace help
<command>` shows details. Completions for bash, zsh and fish are installed
by the packages.

## How the Hyprland config is laid out

```
~/.config/hypr/
├── hyprland.lua            entry point: runs hyperspace/loader.lua
├── user.lua                your free-form Lua, runs last
└── hyperspace/
    ├── loader.lua          shipped with hyperspace (hyperspace hypr upgrade)
    ├── vars.lua            { name = "terminal", value = "kitty" }  →  "$terminal"
    ├── monitors.lua        hl.monitor(entry)
    ├── env.lua             hl.env(name, value)
    ├── autostart.lua       run once at login
    ├── settings.lua        hl.config({ general = { gaps_in = 2, … } })
    ├── look.lua            curves and animations
    ├── input.lua           devices and gestures
    ├── binds.lua           { keys = "$mainMod + Q", dsp = "exec_cmd", arg = "$terminal", desc = "Terminal" }
    └── rules.lua           window / workspace / layer rules
```

Data files hold only literals, so they stay readable and diff cleanly.
`skip = true` switches an entry off, `desc = "…"` documents it (bind
descriptions show up in `hyprctl binds`). Functions, submaps and event
handlers go in `user.lua`. `tests/hlmock.lua` proves the modular config
makes exactly the same Hyprland calls as the original monolithic file.

## Config file

`~/.config/hyperspace/config` (plain `key = value`, never sourced). See
[`examples/config`](examples/config): `root`, `target`, `mode`, `backup`,
`verify`, `autoreload`, `editor`, `tui_tab`, `color`, and the palette
(`color.accent = #105c5c`, `color.danger = #750f0f`, …).

## Where things are stored

| What | Where |
|------|-------|
| Profiles | `~/.local/share/hyperspace/profiles/<name>/` (`profile.json` + `files/<module>/`) |
| Sessions | `~/.local/share/hyperspace/sessions/<name>.json` |
| Extra packages | `~/.local/share/hyperspace/packages` |
| Snapshots | `~/.local/state/hyperspace/backups/<id>/` (files under their absolute paths) |

## Known issues in the shipped configs

`hyperspace doctor` reports these; they are kept so the configs stay faithful
to the live desktop they came from:

- `hyprlock.conf` calls `hypr/hyprlock/check-capslock.sh` and `status.sh`, which don't exist.
- `hyprlock/colors.conf` points at `~/Pictures/Wallpapers/random_wallpaper.png`, which doesn't exist.
- `binds.lua` and `hyprpaper.conf` use absolute `/home/silverx/...` paths (wallpaper, jcode hotkey scripts).

Session restore launches missing apps on their saved workspaces; it does not
move windows that are already open.

## Development

```sh
make build        # build/hyperspace
make test         # Go tests (incl. headless TUI), Lua equivalence, smoke tests in a throwaway $HOME
make lint         # gofmt, go vet, shellcheck
make completions  # regenerate completions/ after changing the CLI
make vendor-hash  # update flake.nix after changing go.mod
nix develop       # shell with go, lua, shellcheck, zsh, fish
```

Architecture notes for AI assistants: [LLM.md](LLM.md).

## License

[MIT](LICENSE) © Szmelc.INC
