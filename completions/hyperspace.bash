# bash completion for hyperspace
_hyperspace() {
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]} cmd="" w skip=0
  for w in "${COMP_WORDS[@]:1:COMP_CWORD-1}"; do
    if [ $skip = 1 ]; then skip=0; continue; fi
    case $w in
      --root|--target|--home|-c|--config|--color) skip=1 ;;
      -*) ;;
      *) cmd=$w; break ;;
    esac
  done
  case $prev in
    --root|--target|--home) mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return ;;
    -c|--config) mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return ;;
    --color) mapfile -t COMPREPLY < <(compgen -W "auto always never" -- "$cur"); return ;;
  esac
  if [[ $cur == -* ]]; then mapfile -t COMPREPLY < <(compgen -W "--dry-run --json --quiet --yes --link --copy --no-backup --root --target --home --config --no-color --color --help --version" -- "$cur"); return; fi
  case $cmd in
    "") mapfile -t COMPREPLY < <(compgen -W "list status diff install sync backup backups restore doctor reload completion version help" -- "$cur") ;;
    status|diff|install|sync|backup|reload) mapfile -t COMPREPLY < <(compgen -W "hypr waybar dunst rofi wlogout fuzzel clip wallpapers" -- "$cur") ;;
    restore) mapfile -t COMPREPLY < <(compgen -W "$(hyperspace backups --json 2>/dev/null | grep -o '"id":"[^"]*"' | cut -d'"' -f4)" -- "$cur") ;;
    completion) mapfile -t COMPREPLY < <(compgen -W "bash zsh fish" -- "$cur") ;;
    help) mapfile -t COMPREPLY < <(compgen -W "list status diff install sync backup backups restore doctor reload completion version help" -- "$cur") ;;
  esac
}
complete -F _hyperspace hyperspace
