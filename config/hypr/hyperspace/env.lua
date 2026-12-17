-- Environment variables: hl.env(name, value).
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    { name = "XCURSOR_SIZE", value = "24" },
    { name = "HYPRCURSOR_SIZE", value = "24" },
    { name = "QT_QPA_PLATFORM", value = "wayland;xcb" },
    {
        name  = "ELECTRON_OZONE_PLATFORM_HINT",
        value = "auto",
        desc  = "Electron apps native on Wayland (no XWayland clipboard bridge)",
    },
    { name = "QT_QPA_PLATFORMTHEME", value = "qt5ct" },
    {
        name  = "QT_STYLE_OVERRIDE",
        value = "kvantum",
        skip  = true,
        desc  = "Off: Kvantum replaces the qt5ct/qt6ct palette of the global theme. Turn on: hyperspace hypr toggle env QT_STYLE_OVERRIDE",
    },
    { name = "XDG_CURRENT_DESKTOP", value = "Hyprland" },
    { name = "GTK_THEME", value = "Materia-dark" },
}
