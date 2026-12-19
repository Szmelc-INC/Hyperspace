#!/usr/bin/env bash
# Waybar custom/net: is there internet, and how laggy is it. Prints one JSON line.
#   online:   "<icon> 14 ms"   class ok | warn (>80 ms or packet loss) | slow (>200 ms)
#   offline:  big red "✖ NO INTERNET"   class offline (no host answers ping or TCP 443)
# HS_NET_HOSTS  hosts to probe, in order (default "1.1.1.1 8.8.8.8");
#               HS_NET_HOSTS=192.0.2.1 ./net.sh shows the offline state without unplugging anything.
export LC_ALL=C
read -ra hosts <<<"${HS_NET_HOSTS:-1.1.1.1 8.8.8.8}"
state=${XDG_RUNTIME_DIR:-/tmp}/hyperspace-net

emit() { printf '{"text":"%s","tooltip":"%s","class":"%s"}\n' "$1" "$2" "$3"; }

human() { awk -v b="$1" 'BEGIN { b *= 8; split("bit/s kbit/s Mbit/s Gbit/s", u, " "); i = 1
  while (b >= 1000 && i < 4) { b /= 1000; i++ }; printf (i == 1 ? "%d %s" : "%.1f %s"), b, u[i] }'; }

route=$(ip -o route get "${hosts[0]}" 2>/dev/null)
dev=$(sed -n 's/.* dev \([^ ]*\).*/\1/p' <<<"$route")
src=$(sed -n 's/.* src \([^ ]*\).*/\1/p' <<<"$route")
icon="󰈀"; [[ -n $dev && -d /sys/class/net/$dev/wireless ]] && icon=$'\xef\x87\xab'  # nf-fa-wifi

# Throughput since the previous run (informational; this is traffic, not a speed test).
speed=""
if [[ -n $dev && -r /sys/class/net/$dev/statistics/rx_bytes ]]; then
  rx=$(<"/sys/class/net/$dev/statistics/rx_bytes"); tx=$(<"/sys/class/net/$dev/statistics/tx_bytes")
  now=${EPOCHREALTIME/./}
  if read -r odev orx otx onow 2>/dev/null <"$state" && [[ $odev == "$dev" ]] && ((now > onow && rx >= orx && tx >= otx)); then
    speed="\\n↓ $(human $(((rx - orx) * 1000000 / (now - onow))))  ↑ $(human $(((tx - otx) * 1000000 / (now - onow))))"
  fi
  printf '%s %s %s %s\n' "$dev" "$rx" "$tx" "$now" >"$state" 2>/dev/null
fi
where="${dev:-no interface} ${src}"

for h in "${hosts[@]}"; do
  out=$(ping -n -q -c 3 -i 0.2 -W 1 "$h" 2>/dev/null)
  rtt=$(sed -n 's#^rtt [^=]*= [^/]*/\([0-9.]*\)/.*#\1#p' <<<"$out")
  [[ -n $rtt ]] || continue
  loss=$(sed -n 's/.* \([0-9.]*\)% packet loss.*/\1/p' <<<"$out")
  ms=$(awk -v r="$rtt" 'BEGIN { printf "%.0f", r }')
  class=ok
  if ((ms > 200)); then class=slow; elif ((ms > 80)) || [[ ${loss:-0} != 0 ]]; then class=warn; fi
  emit "$icon $ms ms" "$where\\nping $h: $rtt ms, loss ${loss:-0}%$speed" "$class"
  exit
done
# Ping may be filtered while the internet works: try TCP before shouting.
for h in "${hosts[@]}"; do
  if timeout 1 bash -c 'exec 3<>"/dev/tcp/$1/443"' _ "$h" 2>/dev/null; then
    emit "$icon online" "$where\\nping blocked, TCP $h:443 works$speed" warn
    exit
  fi
done
emit "✖ NO INTERNET" "$where\\nno answer from: ${hosts[*]}" offline
