-- Options for hl.config(); `hyperspace options` lists every key.
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    general    = {
        gaps_in          = 2,
        gaps_out         = 2,
        border_size      = 2,
        col              = {
            active_border   = { colors = { "rgba(3333ffee)", "rgba(00ff9999)" }, angle = 75 },
            inactive_border = "rgba(595959aa)",
        },
        resize_on_border = false,
        allow_tearing    = false,
        layout           = "dwindle",
    },
    decoration = {
        rounding         = 5,
        rounding_power   = 7,
        active_opacity   = 1.0,
        inactive_opacity = 0.97,
        shadow           = { enabled = true, range = 100, render_power = 2, color = 0xee031111 },
        blur             = { enabled = true, size = 5, passes = 3, vibrancy = 0.1696 },
    },
    animations = { enabled = true },
    dwindle    = { preserve_split = true },
    master     = { new_status = "master" },
    misc       = { force_default_wallpaper = -1, disable_hyprland_logo = false },
    input      = {
        kb_layout    = "pl",
        kb_variant   = "",
        kb_model     = "",
        kb_options   = "",
        kb_rules     = "",
        follow_mouse = 2,
        sensitivity  = 0,
        touchpad     = { natural_scroll = false },
    },
}
