package cli

import (
	"path/filepath"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	L "github.com/Szmelc-INC/Hyperspace/internal/luadata"
)

// HyprContext resolves where hypr data is edited: "" or "live", "repo",
// or a profile name. The TUI uses it to switch what it edits.
func HyprContext(env *core.Env, where string) (HyprCtx, error) {
	switch where {
	case "", "live":
		return HyprCtx{Dir: env.HyprDir(), Label: "live", Live: true}, nil
	case "repo":
		return HyprCtx{Dir: filepath.Join(env.Root, "config", "hypr"), Label: "repo"}, nil
	}
	src, err := env.ProfileSource(where)
	if err != nil {
		return HyprCtx{}, err
	}
	m, _ := core.GetModule("hypr")
	return HyprCtx{Dir: src.Path(m), Label: "profile " + where, Profile: where}, nil
}

// Where is the context name for HyprContext.
func (h HyprCtx) Where() string {
	switch {
	case h.Profile != "":
		return h.Profile
	case h.Live:
		return "live"
	}
	return "repo"
}

// ArgValue parses a bind argument for a dispatcher (exec_cmd keeps text).
func ArgValue(dsp, s string) (*L.Value, error) { return argValue(dsp, s) }

// ParseOpts parses bind options: "locked,repeating" or a Lua table.
func ParseOpts(s string) (*L.Value, error) { return optsFromFlag(s) }
