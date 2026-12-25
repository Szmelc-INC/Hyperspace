# Hyperspace

[![CI](https://github.com/Szmelc-INC/Hyperspace/actions/workflows/ci.yml/badge.svg)](https://github.com/Szmelc-INC/Hyperspace/actions/workflows/ci.yml)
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
- **One theme for everything.** Pick a palette (8 built in, your own, or
  generated from a wallpaper with matugen) and waybar, rofi, dunst,
  wlogout, fuzzel, hyprlock, kitty (incl. the diff kitten), tmux, mpv,
  GTK 3/4 apps (Thunar), Qt apps via qt5ct/qt6ct (FeatherPad), btop, cava, ls/eza (dircolors) and the
  Hyprland borders change together.
- **Wallpapers per monitor.** Images and folder slideshows through
  hyprpaper, videos and gifs through mpvpaper, a rofi picker with
  thumbnails.
- **Notifications, bar layouts, control panel.** Do not disturb, history
  and dunst settings; switchable waybar layouts; a rofi panel (`SUPER+H`)
  with favorites and presets (theme + bar + wallpapers + notifications).
- **Snapshots, sessions, packages.** Automatic backups before anything is
  replaced; save and relaunch the open windows; install missing programs
  through `pkexec`.

## Install

```sh
# Arch
git clone https://github.com/Szmelc-INC/Hyperspace && cd hyperspace
makepkg -si

# Nix
nix run github:Szmelc-INC/Hyperspace
nix profile install github:Szmelc-INC/Hyperspace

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
| **1 Components** | hypr, waybar, dunst, rofi, wlogout, fuzzel, kitty, tmux, mpv, featherpad, thunar, gtk3, gtk4, qt5ct, qt6ct, btop, cava, dircolors, clip, wallpapers: repo vs live, install, sync, diff, reload |
| **2 Packages** | programs the configs call, install (`pkexec pacman` / paru / yay), uninstall, extra packages |
| **3 Binds** | key bindings: add, edit, on/off, reorder, run now, conflict detection |
| **4 Settings** | `hl.config` options; `A` lists every option the installed Hyprland knows, with types |
| **5 Displays** | monitors, input devices, touchpad gestures |
| **6 Startup** | `$variables`, environment variables, autostart commands |
| **7 Rules** | window, workspace and layer rules |
| **8 Look** | bezier curves and animations |
| **9 Profiles** | profiles (save, apply, switch, edit, diff, copy, export) and snapshots (restore) |
| **0 Sessions** | saved window layouts, relaunch missing apps on their workspaces |
| **History** | config history: versions of every tracked file, diff against live, restore (`tab` or `hyperspace tui history`) |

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
| Profiles & state | `history list\|log\|show\|diff\|restore\|snap\|watch\|service\|track\|untrack\|roots\|du\|check\|prune\|forget\|export\|import` · `profile list\|save\|update\|apply\|switch\|diff\|status\|show\|current\|note\|rename\|copy\|rm\|export\|import` · `backup` · `backups` · `restore <id>` · `prune [keep]` · `session list\|save\|show\|restore\|rm` |
| Desktop | `random roll\|undo\|again\|show\|keep\|list` · `theme show\|list\|use\|apply\|set\|new\|edit\|from-image\|rm\|roles` · `wall show\|set\|pick\|random\|clear\|list\|restore\|stop` · `notify status\|pause\|resume\|toggle\|history\|pick\|pop\|close\|clear\|test\|set\|get\|unset\|rules\|rule\|waybar` · `bar show\|use\|edit\|reload` · `fav list\|add\|rm\|run` · `preset list\|show\|apply\|save\|rm` · `menu [name]` · `desk show\|get\|set\|unset\|apply\|path\|edit` |
| System | `wizard` · `pkg list\|missing\|install\|remove\|add\|forget\|info` |
| Meta | `completion bash\|zsh\|fish` · `version` · `help [command]` |

Quote a bind command that has its own flags as one argument —
`exec_cmd 'grep -n foo'` — otherwise `-n` is read as `--dry-run`.

Options: `-n/--dry-run`, `-j/--json`, `-q/--quiet`, `-y/--yes`, `--link`,
`--copy`, `--no-backup`, `--from SRC`, `-p/--profile NAME`, `--repo`,
`-m/--note`, `-d/--desc`, `-o/--opts`, `-M/--monitor NAME`, `--fit MODE`, `--icon NAME`, `--no-verify`, `--no-reload`,
`--root`, `--target`, `--home DIR` (sandbox: never touches the running
session), `-c/--config`, `--no-color`, `--color WHEN`. `hyperspace help
<command>` shows details. Completions for bash, zsh and fish are installed
by the packages.

## Config history

Every change of a tracked config becomes a version, whoever made it: hyperspace, msh, or you saving in an
editor. Tracked by default: the live files of every module, `~/.config/hyperspace`, `~/.config/msh` and
`~/.zshrc`; add anything else with `hyperspace history track PATH`.

```sh
hyperspace history service enable     # watcher as a systemd user service (or: history watch)
hyperspace history                    # files with history, newest change first
hyperspace history log ~/.config/kitty/kitty.conf
hyperspace history diff ~/.config/kitty/kitty.conf 2      # version 2 vs the live file
hyperspace history restore ~/.config/kitty/kitty.conf 2   # the current state stays as a version
hyperspace history export configs.tar.gz && hyperspace history import configs.tar.gz
hyperspace history du                 # what takes space; history prune -y frees it
```

Versions are numbered from the newest (1) or picked by sha prefix. **Nothing is deleted on its own:** the
newest `history_keep` (10) versions of each file are always kept, older ones become prune candidates only
after `history_days` (30), and go only with `history prune -y` (or `history forget FILE -y`). When the store
passes `history_alert_mb` (256) a desktop notification says what takes the space (at most once a day; the
watcher checks on every rescan, `history check` on demand). Binary files, files over 2 MiB, `.git`, caches,
logs, swap and backup files (`*~`, `*.swp`, `*.bak`) are skipped. So are git checkouts below a tracked directory (plugin managers clone into `~/.config`: tmux, zinit,
nvim) — they have their own history; `history track DIR` on such a checkout versions it anyway. Objects are content-addressed and
gzip'd, so unchanged files cost nothing. A restore of a module's file reloads that module.

The TUI's **History** tab (after Sessions: `tab`, `:history` or `hyperspace tui history`) lists the files
with history, newest change first, with their version count and age; `enter` opens a file's versions
(`#`, sha, time, size, source, note, deleted ones marked) and the details pane shows the selected version's
diff against the live file. Its title shows whether the watcher service is active (start it with
`hyperspace history service enable`). Keys: `enter` versions / scroll the diff · `esc` back to the files ·
`r` restore the selected version (after a confirmation; the owning module is reloaded) · `v` view its
content · `s` snap the tracked files now · `a` track a path · `/` filter. Paths added with `history track`
are watched and snapped at once by a running watcher.

## Random looks

`hyperspace random` rolls random values for a curated set of look-and-feel options — gaps, border size and
gradients (theme colors or random hues, never purple), rounding, opacity, dimming, blur, shadows,
animations — within safe ranges; input, monitors and keyboard are never touched. Before anything changes,
every module's live files and the desktop state are snapshotted, so nothing is lost.

```sh
hyperspace random                 # 6 random options (--count N, --all, --wild adds layout & co.)
hyperspace random --theme --wall  # also a random theme and wallpaper
hyperspace random --seed 421337   # repeat a roll you liked
hyperspace random again           # undo the last roll, roll again
hyperspace random undo            # exactly the look you had before
hyperspace random keep cozy       # save the current look as a profile
hyperspace -n random --all        # show a roll without applying it; -p NAME rolls into a profile
hyperspace random list            # every option a roll may touch, its range and current value
```

## The desktop layer

Colors, wallpapers, the bar layout, dunst settings and favorites live in one
state file, `~/.config/hyperspace/desktop.conf`. Hyperspace renders it into
small include files that the shipped configs import, so a theme change never
rewrites your main configs:

| Component | Imports (rendered) |
|-----------|--------------------|
| waybar | `colors.css` (`@define-color` per role), `layout.jsonc` (active layout) |
| rofi | `colors.rasi` (themes, menus, wifi/bluetooth/power menus) |
| dunst | `dunstrc.d/10-hyperspace-colors.conf`, `dunstrc.d/20-hyperspace.conf` (settings) |
| wlogout | `colors.css` |
| fuzzel | `fuzzel_theme.ini` |
| hyprlock | `hyprlock/colors.conf` (non-color variables such as fonts are kept) |
| kitty | `colors.conf` (UI, tabs, marks, ANSI 0–15; reloaded with SIGUSR1), `diff.conf` (diff kitten) |
| tmux | `colors.conf` (status line, borders, modes; `tmux source-file` when a server runs) |
| mpv | `colors.conf` (OSD, via `include=`), `script-opts/osc.conf`, `script-opts/console.conf` |
| FeatherPad | `fp_dark_syntax_colors.conf` (window colors come from qt6ct) |
| GTK 3 (Thunar) | `gtk-3.0/hyperspace.css` (named colors + `.thunar` rules), imported by `gtk.css` |
| GTK 4 | `gtk-4.0/hyperspace.css` (libadwaita named colors and CSS variables) |
| qt5ct / qt6ct | `colors/hyperspace.conf`; an existing `qt5ct.conf`/`qt6ct.conf` gets `color_scheme_path` pointed at it (nothing else changes) |
| btop | `themes/hyperspace.theme`; an existing `btop.conf` gets `color_theme = "hyperspace"` |
| cava | `themes/hyperspace` (gradient from the accent to the highlight, terminal background); an existing `config` gets `theme = 'hyperspace'` in `[color]`; `SIGUSR2` reloads the colors |
| ls / eza | `dircolors/hyperspace` (24-bit LS_COLORS: dirs = accent, executables = ok, archives = warn, keys = danger, media = highlight); Modern Shell evals it in new shells (`exec zsh`) |
| hyprpaper | `hyprpaper.conf` |
| Hyprland | `general.col.*` / shadow in `settings.lua`, verified like every edit |

`status`, `diff` and `sync` ignore rendered files; `install` and
`profile apply` re-render them from the state.

```sh
hyperspace theme list                                  # preview swatches; ● = active
hyperspace theme use szmelc                            # every component at once
hyperspace theme set accent '#105c5c'                  # edits the active theme (built-ins are copied first)
hyperspace theme from-image ~/Pictures/Wallpapers/x.png  # matugen → theme "wallpaper"
hyperspace wall set ~/Videos/loop.mp4 --monitor DP-2   # video on one monitor (mpvpaper)
hyperspace wall set ~/Pictures/Wallpapers --fit cover  # folder = slideshow on all monitors
hyperspace desk set 'wall.*.timeout' 300                # slide interval
hyperspace wall add ~/Downloads/*.gif 'https://youtu.be/…' --set  # copy/download into the library, show the last
hyperspace wall set https://example.com/space.png      # URLs are downloaded first (yt-dlp for pages)
hyperspace wall pick                                   # rofi grid with thumbnails
hyperspace notify toggle                               # do not disturb
hyperspace notify set urgency_low.timeout 3            # dunst setting, reloaded live
hyperspace bar use minimal                             # full | minimal | classic | your own
hyperspace preset save evening theme wall && hyperspace preset apply focus
hyperspace fav add btop kitty -e btop -d "System monitor" --icon utilities-system-monitor
hyperspace menu                                        # the rofi panel
```

Themes are `key = value` files of semantic roles (`hyperspace theme
roles`): `bg bg_alt surface line fg fg_dim accent on_accent accent_text
accent_alt highlight on_highlight danger on_danger danger_text warn ok
border_a border_b border_inactive shadow opacity bar_opacity border_angle`,
plus the terminal palette `term_cursor term_selection term_black … term_white
term_bright_black … term_bright_white`. Only `bg`, `fg` and `accent` are
required; the rest fall back (terminal colors to the semantic roles: red →
`danger_text`, green → `ok`, blue → `accent_text`, bright black → `fg_dim`,
bright → normal). Built-ins: `midnight` (the original look, default),
`szmelc`, `glacier` (cold steel greys, ice-blue accent), `catppuccin-mocha`,
`gruvbox-dark`, `tokyo-night`, `nord`, `mono`.

tmux loads `~/.tmux.conf` first and `~/.config/tmux/tmux.conf` after it, so
the tmux module only sets the look and leaves your keys alone. GTK and Qt apps
read their colors at start: restart them after a theme change. Qt apps need
`QT_QPA_PLATFORMTHEME=qt6ct` (or qt5ct; the qt6ct plugin answers to both) and no
Kvantum: the shipped `QT_STYLE_OVERRIDE=kvantum` entry is off (`skip`), turn it
back on with `hyperspace hypr toggle env QT_STYLE_OVERRIDE` (Kvantum then
replaces the palette). The palette is kept to one accent
hue plus the theme's ok/warn/danger; nothing in the renders is rainbow.

kitty's own settings stay in `kitty.conf`; machine-local overrides go to
`~/.config/kitty/local.conf` (optional, never shipped). `search.py` is the
search kitten from trygveaa/kitty-kitten-search (GPLv3, header kept). Presets: `original`
(midnight + classic bar), `midnight`, `szmelc`, `focus`.

Binds: `SUPER+H` panel, `SUPER+SHIFT+W` wallpaper picker, `SUPER+N` do not
disturb, `SUPER+SHIFT+N` notification center, ``CTRL+` `` last notification.
The bar's `󰣇` button opens the panel (hover it for theme and wallpaper
buttons); its bell shows the history count and toggles do not disturb.
Autostart runs `hyperspace wall restore`, which starts hyprpaper and one
mpvpaper per video monitor.

The TUI has the same as palette commands: `:theme`, `:preset`, `:bar`,
`:wall`, `:dnd`, `:panel`.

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
| Config history | `~/.local/share/hyperspace/history/` (`index.jsonl`, `objects/`, `tracked`) |
| Desktop state | `~/.config/hyperspace/desktop.conf` |
| Your themes / presets | `~/.config/hyperspace/themes/<name>.conf`, `~/.config/hyperspace/presets/<name>.conf` |
| Built-in themes / presets | `assets/themes/`, `assets/presets/` (`/usr/share/hyperspace/assets/…` when installed) |
| Video wallpaper players | `~/.local/state/hyperspace/mpvpaper/<monitor>.pid` |
| Thumbnails | `~/.cache/hyperspace/` |

## Known issues in the shipped configs

`hyperspace wizard` reports these; they are kept so the configs stay faithful
to the live desktop they came from:

- `hyprlock.conf` calls `hypr/hyprlock/check-capslock.sh` and `status.sh`, which don't exist.
- `binds.lua` uses absolute `/home/silverx/...` paths (jcode hotkey scripts).
- `hyprlock/colors.conf` and `fuzzel_theme.ini` used to come from matugen; they are rendered by
  `hyperspace theme` now (the first render snapshots the old file). Use `theme from-image` instead.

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
