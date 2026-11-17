# bash completion for hyperspace (generated: hyperspace completion bash)
_hyperspace() {
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]} cmd="" sub="" w skip=0 words=""
  local IFS=$'\n'
  for w in "${COMP_WORDS[@]:1:COMP_CWORD-1}"; do
    if [ $skip = 1 ]; then skip=0; continue; fi
    case $w in
      --from|--profile|-p|--note|-m|--desc|-d|--opts|-o|--root|--target|--home|--config|-c|--color) skip=1 ;;
      -*) ;;
      *) if [ -z "$cmd" ]; then cmd=$w; elif [ -z "$sub" ]; then sub=$w; fi ;;
    esac
  done
  case $prev in
    --from) words=$(hyperspace __complete profiles 2>/dev/null)
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -p|--profile) words=$(hyperspace __complete profiles 2>/dev/null)
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -m|--note) return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -d|--desc) return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -o|--opts) return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --root) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --target) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --home) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -c|--config) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --color) words='auto
always
never'
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
  esac
  if [[ $cur == -* ]]; then words='--dry-run
-n
--json
-j
--quiet
-q
--yes
-y
--link
--copy
--no-backup
--from
--profile
-p
--repo
--note
-m
--desc
-d
--opts
-o
--no-verify
--no-reload
--root
--target
--home
--config
-c
--no-color
--color
--help
-h
--version
-V'
  else
  case $cmd in
    "") words='list
status
diff
install
sync
edit
reload
backup
backups
restore
doctor
completion
version
help
bind
set
get
unset
options
hypr
tui
profile
prune
session
pkg' ;;
    status) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    diff) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    install) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    sync) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    edit) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    reload) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    backup) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
clip
wallpapers' ;;
    restore) words=$(hyperspace __complete snapshots 2>/dev/null) ;;
    completion) words='bash
zsh
fish' ;;
    help) words='list
status
diff
install
sync
edit
reload
backup
backups
restore
doctor
completion
version
help
bind
set
get
unset
options
hypr
tui
profile
prune
session
pkg' ;;
    bind)
      if [ -z "$sub" ]; then words='list
show
add
set
rm
toggle
run
move
conflicts
dispatchers'
      else case $sub in
        show) words=$(hyperspace __complete binds 2>/dev/null) ;;
        add) return ;;
        set) words=$(hyperspace __complete binds 2>/dev/null) ;;
        rm) words=$(hyperspace __complete binds 2>/dev/null) ;;
        toggle) words=$(hyperspace __complete binds 2>/dev/null) ;;
        run) words=$(hyperspace __complete binds 2>/dev/null) ;;
        move) words=$(hyperspace __complete binds 2>/dev/null) ;;
      esac; fi ;;
    set) words=$(hyperspace __complete options 2>/dev/null) ;;
    get) words=$(hyperspace __complete options 2>/dev/null) ;;
    unset) words=$(hyperspace __complete options 2>/dev/null) ;;
    hypr)
      if [ -z "$sub" ]; then words='list
show
add
set
rm
toggle
move
verify
fmt
files
upgrade
cat'
      else case $sub in
        list) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        show) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        add) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        set) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        rm) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        toggle) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        move) words='binds
monitors
vars
env
autostart
curves
animations
devices
gestures
window-rules
workspace-rules
layer-rules' ;;
        cat) return ;;
      esac; fi ;;
    tui) words='components
packages
binds
settings
displays
startup
rules
look
profiles
sessions' ;;
    profile)
      if [ -z "$sub" ]; then words='list
save
update
apply
switch
diff
status
show
current
note
rename
copy
rm
export
import'
      else case $sub in
        save) return ;;
        update) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        apply) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        switch) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        diff) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        status) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        show) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        note) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        rename) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        copy) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        rm) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        export) words=$(hyperspace __complete profiles 2>/dev/null) ;;
        import) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
      esac; fi ;;
    session)
      if [ -z "$sub" ]; then words='list
save
show
restore
rm'
      else case $sub in
        save) return ;;
        show) words=$(hyperspace __complete sessions 2>/dev/null) ;;
        restore) words=$(hyperspace __complete sessions 2>/dev/null) ;;
        rm) words=$(hyperspace __complete sessions 2>/dev/null) ;;
      esac; fi ;;
    pkg)
      if [ -z "$sub" ]; then words='list
missing
install
remove
add
forget
info'
      else case $sub in
        install) words=$(hyperspace __complete packages 2>/dev/null) ;;
        remove) words=$(hyperspace __complete packages 2>/dev/null) ;;
        add) return ;;
        forget) words=$(hyperspace __complete packages 2>/dev/null) ;;
        info) words=$(hyperspace __complete packages 2>/dev/null) ;;
      esac; fi ;;
  esac
  fi
  mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur")
}
complete -F _hyperspace hyperspace
