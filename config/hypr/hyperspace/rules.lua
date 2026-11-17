-- Window, workspace and layer rules (match + effects).
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    window    = {
        {
            name           = "suppress-maximize-events",
            match          = { class = ".*" },
            suppress_event = "maximize",
            desc           = "Ignore maximize requests from apps",
        },
    },
    workspace = {},
    layer     = {},
}
