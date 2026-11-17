#!/usr/bin/env bash
# shellcheck disable=SC2015  # "check && ok || fail" is intended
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

echo "1..$pass"
