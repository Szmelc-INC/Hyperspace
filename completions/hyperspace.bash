# bash completion for hyperspace (generated: hyperspace completion bash)
_hyperspace() {
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]} cmd="" sub="" w skip=0 words=""
  local IFS=$'\n'
  for w in "${COMP_WORDS[@]:1:COMP_CWORD-1}"; do
    if [ $skip = 1 ]; then skip=0; continue; fi
    case $w in
      --from|--profile|-p|--note|-m|--desc|-d|--opts|-o|--monitor|-M|--fit|--icon|--root|--target|--home|--config|-c|--color) skip=1 ;;
      -*) ;;
      *) if [ -z "$cmd" ]; then cmd=$w; elif [ -z "$sub" ]; then sub=$w; fi ;;
    esac
  done
  case $prev in
    --from) words=$(hyperspace __complete profiles 2>/dev/null)
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -p|--profile) words=$(hyperspace __complete profiles 2>/dev/null)
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    -m|--note) return ;;
    -d|--desc) return ;;
    -o|--opts) return ;;
    -M|--monitor) words=$(hyperspace __complete monitors 2>/dev/null)
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --fit) words='cover
contain
tile
fill'
      mapfile -t COMPREPLY < <(compgen -W "$words" -- "$cur"); return ;;
    --icon) return ;;
    --root) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return ;;
    --target) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return ;;
    --home) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return ;;
    -c|--config) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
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
--monitor
-M
--fit
--set
--icon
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
    "") words='theme
wall
notify
bar
fav
preset
menu
desk
list
status
diff
install
sync
edit
reload
backup
backups
restore
wizard
completion
version
help
history
bind
set
get
unset
options
hypr
random
tui
profile
prune
session
pkg' ;;
    theme)
      if [ -z "$sub" ]; then words='show
list
use
apply
set
new
edit
from-image
rm
roles'
      else case $sub in
        show) words=$(hyperspace __complete themes 2>/dev/null) ;;
        use) words=$(hyperspace __complete themes 2>/dev/null) ;;
        set) words='bg
bg_alt
surface
line
fg
fg_dim
accent
on_accent
accent_text
accent_alt
highlight
on_highlight
danger
on_danger
danger_text
warn
ok
border_a
border_b
border_inactive
shadow
term_cursor
term_selection
term_black
term_red
term_green
term_yellow
term_blue
term_magenta
term_cyan
term_white
term_bright_black
term_bright_red
term_bright_green
term_bright_yellow
term_bright_blue
term_bright_magenta
term_bright_cyan
term_bright_white
opacity
bar_opacity
border_angle' ;;
        new) words=$(hyperspace __complete themes 2>/dev/null) ;;
        edit) words=$(hyperspace __complete themes 2>/dev/null) ;;
        from-image) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        rm) words=$(hyperspace __complete themes 2>/dev/null) ;;
      esac; fi ;;
    wall)
      if [ -z "$sub" ]; then words='show
set
add
pick
random
clear
list
restore
stop'
      else case $sub in
        set) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        add) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        random) words='image
video' ;;
        list) words='image
video' ;;
      esac; fi ;;
    notify)
      if [ -z "$sub" ]; then words='status
pause
resume
toggle
history
pick
pop
close
clear
test
set
get
unset
rules
rule
waybar'
      else case $sub in
        test) words='low
normal
critical
all' ;;
      esac; fi ;;
    bar)
      if [ -z "$sub" ]; then words='show
use
edit
reload'
      else case $sub in
        use) words=$(hyperspace __complete bars 2>/dev/null) ;;
        edit) words=$(hyperspace __complete bars 2>/dev/null) ;;
      esac; fi ;;
    fav)
      if [ -z "$sub" ]; then words='list
add
rm
run'
      else case $sub in
        add) return ;;
        rm) words=$(hyperspace __complete favs 2>/dev/null) ;;
        run) words=$(hyperspace __complete favs 2>/dev/null) ;;
      esac; fi ;;
    preset)
      if [ -z "$sub" ]; then words='list
show
apply
save
rm'
      else case $sub in
        show) words=$(hyperspace __complete presets 2>/dev/null) ;;
        apply) words=$(hyperspace __complete presets 2>/dev/null) ;;
        save) words='theme
wall
bar
dunst' ;;
        rm) words=$(hyperspace __complete presets 2>/dev/null) ;;
      esac; fi ;;
    menu) words='hub
fav
preset
theme
wall
bar
notify
power' ;;
    desk)
      if [ -z "$sub" ]; then words='show
get
set
unset
apply
path
edit'
      else case $sub in
        apply) words='theme
wall
bar
dunst' ;;
      esac; fi ;;
    status) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    diff) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    install) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    sync) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    edit) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    reload) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    backup) words='hypr
waybar
dunst
rofi
wlogout
fuzzel
kitty
tmux
mpv
featherpad
thunar
gtk3
gtk4
qt5ct
qt6ct
btop
cava
dircolors
clip
wallpapers' ;;
    restore) words=$(hyperspace __complete snapshots 2>/dev/null) ;;
    completion) words='bash
zsh
fish' ;;
    help) words='theme
wall
notify
bar
fav
preset
menu
desk
list
status
diff
install
sync
edit
reload
backup
backups
restore
wizard
completion
version
help
history
bind
set
get
unset
options
hypr
random
tui
profile
prune
session
pkg' ;;
    history)
      if [ -z "$sub" ]; then words='list
log
show
diff
restore
snap
watch
service
track
untrack
roots
du
check
prune
forget
export
import'
      else case $sub in
        log) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        show) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        diff) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        restore) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        snap) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        service) return ;;
        track) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        untrack) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        forget) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        export) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
        import) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
      esac; fi ;;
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
    random)
      if [ -z "$sub" ]; then words='roll
undo
again
show
keep
list'
      else case $sub in
        roll) return ;;
        again) return ;;
        keep) return ;;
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
sessions
history' ;;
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
