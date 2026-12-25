#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2016  # "check && ok || fail" is intended; $mainMod is literal
# Smoke tests for the hyperspace CLI. Everything runs inside a throwaway $HOME.
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
HS=${HS:-$ROOT/build/hyperspace}
SBX=$(mktemp -d)
trap 'rm -rf "$SBX"' EXIT
export NO_COLOR=1 XDG_CONFIG_HOME="$SBX/.config" XDG_STATE_HOME="$SBX/.local/state"
hs() { "$HS" --home "$SBX" "$@"; }
pass=0
ok() { pass=$((pass+1)); printf 'ok %d - %s\n' "$pass" "$1"; }
fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }

"$HS" --version | grep -q '^hyperspace ' && ok "version" || fail "version"
"$HS" help | grep -q 'COMMANDS' && ok "help" || fail "help"
"$HS" help install | grep -q 'install' && ok "per-command help" || fail "per-command help"
hs list | grep -q '^hypr ' && ok "list" || fail "list"
hs --json list | python3 -m json.tool >/dev/null && ok "list --json" || fail "list --json"

if hs status >/dev/null; then fail "status should report drift on empty home"; fi
ok "status exit code on drift"

mkdir -p "$SBX/.config/dunst"
echo old > "$SBX/.config/dunst/dunstrc"
hs -n install >/dev/null
[ "$(cat "$SBX/.config/dunst/dunstrc")" = old ] && ok "dry-run changes nothing" || fail "dry-run changes nothing"

hs -y install >/dev/null
hs status >/dev/null && ok "install brings everything in sync" || fail "install brings everything in sync"
cmp -s "$ROOT/config/hypr/hyprland.lua" "$SBX/.config/hypr/hyprland.lua" && ok "files are byte-identical" || fail "files are byte-identical"
[ -x "$SBX/.local/bin/clip" ] && ok "clip installed executable" || fail "clip installed executable"

id=$(hs --json backups | python3 -c 'import json,sys; print(json.load(sys.stdin)[0]["id"])')
[ -n "$id" ] && ok "install made a backup" || fail "install made a backup"
hs -y restore "$id" >/dev/null
[ "$(cat "$SBX/.config/dunst/dunstrc")" = old ] && ok "restore puts the old file back" || fail "restore puts the old file back"

hs -y --link install dunst >/dev/null
[ -L "$SBX/.config/dunst/dunstrc" ] && ok "--link creates symlinks" || fail "--link creates symlinks"
hs --json status dunst | grep -q '"linked":1' && ok "status sees links" || fail "status sees links"

hs -y --copy install dunst >/dev/null
echo "# local edit" >> "$SBX/.config/dunst/dunstrc"
hs diff dunst | grep -q '^+# local edit' && ok "diff shows local edit" || fail "diff shows local edit"
hs -n sync dunst | grep -q 'would:' && ok "sync dry-run" || fail "sync dry-run"

hs --json wizard | python3 -c 'import json,sys; json.load(sys.stdin)' && ok "wizard --json" || fail "wizard --json"

for sh in bash zsh fish; do "$HS" completion "$sh" | cmp -s - "$ROOT/completions/$( case $sh in bash) echo hyperspace.bash ;; zsh) echo _hyperspace ;; fish) echo hyperspace.fish ;; esac )" \
  || fail "completions/$sh out of date: run 'make completions'"; done
ok "completion files in sync"

if "$HS" bogus 2>/dev/null; then fail "unknown command should fail"; fi
ok "unknown command fails"
if hs restore ../x 2>/dev/null; then fail "path traversal in restore"; fi
ok "restore rejects bad ids"

# ── modular Hyprland config ────────────────────────────────────────────────
hs -y --copy install hypr >/dev/null
BINDS="$SBX/.config/hypr/hyperspace/binds.lua"
hs --json bind list | python3 -c 'import json,sys; b=json.load(sys.stdin); assert len(b) > 50 and b[0]["expanded"] == "SUPER + Q"' \
  && ok "bind list --json expands variables" || fail "bind list --json expands variables"
hs bind add '$mainMod + T' exec_cmd kitty --hold -d "Kitty (hold)" -o locked >/dev/null
grep -q 'keys = "$mainMod + T", dsp = "exec_cmd", arg = "kitty --hold", opts = { locked = true }, desc = "Kitty (hold)"' "$BINDS" \
  && ok "bind add writes the entry" || fail "bind add writes the entry"
if hs bind add 'SUPER + Z' no.such.dispatcher 2>/dev/null; then fail "unknown dispatcher accepted"; fi
ok "bind add rejects unknown dispatchers"
hs bind add '$mainMod + Q' window.close >/dev/null 2>&1
if hs bind conflicts >/dev/null; then fail "bind conflicts should exit 1"; fi
ok "bind conflicts finds duplicate keys"
hs bind rm '#67' >/dev/null && hs bind toggle '$mainMod + T' >/dev/null
hs --json bind list | python3 -c 'import json,sys; assert [b for b in json.load(sys.stdin) if b["keys"]=="$mainMod + T"][0]["active"] is False' \
  && ok "bind toggle sets skip" || fail "bind toggle sets skip"
hs bind move '$mainMod + T' up >/dev/null && hs bind rm '$mainMod + T' >/dev/null
grep -q 'mainMod + T' "$BINDS" && fail "bind rm" || ok "bind move and rm"
cmp -s "$ROOT/config/hypr/hyperspace/binds.lua" "$BINDS" && ok "binds.lua back to the shipped bytes" || fail "binds.lua back to the shipped bytes"

hs set general.gaps_in 6 >/dev/null && [ "$(hs get general.gaps_in)" = 6 ] && ok "set/get an option" || fail "set/get an option"
hs set input.sensitivity -0.5 >/dev/null && [ "$(hs get input.sensitivity)" = "-0.5" ] && ok "negative values are values, not flags" || fail "negative values"
hs set general.col.active_border '{ colors = { "rgba(105c5cff)" }, angle = 45 }' >/dev/null
hs get general.col.active_border | grep -q 'angle = 45' && ok "set a Lua table value" || fail "set a Lua table value"
hs unset cursor.nope 2>/dev/null && fail "unset of a missing option" || ok "unset reports missing options"

hs hypr add env name=HS_TEST value=1 -d "test var" >/dev/null
hs --json hypr list env | grep -q 'HS_TEST' && ok "hypr add env" || fail "hypr add env"
hs hypr set env HS_TEST value=2 >/dev/null && hs hypr show env HS_TEST | grep -q 'value = "2"' && ok "hypr set env" || fail "hypr set env"
hs hypr add window-rules name=float-mpv 'match={ class = "^mpv$" }' float=true >/dev/null
hs hypr show window-rules float-mpv | grep -q 'float = true' && ok "hypr add window rule with effects" || fail "hypr add window rule"
hs hypr fmt >/dev/null && hs hypr fmt | grep -q canonical && ok "hypr fmt is idempotent" || fail "hypr fmt is idempotent"
"${LUA:-lua}" "$ROOT/tests/hlmock.lua" "$SBX/.config/hypr/hyprland.lua" | grep -q 'HS_TEST' && ok "edited config still loads (mock hl)" || fail "edited config loads"
id=$(hs --json backups | python3 -c 'import json,sys; print([s["id"] for s in json.load(sys.stdin) if s["reason"].startswith("hypr:")][0])')
[ -n "$id" ] && ok "hypr edits are snapshotted" || fail "hypr edits are snapshotted"

# ── profiles ───────────────────────────────────────────────────────────────
hs profile save work -m "work setup" >/dev/null
hs --json profile list | python3 -c 'import json,sys; p=json.load(sys.stdin)[0]; assert p["name"]=="work" and p["files"] > 30' \
  && ok "profile save" || fail "profile save"
hs --profile work set general.gaps_in 12 >/dev/null
[ "$(hs get general.gaps_in)" = 6 ] && [ "$(hs --profile work get general.gaps_in)" = 12 ] \
  && ok "--profile edits the profile, not live" || fail "--profile edits the profile, not live"
hs profile diff work | grep -q '^-.*gaps_in *= 12' && ok "profile diff" || fail "profile diff"
hs -y profile apply work >/dev/null && [ "$(hs get general.gaps_in)" = 12 ] && ok "profile apply" || fail "profile apply"
[ "$(hs profile current)" = work ] && ok "profile current" || fail "profile current"
hs profile save home >/dev/null && hs set general.gaps_in 3 >/dev/null
hs -y profile switch home >/dev/null
[ "$(hs --profile work get general.gaps_in)" = 3 ] && [ "$(hs get general.gaps_in)" = 12 ] \
  && ok "profile switch saves the active profile first" || fail "profile switch"
(cd "$SBX" && hs profile export work "$SBX/w.tar.gz" >/dev/null && hs profile import "$SBX/w.tar.gz" work2 >/dev/null)
hs profile show work2 | grep -q 'import' && ok "profile export/import" || fail "profile export/import"
hs profile import "$SBX/w.tar.gz" work2 2>/dev/null && fail "import over an existing profile" || ok "import refuses to overwrite"
hs profile rename work2 work3 >/dev/null && hs -y profile rm work3 >/dev/null
hs --json profile list | grep -q work3 && fail "profile rename/rm" || ok "profile rename/rm"
hs profile save ../evil 2>/dev/null && fail "profile names are validated" || ok "profile names are validated"

# ── packages, sessions, misc ───────────────────────────────────────────────
hs --json pkg list | python3 -c 'import json,sys; assert any(p["name"]=="hyprland" for p in json.load(sys.stdin))' \
  && ok "pkg list --json" || fail "pkg list --json"
hs pkg add htop "system monitor" >/dev/null && hs pkg list | grep -q htop && ok "pkg add tracks extras" || fail "pkg add"
hs pkg install htop | grep -q 'would: ' && ok "pkg install never runs in a sandbox" || fail "pkg install sandbox"
hs pkg forget htop >/dev/null && ! hs pkg list | grep -q htop && ok "pkg forget" || fail "pkg forget"
hs session list >/dev/null && ok "session list" || fail "session list"
hs -y prune 2 >/dev/null && [ "$(hs --json backups | python3 -c 'import json,sys; print(len(json.load(sys.stdin)))')" = 2 ] \
  && ok "prune keeps the newest" || fail "prune keeps the newest"
for c in bind hypr profile session pkg set options; do "$HS" help "$c" | grep -q "$c" || fail "help $c"; done
ok "per-command help for new commands"
"$HS" __complete commands | grep -qx profile && ok "__complete commands" || fail "__complete commands"

# ── desktop layer: themes, bar, notifications, wallpapers, presets ─────────
C="$SBX/.config"
hs -y --copy install waybar rofi dunst wlogout fuzzel >/dev/null
hs theme list | grep -q '^ *szmelc' && ok "theme list" || fail "theme list"
hs --json theme show | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["name"]=="midnight" and d["colors"]["accent"]=="#7aa2f7"' \
  && ok "default theme is midnight" || fail "default theme"
hs -y theme use szmelc >/dev/null
grep -q 'theme "szmelc"' "$C/waybar/colors.css" && grep -q '#105c5cff' "$C/rofi/colors.rasi" \
  && grep -q '0b0b0b' "$C/fuzzel/fuzzel_theme.ini" && grep -q 'rgba(0b0b0bff)' "$C/hypr/hyprlock/colors.conf" \
  && grep -q '"#750f0fff"' "$C/dunst/dunstrc.d/10-hyperspace-colors.conf" && grep -q '@define-color wl_' "$C/wlogout/colors.css" \
  && ok "theme use renders every component" || fail "theme use renders every component"
grep -q 'rgba(1f8a8aee)' "$C/hypr/hyperspace/settings.lua" && ok "theme sets Hyprland borders" || fail "theme sets Hyprland borders"
hs status waybar rofi dunst wlogout fuzzel >/dev/null && ok "rendered files are not drift" || fail "rendered files are not drift"
hs theme set accent '#123456' >/dev/null && grep -q '^accent *= #123456' "$C/hyperspace/themes/szmelc.conf" \
  && grep -q '#123456' "$C/waybar/colors.css" && ok "theme set forks and applies" || fail "theme set"
if hs theme set accent nope 2>/dev/null; then fail "theme set accepts bad colors"; fi
ok "theme set rejects bad colors"
hs theme new mine >/dev/null && hs theme list | grep -q '^ *mine' && hs -y theme rm mine >/dev/null && ok "theme new/rm" || fail "theme new/rm"
hs bar use minimal >/dev/null && grep -q 'bar layout "minimal"' "$C/waybar/layout.jsonc" && ok "bar use" || fail "bar use"
if hs bar use nope 2>/dev/null; then fail "bar use accepts unknown layouts"; fi
[ "$(hs desk get bar)" = minimal ] && ok "bar use rejects unknown layouts" || fail "bar kept"
for l in "$ROOT"/config/waybar/layouts/*.jsonc "$ROOT"/config/waybar/modules.jsonc "$ROOT"/config/waybar/config; do
  sed 's#^ *//.*##' "$l" | python3 -c 'import json,sys; json.load(sys.stdin)' || fail "jsonc $l"
done
ok "waybar layouts are valid JSON"
for l in "$ROOT"/config/waybar/layouts/*.jsonc; do grep -q '"custom/hyperspace"\|"group/desk"' "$l" || fail "no panel button in $l"; done
ok "every bar layout has the panel button (on, or commented out)"
hs notify set global.timeout 5 >/dev/null && grep -q 'timeout = 5' "$C/dunst/dunstrc.d/20-hyperspace.conf" && ok "notify set" || fail "notify set"
hs notify unset global.timeout >/dev/null && ! grep -q 'timeout' "$C/dunst/dunstrc.d/20-hyperspace.conf" && ok "notify unset" || fail "notify unset"
hs notify waybar | python3 -c 'import json,sys; assert json.load(sys.stdin)["class"]=="off"' && ok "notify waybar json" || fail "notify waybar"
if hs notify pause 2>/dev/null; then fail "notify pause touched dunst from a sandbox"; fi
ok "notify never touches dunst in a sandbox"
hs --monitor DP-1 --fit contain wall set "$SBX/Pictures/Wallpapers/snakes.png" >/dev/null \
  && grep -q 'monitor = DP-1' "$C/hypr/hyprpaper.conf" && grep -q 'fit_mode = contain' "$C/hypr/hyprpaper.conf" \
  && ok "wall set per monitor" || fail "wall set per monitor"
touch "$SBX/Pictures/Wallpapers/loop.mp4" "$SBX/Pictures/Wallpapers/page.html"
hs --monitor DP-2 wall set "$SBX/Pictures/Wallpapers/loop.mp4" >/dev/null && ! grep -q loop.mp4 "$C/hypr/hyprpaper.conf" \
  && ok "videos stay out of hyprpaper.conf" || fail "videos stay out of hyprpaper.conf"
if hs wall set "$SBX/Pictures/Wallpapers/page.html" 2>/dev/null; then fail "wall set accepts html"; fi
ok "wall set rejects non-media"
hs wall list | grep -q 'video .*loop.mp4' && ! hs wall list | grep -q page.html && ok "wall list" || fail "wall list"
hs --json wall show | python3 -c 'import json,sys; a=json.load(sys.stdin)["assignments"]; assert {w["monitor"] for w in a}=={"*","DP-1","DP-2"}' \
  && ok "wall show --json" || fail "wall show --json"
hs --monitor DP-2 wall clear >/dev/null && ! grep -q 'wall.DP-2' "$C/hyperspace/desktop.conf" && ok "wall clear" || fail "wall clear"
hs preset save mine theme bar >/dev/null && hs preset apply focus >/dev/null && [ "$(hs desk get theme)" = mono ] \
  && [ "$(hs desk get bar)" = minimal ] && grep -q 'notification_limit = 2' "$C/dunst/dunstrc.d/20-hyperspace.conf" \
  && ok "preset apply" || fail "preset apply"
hs preset apply mine >/dev/null && [ "$(hs desk get theme)" = szmelc ] && ok "preset save/apply round trip" || fail "preset round trip"
hs fav add btop kitty -e btop --icon utilities-system-monitor >/dev/null && hs fav list | grep -q 'kitty -e btop' \
  && hs fav rm btop >/dev/null && ! hs fav list | grep -q btop && hs fav list | grep -q terminal && ok "fav add/rm keeps defaults" || fail "fav add/rm"
if hs desk set bogus 1 2>/dev/null; then fail "desk set accepts unknown keys"; fi
ok "desk set rejects unknown keys"
echo garbage > "$C/waybar/colors.css"
hs -y install waybar >/dev/null && grep -q 'theme "szmelc"' "$C/waybar/colors.css" && ok "install re-renders from the state" || fail "install re-renders"
hs -y theme use nord >/dev/null && hs -y profile save look >/dev/null && hs -y theme use szmelc >/dev/null
hs -y profile apply look >/dev/null && [ "$(hs desk get theme)" = nord ] && grep -q 'theme "nord"' "$C/waybar/colors.css" \
  && ok "profiles carry the desktop state" || fail "profiles carry the desktop state"
hs -y theme use szmelc >/dev/null
if hs menu 2>/dev/null; then fail "menu ran in a sandbox"; fi
ok "menus refuse to run in a sandbox"
"$HS" --home "$SBX" __complete themes | grep -qx szmelc && "$HS" __complete fits | grep -qx cover && ok "__complete desktop kinds" || fail "__complete desktop kinds"
for c in theme wall notify bar fav preset menu desk; do "$HS" help "$c" | grep -q "$c" || fail "help $c"; done
ok "help for desktop commands"

# history: versions of every tracked config, restore, export/import
K="$SBX/.config/kitty/kitty.conf"
hs history snap >/dev/null && hs --json history list | python3 -c 'import json,sys; d=json.load(sys.stdin); assert any(x["path"].endswith("kitty/kitty.conf") for x in d)' \
  && ok "history snap stores the tracked files" || fail "history snap"
cp "$K" "$SBX/kitty.orig"
echo "font_size 13" >> "$K"
hs history snap -m "bigger font" >/dev/null
[ "$(hs --json history log '~/.config/kitty/kitty.conf' | python3 -c 'import json,sys; print(len(json.load(sys.stdin)))')" = 2 ] && ok "an edit is a new version" || fail "an edit is a new version"
hs history snap >/dev/null
[ "$(hs --json history log "$K" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)))')" = 2 ] && ok "unchanged files add no version" || fail "unchanged files add no version"
hs history diff "$K" 2 | grep -q '^+font_size 13' && ok "history diff" || fail "history diff"
hs -y --no-reload history restore "$K" 2 >/dev/null && cmp -s "$K" "$SBX/kitty.orig" && ok "history restore" || fail "history restore"
hs history show "$K" 2 | grep -q 'font_size 13' && ok "the state before a restore is kept" || fail "pre-restore version"
hs history export "$SBX/h.tar.gz" "$K" >/dev/null && tar -tzf "$SBX/h.tar.gz" | grep -q '^index.jsonl$' && ok "history export" || fail "history export"
n=$(hs --json history log "$K" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)))')
hs -y history forget "$K" >/dev/null && hs history import "$SBX/h.tar.gz" | grep -q "$n new" && ok "history forget + import" || fail "history import"
hs history prune | grep -q 'nothing to prune' && ok "young versions are never pruned" || fail "history prune"
echo "x" > "$SBX/extra.conf" && hs history track "$SBX/extra.conf" >/dev/null && hs history roots | grep -q 'extra.conf' && ok "history track" || fail "history track"
if hs history service enable 2>/dev/null; then fail "history service ran in a sandbox"; fi
ok "history service refuses a sandbox"

# random: curated look rolls with a full snapshot and an exact undo
sum_look() { cat "$SBX/.config/hypr/hyperspace/"*.lua "$SBX/.config/hypr/user.lua" "$SBX/.config/hyperspace/desktop.conf" 2>/dev/null | md5sum; }
L0=$(sum_look)
hs -n random --seed 42 --all >/dev/null && [ "$(sum_look)" = "$L0" ] && ok "random -n changes nothing" || fail "random dry-run"
a=$(hs -n random --seed 42 --count 5 | md5sum); b=$(hs -n random --seed 42 --count 5 | md5sum)
[ "$a" = "$b" ] && ok "a seed repeats the same roll" || fail "random seed"
hs random --seed 42 --all >/dev/null && [ "$(sum_look)" != "$L0" ] && ok "random rolls a new look" || fail "random roll"
hs --json random show | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["seed"]==42 and d["snapshot"] and len(d["changes"])>=10' && ok "random show records the roll" || fail "random show"
hs random again --seed 7 --theme >/dev/null && hs random undo >/dev/null && [ "$(sum_look)" = "$L0" ] && ok "random undo restores the exact look (also after again --theme)" || fail "random undo"
if hs random undo 2>/dev/null; then fail "undo without a roll"; fi
ok "random undo without a roll refuses"
hs random --seed 3 >/dev/null && hs -y random keep rolled >/dev/null && hs --json profile list | grep -q '"rolled"' && hs random undo >/dev/null && ok "random keep saves a profile" || fail "random keep"
if hs random --count 0 2>/dev/null; then fail "random accepted --count 0"; fi
ok "random rejects bad options"

echo "1..$pass"
