# Hyperspace

[![CI](https://github.com/sernik77/hyperspace/actions/workflows/ci.yml/badge.svg)](https://github.com/sernik77/hyperspace/actions/workflows/ci.yml)
![Hyprland](https://img.shields.io/badge/Hyprland-0.57%2B%20(Lua)-105c5c)
![Shell](https://img.shields.io/badge/shell-bash-105c5c)
![Arch](https://img.shields.io/badge/Arch-PKGBUILD-c0c0c0)
![Nix](https://img.shields.io/badge/Nix-flake-c0c0c0)
[![License: MIT](https://img.shields.io/badge/license-MIT-7fffd4)](LICENSE)

All-in-one Hyprland environment: the configs of a working desktop plus the
tools around them, managed by one CLI, `hyperspace`.

The configs are a byte-identical snapshot of a live setup (Hyprland 0.57 with
the Lua config format), so what is in `config/` is what actually runs.

## What's inside

| Module       | Source                | Installs to                 | Contents |
|--------------|-----------------------|-----------------------------|----------|
| `hypr`       | `config/hypr`         | `~/.config/hypr`            | `hyprland.lua`, `hyprlock.conf` + colors, `hyprpaper.conf`, `scripts/screenshotd` |
| `waybar`     | `config/waybar`       | `~/.config/waybar`          | bar config, `style.css`, power menu, workspace scripts |
| `dunst`      | `config/dunst`        | `~/.config/dunst`           | `dunstrc` |
| `rofi`       | `config/rofi`         | `~/.config/rofi`            | launcher, 9 themes, power/wifi/bluetooth menus |
| `wlogout`    | `config/wlogout`      | `~/.config/wlogout`         | layout and style |
| `fuzzel`     | `config/fuzzel`       | `~/.config/fuzzel`          | config and theme (used by `clip`) |
| `clip`       | `bin/clip`            | `~/.local/bin/clip`         | clipboard history picker (cliphist + fuzzel) |
| `wallpapers` | `assets/wallpapers`   | `~/Pictures/Wallpapers`     | wallpaper used by hyprpaper |

Autostart (from `hyprland.lua`): waybar, dunst, hyprpaper, polkit-gnome.

## Install

```sh
# Arch
git clone https://github.com/sernik77/hyperspace && cd hyperspace
makepkg -si

# Nix
nix run github:sernik77/hyperspace -- doctor
nix profile install github:sernik77/hyperspace

# From a checkout, no install
./bin/hyperspace help
```

## Usage

```sh
hyperspace doctor              # programs, Hyprland version, dead paths in configs
hyperspace status              # repo vs live, per module
hyperspace diff waybar         # what differs
hyperspace install -n          # dry run
hyperspace install             # deploy everything (backs up what it replaces)
hyperspace install --link hypr # symlink into the repo, edits land in git
hyperspace reload              # hyprctl reload, waybar SIGUSR2, dunstctl reload
hyperspace sync                # pull live edits back into the repo
hyperspace backups             # list snapshots
hyperspace restore <id>        # roll back
```

| Command | What it does |
|---------|--------------|
| `list` | Modules, file counts, targets (`--json`) |
| `status [mods]` | In sync / modified / missing / linked per module (`--json`, exit 1 on drift) |
| `diff [mods]` | Unified diff repo → live |
| `install [mods]` | Copy (or `--link`) repo files to targets, snapshot first, asks unless `-y` |
| `sync [mods]` | Copy live versions of tracked files into the repo, list untracked ones |
| `backup [mods]` / `backups` / `restore <id>` | Snapshots in `~/.local/state/hyperspace/backups` |
| `doctor` | Required programs, Hyprland ≥ 0.57, missing paths referenced by configs (`--json`) |
| `reload [mods]` | Reload running components |
| `completion bash\|zsh\|fish` | Shell completion script |

Options: `-n/--dry-run`, `-j/--json`, `-q/--quiet`, `-y/--yes`, `--link`, `--copy`,
`--no-backup`, `--root DIR`, `--target DIR`, `--home DIR` (sandbox), `-c/--config FILE`,
`--no-color` (or `NO_COLOR=1`), `--color auto|always|never`. `hyperspace help <command>`
shows per-command help.

### Config file

`~/.config/hyperspace/config` (plain `key = value`, never sourced). See
[`examples/config`](examples/config).

```ini
root   = ~/Projects/hyperspace   # git checkout, needed for `sync` with a packaged install
target = ~/.config
mode   = copy                    # or link
backup = true
color  = auto
```

## Keybinds (SUPER = mainMod)

| Keys | Action |
|------|--------|
| `SUPER+Q` | kitty |
| `SUPER+E` | thunar |
| `SUPER+R` | rofi launcher |
| `SUPER+C` | close window |
| `SUPER+V` | toggle floating |
| `SUPER+SHIFT+V` | clipboard history (`clip pick`) |
| `SUPER+P` / `SUPER+J` | pseudo-tile / toggle split |
| `SUPER+arrows` | move focus |
| `SUPER+S` / `SUPER+SHIFT+S` | special workspace / move window there |
| `SUPER+M` | exit Hyprland |
| `Print` | region screenshot to clipboard |
| `SUPER+Print` | delayed (5 s) region screenshot |
| `ALT+F1` | OCR |
| media / brightness keys | wpctl, playerctl, brightnessctl |

## Known issues in the snapshot

`hyperspace doctor` reports these; they are kept as-is so the snapshot stays
faithful to the live system:

- `hyprlock.conf` calls `hypr/hyprlock/check-capslock.sh` and `status.sh`, which don't exist.
- `hyprlock/colors.conf` points at `~/Pictures/Wallpapers/random_wallpaper.png`, which doesn't exist.
- `hyprland.lua` and `hyprpaper.conf` use absolute `/home/silverx/...` paths
  (wallpaper, jcode hotkey scripts).

## Development

```sh
make test         # smoke tests in a throwaway $HOME
make lint         # bash -n + shellcheck
make completions  # regenerate completions/ after changing the CLI
nix develop       # shell with shellcheck, zsh, fish
```

## License

[MIT](LICENSE) © Szmelc.INC
