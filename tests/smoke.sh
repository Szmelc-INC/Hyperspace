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

hs --json doctor | python3 -c 'import json,sys; json.load(sys.stdin)' && ok "doctor --json" || fail "doctor --json"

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
hs bind rm '#58' >/dev/null && hs bind toggle '$mainMod + T' >/dev/null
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

echo "1..$pass"
