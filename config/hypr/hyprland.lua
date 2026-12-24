-- Hyprland config for Entropy Linux, managed by Hyperspace
-- By SilverX ~ Szmelc.INC — https://github.com/Szmelc-INC/Hyperspace
--
-- Everything lives in ./hyperspace/*.lua as plain data:
--   vars.lua      $variables ($mainMod, $terminal, …) used by the other files
--   monitors.lua  outputs            env.lua       environment variables
--   autostart.lua run at login       settings.lua  hl.config options
--   look.lua      curves/animations  input.lua     devices and gestures
--   binds.lua     key bindings       rules.lua     window/workspace/layer rules
-- Edit them by hand, in `hyperspace` (TUI) or with the CLI (`hyperspace bind`,
-- `hyperspace set`, …). Free-form Lua goes in ./user.lua, which runs last.
-- Needs Hyprland 0.57+ (Lua config). Wiki: https://wiki.hypr.land/configuring/

local dir = debug.getinfo(1, "S").source:match("^@(.*/)") or "./"
dofile(dir .. "hyperspace/loader.lua")(dir)
