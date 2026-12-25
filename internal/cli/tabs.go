package cli

// TabNames are the TUI tabs in order (also accepted by `hyperspace tui <tab>`).
var TabNames = []string{"components", "packages", "binds", "settings", "displays", "startup", "rules", "look", "profiles", "sessions", "history"}

func tabNames() []string { return TabNames }
