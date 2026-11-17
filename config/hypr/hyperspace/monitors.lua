-- Monitors: each entry is hl.monitor(entry). See `hyprctl monitors`.
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    { output = "DP-1", mode = "1920x1080", position = "0x0", scale = 1 },
    { output = "DP-2", mode = "1920x1080", position = "0x1080", scale = 1 },
}
