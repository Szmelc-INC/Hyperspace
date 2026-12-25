package cli

import (
	"os/exec"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
	"github.com/Szmelc-INC/Hyperspace/internal/history"
)

// HistoryStore opens the config-history store with the configured rules (TUI).
func HistoryStore(e *core.Env) *history.Store { return historyStore(e) }

// HistoryRoots are the tracked roots: defaults plus `history track`ed paths.
func HistoryRoots(e *core.Env) []string { return historyRoots(e) }

// HistoryModuleOf finds the module a live path belongs to (reload after a restore).
func HistoryModuleOf(e *core.Env, path string) (core.Module, bool) { return moduleOf(e, path) }

// HistoryServiceState is `systemctl --user is-active` of the watcher unit
// ("active", "inactive", "failed" …), read-only; "sandbox" under --home.
func HistoryServiceState(e *core.Env) string {
	if e.Sandbox {
		return "sandbox"
	}
	out, _ := exec.Command("systemctl", "--user", "is-active", serviceName).Output()
	if s := strings.TrimSpace(string(out)); s != "" {
		return s
	}
	return "unknown"
}
