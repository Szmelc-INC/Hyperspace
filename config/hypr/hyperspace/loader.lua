-- Hyperspace loader (shipped with hyperspace; changes here are overwritten).
--
-- Reads the data files next to this one and makes the Hyprland API calls.
-- Every data file is `return { ... }` of plain values, so `hyperspace`
-- (TUI and CLI) can read and rewrite it. In entries:
--   skip = true     Hyperspace leaves the entry out (space in the TUI)
--   desc = "..."    a note; for binds it becomes the bind description
--   "$name"         in strings expands to a variable from vars.lua
-- Free-form Lua (functions, submaps, event handlers) goes in ../user.lua.

return function(dir)
    local here = dir .. "hyperspace/"

    local function data(name, default)
        local chunk, err = loadfile(here .. name)
        if not chunk then
            if tostring(err):find("No such file", 1, true) then
                return default
            end
            error("hyperspace: " .. tostring(err))
        end
        local ok, value = pcall(chunk)
        if not ok then
            error("hyperspace: " .. name .. ": " .. tostring(value))
        end
        return value or default
    end

    local vars = {}
    for _, v in ipairs(data("vars.lua", {})) do
        if not v.skip then
            vars[v.name] = v.value
        end
    end

    local function expand(value)
        if type(value) == "string" then
            return (value:gsub("%$([%a_][%w_]*)", function(name)
                local v = vars[name]
                if v ~= nil then
                    return tostring(v)
                end
            end))
        elseif type(value) == "table" then
            local out = {}
            for k, v in pairs(value) do
                out[k] = expand(v)
            end
            return out
        end
        return value
    end

    local meta = { skip = true, desc = true }
    local function spec(entry)
        local out = {}
        for k, v in pairs(entry) do
            if not meta[k] then
                out[k] = expand(v)
            end
        end
        return out
    end

    local function each(list, fn)
        for _, entry in ipairs(list or {}) do
            if not entry.skip then
                fn(entry)
            end
        end
    end

    each(data("monitors.lua", {}), function(m) hl.monitor(spec(m)) end)
    each(data("env.lua", {}), function(e) hl.env(e.name, expand(e.value)) end)

    hl.config(expand(data("settings.lua", {})))

    local look = data("look.lua", {})
    each(look.curves, function(c)
        hl.curve(c.name, { type = c.type or "bezier", points = c.points })
    end)
    each(look.animations, function(a) hl.animation(spec(a)) end)

    local input = data("input.lua", {})
    each(input.devices, function(d) hl.device(spec(d)) end)
    each(input.gestures, function(g) hl.gesture(spec(g)) end)

    local function dispatcher(b)
        local fn = hl.dsp
        for part in tostring(b.dsp):gmatch("[^.]+") do
            fn = type(fn) == "table" and fn[part] or nil
        end
        local mt = type(fn) == "table" and getmetatable(fn) or nil
        if type(fn) ~= "function" and not (mt and mt.__call) then
            error("hyperspace: unknown dispatcher '" .. tostring(b.dsp) .. "' (bind " .. tostring(b.keys) .. ")")
        end
        if b.args ~= nil then
            return fn(table.unpack(expand(b.args)))
        elseif b.arg ~= nil then
            return fn(expand(b.arg))
        end
        return fn()
    end

    each(data("binds.lua", {}), function(b)
        local opts = b.opts and expand(b.opts) or {}
        if b.desc and opts.description == nil and opts.desc == nil then
            opts.description = b.desc
        end
        if next(opts) == nil then
            hl.bind(expand(b.keys), dispatcher(b))
        else
            hl.bind(expand(b.keys), dispatcher(b), opts)
        end
    end)

    local rules = data("rules.lua", {})
    each(rules.window, function(r) hl.window_rule(spec(r)) end)
    each(rules.workspace, function(r) hl.workspace_rule(spec(r)) end)
    each(rules.layer, function(r) hl.layer_rule(spec(r)) end)

    local autostart = data("autostart.lua", {})
    hl.on("hyprland.start", function()
        each(autostart, function(a) hl.exec_cmd(expand(a.cmd)) end)
    end)

    local user, err = loadfile(dir .. "user.lua")
    if user then
        user()
    elseif not tostring(err):find("No such file", 1, true) then
        error("hyperspace: user.lua: " .. tostring(err))
    end
end
