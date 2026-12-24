# Hyperspace — notes for AI assistants

One Go binary (`cmd/hyperspace`) manages a Hyprland desktop: config modules,
a modular Hyprland 0.57+ Lua config, profiles, snapshots, window sessions and
packages. TUI (bubbletea/lipgloss/glamour) and CLI share one engine.

## Layout

| Path | Role |
|------|------|
| `internal/core` | `Env` (paths, config file), `Modules`, file state, install/sync/diff (`Plan`/`Apply`), snapshots, profiles, packages, wizard |
| `internal/luadata` | parser + deterministic writer for Lua literal data (`return { … }`); keeps key order and number spelling (`0xee031111`) |
| `internal/hypr` | data-file model (`Config`, `Collections`, settings flattening), option catalog from `/usr/share/hypr/stubs/hl.meta.lua`, `Verify` (staged `Hyprland --verify-config`), hyprctl helpers |
| `internal/hypr/assets/loader.lua` | embedded loader; must equal `config/hypr/hyperspace/loader.lua` (tests check) |
| `internal/session` | capture `hyprctl clients -j` + `/proc/<pid>/cmdline`; restore via `hyprctl dispatch 'hl.dsp.exec_cmd(cmd, { workspace = "N silent" })'` |
| `internal/cli` | command registry → help screens and bash/zsh/fish completions (`__complete <kind>` for dynamic values); `CommitHypr` is the one save path |
| `internal/tui` | model (`tui.go`), rows per tab (`rows.go`), actions (`actions.go`), modals (`modal.go`), help/details markdown (`help.go`), palette-based styles (`styles.go`) |
| `internal/desk` | desktop layer: `KV` state file (`desktop.conf`), themes (`Roles` = the contract between theme files and renderers), renderers (`Render` → `Output{Module, Rel, Content}`), wallpapers (hyprpaper IPC, mpvpaper pidfiles), dunstctl wrappers, presets, favorites, rofi runner |
| `internal/cli/desk_apply.go` | `ApplyDesk`: write changed renders, Hyprland colors via `CommitHypr`, reload, walls; `RerenderDesk` after install/profile apply |
| `internal/ui` | Szmelc palette (`ui.P`, configurable via `color.*` keys) and CLI print helpers |
| `config/`, `assets/`, `bin/clip` | the shipped configs (module sources) |
| `tests/smoke.sh` | CLI tests in a `--home` sandbox (never reloads anything) |
| `tests/hlmock.lua` | records `hl.*` calls; `make test-equiv` diffs legacy vs modular |

## Invariants

- Data files contain literals only. Anything dynamic belongs in `user.lua`.
- Meta keys in entries: `skip` (loader ignores the entry), `desc` (note;
  bind description). Native `enabled` fields (animations, rules) are not meta.
- `$name` in data strings expands to `vars.lua` values, only for defined
  names (`$(cmd)` and `$HOME` stay literal).
- Every hypr write goes through `cli.CommitHypr`: snapshot (live only) →
  `Config.Save(verify)` (staged copy + Hyprland check; nothing written on
  failure) → `hyprctl reload` (live, not in `--home` sandbox) or profile touch.
- A snapshot keeps the oldest copy of each file (`Snapshot.Add` skips files
  already saved), so a TUI session snapshot holds the pre-session state.
- `--home` = sandbox: `Env.Sandbox`, no reloads, no pkexec, no dispatch.
- Never use sudo; package installs use `pkexec pacman` or paru/yay `--sudo pkexec`.
- Colors: accent `#105c5c` as fill with white text, `#1f8a8a` for text,
  danger `#750f0f`/`#b83a3a`, silver `#c0c0c0`, aquamarine `#7fffd4` sparingly,
  neutral grey surfaces.

- Rendered files are listed in `core.Generated`; status/diff/sync skip
  them and install only creates missing ones (then re-renders). The repo
  copies are the default render (theme midnight): `go test ./internal/desk`
  checks them, `UPDATE_GOLDEN=1 go test ./internal/desk` rewrites them.
- The default theme must equal the shipped Hyprland border colors
  (`TestDefaultThemeMatchesHyprSettings`), so applying it is a no-op.
- Never type Nerd Font glyphs from the BMP private-use area (U+E000–F8FF)
  into files by hand through tools that may drop them; write them by
  codepoint (`\uf0f3` in Go, `chr()` in a script) and check the bytes.
- mpvpaper/hyprpaper/dunstctl/rofi/kitty are never touched in a `--home` sandbox.
- Reload after a theme render: waybar SIGUSR2, dunst `dunstctl reload`,
  kitty SIGUSR1, tmux `source-file`, cava SIGUSR2 (colors only) (`Env.Reload` + the list in `ApplyDesk`).
- `Desk.PatchOutputs`: files the apps own (`qt5ct.conf`, `qt6ct.conf`,
  `btop.conf`, cava `config`) get one theme-independent key set, only when they exist live;
  they are not in `core.Generated` and have no repo copy.
- Golden renders live at `Target(module)` (= `config/<Dst>` in the repo), not
  `config/<module name>` (gtk3 → `config/gtk-3.0`).
- `core.IsIgnored`: `.git/` and per-module plugin dirs (`tmux/plugins/`)
  are never captured into profiles nor listed as untracked.
- Terminal colors are `term_*` roles; renderers for apps outside the bar
  layer live in `internal/desk/apps.go`.

## Adding things

- **Theme role**: add to `desk.Roles` (with a fallback), use it in the
  renderers, re-run `UPDATE_GOLDEN=1 go test ./internal/desk`.
- **Rendered file**: return it from `desk.Render`, list it in
  `core.Generated`, import it from the static config, regenerate goldens.

- **CLI command**: `register(&Command{…})` in an `init()`; `Subs` and `Comp`
  feed completions. Run `make completions` (CI checks they are current).
- **Collection** (new hypr list): add to `hypr.Collections`, teach
  `loader.lua` to call the API, copy it to `config/hypr/hyperspace/`, map it to
  a TUI tab in `tabCollections` and a `kindLabel`.
- **TUI tab**: extend the `tab*` consts, `tabTitles`, `cli.TabNames`,
  `loadTab`, `tabHelps`, footer keys and `paletteCmds`.
- After changing `go.mod`: `make vendor-hash` (flake).

## Tests

`make test` = `go test ./...` (luadata round trip, hypr model, sessions,
headless TUI driving keys against a sandbox) + `make test-equiv` + smoke.
CI has no Hyprland: verification is skipped there, the stubs-based option
catalog falls back to built-ins (`HYPERSPACE_STUBS=/nonexistent` reproduces it).
