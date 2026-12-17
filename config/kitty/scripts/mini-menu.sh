#!/usr/bin/env bash
set -Eeuo pipefail

# deps: wofi OR fuzzel, wl-clipboard, xdg-utils
menu() {
  if command -v wofi >/dev/null 2>&1; then
    wofi --show dmenu --prompt "kitty" --hide-scroll
  elif command -v fuzzel >/dev/null 2>&1; then
    fuzzel --dmenu --prompt "kitty"
  else
    printf >&2 "need wofi or fuzzel\n"; exit 1
  fi
}

# prefer primary selection, else clipboard
SEL="$(wl-paste --primary 2>/dev/null || true)"
CLP="$(wl-paste 2>/dev/null || true)"
TXT="${SEL:-$CLP}"

choice=$(printf "%s\n" \
  "Copy selection → clipboard" \
  "Paste" \
  "Open URL from text" | menu )

case "${choice:-}" in
  "Copy selection → clipboard")
    [ -n "$SEL" ] && printf "%s" "$SEL" | wl-copy
    ;;

  "Paste")
    # dump clipboard into kitty
    wl-paste | kitty @ send-text --stdin
    ;;

  "Open URL from text")
    if [ -n "$TXT" ]; then
      URL="$(printf "%s" "$TXT" | grep -Eo '(https?://|www\.)[^[:space:]]+' | head -n1 || true)"
      [ -n "$URL" ] && xdg-open "$URL" >/dev/null 2>&1 &
    fi
    ;;
esac
