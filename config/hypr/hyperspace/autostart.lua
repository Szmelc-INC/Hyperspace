-- Commands run once at login (hl.on("hyprland.start")).
--
-- Hyperspace data file — plain Lua values, read by loader.lua.
-- Edit by hand, in the hyperspace TUI or with the CLI. Comments are not kept:
-- use desc = "…". skip = true switches an entry off. Free-form Lua: ../user.lua

return {
    {
        cmd = "dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP DBUS_SESSION_BUS_ADDRESS",
    },
    { cmd = "systemctl --user start graphical-session.target || true" },
    { cmd = "waybar & dunst", desc = "Status bar and notifications" },
    {
        cmd  = "hyperspace wall restore || hyprpaper",
        desc = "Wallpapers: hyprpaper + mpvpaper videos from the desktop state",
    },
    {
        cmd  = "/usr/lib/polkit-gnome/polkit-gnome-authentication-agent-1",
        desc = "Polkit agent (xdg-desktop-portal-hyprland is D-Bus activated)",
    },
}
