#!/usr/bin/env bash
set -Eeuo pipefail
# deps: wofi wl-clipboard xdg-utils (xdg-open), kitty (for remote control)

# at the very top of kitty-menu.sh, after set -Eeuo pipefail:
# ( sleep 0 && exec wofi --show dmenu --prompt "kitty menu" --hide-scroll ) &
# exit 0

SEL="$(wl-paste --primary 2>/dev/null || true)"
CLP="$(wl-paste 2>/dev/null || true)"
TXT="${SEL:-$CLP}"

choice=$(
  printf "%s\n" \
    "Copy selection → clipboard" \
    "Paste clipboard" \
    "Open URL from selection/clipboard" \
    "Search selection (DuckDuckGo)" \
    "Copy current working dir" \
  | wofi --show dmenu --prompt "kitty menu" --hide-scroll
)

case "$choice" in
  "Copy selection → clipboard")
    [ -n "$SEL" ] && printf "%s" "$SEL" | wl-copy
    ;;
  "Paste clipboard")
    wl-paste | kitty @ send-text --stdin
    ;;
  "Open URL from selection/clipboard")
    URL="$(printf "%s" "${TXT:-}" | grep -Eo '(https?://|www\.)[^[:space:]]+' | head -n1 || true)"
    [ -n "$URL" ] && xdg-open "$URL" >/dev/null 2>&1 &
    ;;
  "Search selection (DuckDuckGo)")
    [ -n "${TXT:-}" ] && xdg-open "https://duckduckgo.com/?q=$(printf %s "$TXT" | sed 's/[[:space:]]\+/+/g')" >/dev/null 2>&1 &
    ;;
  "Copy current working dir")
    CWD="$(kitty @ ls | awk -F'"' '/"cwd":/ {print $4; exit}')"
    printf "%s" "${CWD:-$PWD}" | wl-copy
    ;;
esac
