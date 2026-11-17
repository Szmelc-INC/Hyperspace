-- Variables: "$name" in any string of the other data files expands to value.
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    { name = "mainMod", value = "SUPER", desc = "Modifier for most binds" },
    { name = "terminal", value = "kitty" },
    { name = "fileManager", value = "thunar" },
    { name = "menu", value = "rofi -show drun" },
    { name = "browser", value = "thorium" },
    { name = "editor", value = "featherpad" },
}
