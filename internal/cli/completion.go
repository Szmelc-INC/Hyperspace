package cli

import (
	"fmt"
	"github.com/Szmelc-INC/Hyperspace/internal/desk"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// static completion kinds; anything else is asked from `hyperspace __complete <kind>`.
func staticValues(kind string) ([]string, bool) {
	switch kind {
	case "modules":
		return core.ModuleNames(), true
	case "shells":
		return []string{"bash", "zsh", "fish"}, true
	case "color":
		return []string{"auto", "always", "never"}, true
	case "commands":
		var out []string
		for _, c := range commands {
			if !strings.HasPrefix(c.Name, "_") {
				out = append(out, c.Name)
			}
		}
		return out, true
	case "tabs":
		return tabNames(), true
	case "dispatchers":
		return dispatcherNames(), true
	case "collections":
		return collectionNames(), true
	case "fits":
		return desk.Fits, true
	case "kinds":
		return []string{"image", "video"}, true
	case "urgencies":
		return []string{"low", "normal", "critical", "all"}, true
	case "parts", "categories":
		return []string{"theme", "wall", "bar", "dunst"}, true
	case "menus":
		return menuNames, true
	case "roles":
		var out []string
		for _, r := range desk.Roles {
			out = append(out, r.Name)
		}
		return out, true
	}
	return nil, false
}

func sq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func visible() []*Command {
	var out []*Command
	for _, c := range commands {
		if !strings.HasPrefix(c.Name, "_") {
			out = append(out, c)
		}
	}
	return out
}

func bashWords(kind string) string {
	if v, ok := staticValues(kind); ok {
		return `words=` + sq(strings.Join(v, "\n"))
	}
	switch kind {
	case "", "none":
		return "return"
	case "dirs":
		return `mapfile -t COMPREPLY < <(compgen -d -- "$cur"); return`
	case "files":
		return `mapfile -t COMPREPLY < <(compgen -f -- "$cur"); return`
	}
	return `words=$(hyperspace __complete ` + kind + ` 2>/dev/null)`
}

func genBash() string {
	var b strings.Builder
	b.WriteString("# bash completion for hyperspace (generated: hyperspace completion bash)\n")
	b.WriteString("_hyperspace() {\n")
	b.WriteString("  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]} cmd=\"\" sub=\"\" w skip=0 words=\"\"\n")
	b.WriteString("  local IFS=$'\\n'\n")
	var valFlags, allFlags []string
	for _, f := range flags {
		allFlags = append(allFlags, "--"+f.Long)
		if f.Short != "" {
			allFlags = append(allFlags, "-"+f.Short)
		}
		if f.Arg != "" {
			valFlags = append(valFlags, "--"+f.Long)
			if f.Short != "" {
				valFlags = append(valFlags, "-"+f.Short)
			}
		}
	}
	b.WriteString("  for w in \"${COMP_WORDS[@]:1:COMP_CWORD-1}\"; do\n")
	b.WriteString("    if [ $skip = 1 ]; then skip=0; continue; fi\n")
	b.WriteString("    case $w in\n")
	b.WriteString("      " + strings.Join(valFlags, "|") + ") skip=1 ;;\n")
	b.WriteString("      -*) ;;\n")
	b.WriteString("      *) if [ -z \"$cmd\" ]; then cmd=$w; elif [ -z \"$sub\" ]; then sub=$w; fi ;;\n")
	b.WriteString("    esac\n  done\n")
	b.WriteString("  case $prev in\n")
	for _, f := range flags {
		if f.Arg == "" {
			continue
		}
		pat := "--" + f.Long
		if f.Short != "" {
			pat = "-" + f.Short + "|" + pat
		}
		if w := bashWords(f.Comp); strings.HasSuffix(w, "return") {
			b.WriteString("    " + pat + ") " + w + " ;;\n")
		} else {
			b.WriteString("    " + pat + ") " + w + "\n")
			b.WriteString("      mapfile -t COMPREPLY < <(compgen -W \"$words\" -- \"$cur\"); return ;;\n")
		}
	}
	b.WriteString("  esac\n")
	b.WriteString("  if [[ $cur == -* ]]; then words=" + sq(strings.Join(allFlags, "\n")) + "\n")
	b.WriteString("  else\n  case $cmd in\n")
	var names []string
	for _, c := range visible() {
		names = append(names, c.Name)
	}
	b.WriteString("    \"\") words=" + sq(strings.Join(names, "\n")) + " ;;\n")
	for _, c := range visible() {
		if len(c.Subs) > 0 {
			var subs []string
			for _, s := range c.Subs {
				subs = append(subs, s.Name)
			}
			b.WriteString("    " + c.Name + ")\n      if [ -z \"$sub\" ]; then words=" + sq(strings.Join(subs, "\n")) + "\n")
			b.WriteString("      else case $sub in\n")
			for _, s := range c.Subs {
				if s.Comp != "" {
					b.WriteString("        " + s.Name + ") " + bashWords(s.Comp) + " ;;\n")
				}
			}
			b.WriteString("      esac; fi ;;\n")
		} else if c.Comp != "" {
			b.WriteString("    " + c.Name + ") " + bashWords(c.Comp) + " ;;\n")
		}
	}
	b.WriteString("  esac\n  fi\n")
	b.WriteString("  mapfile -t COMPREPLY < <(compgen -W \"$words\" -- \"$cur\")\n}\n")
	b.WriteString("complete -F _hyperspace hyperspace\n")
	return b.String()
}

func zshValues(kind, label string) string {
	if v, ok := staticValues(kind); ok {
		qs := make([]string, len(v))
		for i, s := range v {
			qs[i] = sq(s)
		}
		return "compadd -- " + strings.Join(qs, " ")
	}
	switch kind {
	case "dirs":
		return "_files -/"
	case "files":
		return "_files"
	}
	return `local -a vals; vals=(${(f)"$(hyperspace __complete ` + kind + ` 2>/dev/null)"}); compadd -a vals`
}

func zdesc(s string) string {
	return strings.NewReplacer("[", "(", "]", ")", ":", " ", "'", "").Replace(s)
}

func genZsh() string {
	var b strings.Builder
	b.WriteString("#compdef hyperspace\n# zsh completion for hyperspace (generated: hyperspace completion zsh)\n")
	b.WriteString("_hyperspace() {\n  local -a cmds\n  cmds=(\n")
	for _, c := range visible() {
		b.WriteString("    " + sq(c.Name+":"+zdesc(c.Short)) + "\n")
	}
	b.WriteString("  )\n  _arguments -C \\\n")
	for _, f := range flags {
		spec := "'--" + f.Long + "[" + zdesc(f.Desc) + "]"
		if f.Short != "" {
			spec = "'(-" + f.Short + " --" + f.Long + ")'{-" + f.Short + ",--" + f.Long + "}'[" + zdesc(f.Desc) + "]"
		}
		if f.Arg != "" {
			act := " "
			switch f.Comp {
			case "dirs":
				act = "_files -/"
			case "files":
				act = "_files"
			case "color":
				act = "(auto always never)"
			case "profiles":
				act = `{_hyperspace_dyn profiles}`
			}
			spec += ":" + strings.ToLower(f.Arg) + ":" + act
		}
		b.WriteString("    " + spec + "' \\\n")
	}
	b.WriteString("    '1:command:->cmd' '*::arg:->args'\n")
	b.WriteString("  case $state in\n    cmd) _describe command cmds ;;\n    args)\n      case $words[1] in\n")
	for _, c := range visible() {
		if len(c.Subs) > 0 {
			b.WriteString("        " + c.Name + ")\n          if (( CURRENT == 2 )); then\n            local -a subs; subs=(")
			for _, s := range c.Subs {
				b.WriteString(sq(s.Name+":"+zdesc(s.Short)) + " ")
			}
			b.WriteString(")\n            _describe action subs\n          else\n            case $words[2] in\n")
			for _, s := range c.Subs {
				if s.Comp != "" {
					b.WriteString("              " + s.Name + ") " + zshValues(s.Comp, s.Name) + " ;;\n")
				}
			}
			b.WriteString("            esac\n          fi ;;\n")
		} else if c.Comp != "" {
			b.WriteString("        " + c.Name + ") " + zshValues(c.Comp, c.Name) + " ;;\n")
		}
	}
	b.WriteString("      esac ;;\n  esac\n}\n")
	b.WriteString("_hyperspace_dyn() { local -a vals; vals=(${(f)\"$(hyperspace __complete $1 2>/dev/null)\"}); compadd -a vals }\n")
	b.WriteString("_hyperspace \"$@\"\n")
	return b.String()
}

func fishValues(kind string) string {
	if v, ok := staticValues(kind); ok {
		return sq(strings.Join(v, " "))
	}
	switch kind {
	case "dirs":
		return "'(__fish_complete_directories)'"
	case "files":
		return "'(__fish_complete_path)'"
	}
	return "'(hyperspace __complete " + kind + " 2>/dev/null)'"
}

func genFish() string {
	var b strings.Builder
	b.WriteString("# fish completion for hyperspace (generated: hyperspace completion fish)\n")
	b.WriteString("complete -c hyperspace -f\n")
	var names []string
	for _, c := range visible() {
		names = append(names, c.Name)
		b.WriteString("complete -c hyperspace -n __fish_use_subcommand -a " + c.Name + " -d " + sq(c.Short) + "\n")
	}
	for _, c := range visible() {
		if len(c.Subs) > 0 {
			var subs []string
			for _, s := range c.Subs {
				subs = append(subs, s.Name)
			}
			cond := "__fish_seen_subcommand_from " + c.Name + "; and not __fish_seen_subcommand_from " + strings.Join(subs, " ")
			for _, s := range c.Subs {
				b.WriteString("complete -c hyperspace -n " + sq(cond) + " -a " + s.Name + " -d " + sq(s.Short) + "\n")
			}
			for _, s := range c.Subs {
				if s.Comp != "" {
					b.WriteString("complete -c hyperspace -n " + sq("__fish_seen_subcommand_from "+c.Name+"; and __fish_seen_subcommand_from "+s.Name) + " -a " + fishValues(s.Comp) + "\n")
				}
			}
		} else if c.Comp != "" {
			b.WriteString("complete -c hyperspace -n " + sq("__fish_seen_subcommand_from "+c.Name) + " -a " + fishValues(c.Comp) + "\n")
		}
	}
	for _, f := range flags {
		line := "complete -c hyperspace"
		if f.Short != "" {
			line += " -s " + f.Short
		}
		line += " -l " + f.Long
		if f.Arg != "" {
			line += " -x"
			if f.Comp != "" {
				line += " -a " + fishValues(f.Comp)
			}
		}
		b.WriteString(line + " -d " + sq(f.Desc) + "\n")
	}
	_ = names
	return b.String()
}

func cmdCompletion(c *Ctx, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: hyperspace completion bash|zsh|fish")
	}
	switch args[0] {
	case "bash":
		fmt.Print(genBash())
	case "zsh":
		fmt.Print(genZsh())
	case "fish":
		fmt.Print(genFish())
	default:
		return fmt.Errorf("usage: hyperspace completion bash|zsh|fish")
	}
	return nil
}
