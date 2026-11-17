-- Run a Hyprland Lua config against a recording mock of the `hl` API and print
-- every call in a normalized form, so two configs can be compared without
-- Hyprland: lua tests/hlmock.lua path/to/hyprland.lua
--
-- Normalization: dispatchers are recorded as path + args; hl.config calls are
-- deep-merged; bind descriptions are dropped (they are new metadata);
-- hl.on handlers are run in place and their calls recorded under the event.

local calls = { monitor = {}, env = {}, curve = {}, animation = {}, device = {}, gesture = {},
    bind = {}, window_rule = {}, workspace_rule = {}, layer_rule = {}, exec = {}, config = {} }

local function ser(v)
    if type(v) == "table" then
        local keys = {}
        for k in pairs(v) do keys[#keys + 1] = k end
        table.sort(keys, function(a, b) return tostring(a) < tostring(b) end)
        local parts = {}
        for _, k in ipairs(keys) do parts[#parts + 1] = tostring(k) .. "=" .. ser(v[k]) end
        return "{" .. table.concat(parts, ",") .. "}"
    elseif type(v) == "string" then
        return string.format("%q", v)
    end
    return tostring(v)
end

local function merge(dst, src)
    for k, v in pairs(src) do
        if type(v) == "table" and type(dst[k]) == "table" and v.colors == nil then
            merge(dst[k], v)
        else
            dst[k] = v
        end
    end
end

local function namespace(path)
    return setmetatable({}, {
        __index = function(_, k)
            local p = path == "" and k or (path .. "." .. k)
            return namespace(p)
        end,
        __call = function(_, ...)
            return { __dsp = path, args = { ... } }
        end,
    })
end

local current_event = nil
hl = {
    dsp = namespace(""),
    monitor = function(s) table.insert(calls.monitor, ser(s)) end,
    env = function(k, v) table.insert(calls.env, ser({ k, v })) end,
    config = function(t) merge(calls.config, t) end,
    curve = function(name, s) table.insert(calls.curve, ser({ name, s })) end,
    animation = function(s) table.insert(calls.animation, ser(s)) end,
    device = function(s) table.insert(calls.device, ser(s)) end,
    gesture = function(s) table.insert(calls.gesture, ser(s)) end,
    window_rule = function(s) table.insert(calls.window_rule, ser(s)) end,
    workspace_rule = function(s) table.insert(calls.workspace_rule, ser(s)) end,
    layer_rule = function(s) table.insert(calls.layer_rule, ser(s)) end,
    bind = function(keys, dsp, opts)
        local o = {}
        for k, v in pairs(opts or {}) do
            if k ~= "description" and k ~= "desc" then o[k] = v end
        end
        table.insert(calls.bind, ser({ keys = keys, dsp = dsp, opts = o }))
    end,
    exec_cmd = function(cmd, rules) table.insert(calls.exec, ser({ current_event or "now", cmd, rules })) end,
    on = function(event, fn)
        current_event = event
        fn()
        current_event = nil
    end,
}

local path = assert(arg[1], "usage: lua hlmock.lua hyprland.lua")
dofile(path)

local order = { "monitor", "env", "exec", "curve", "animation", "device", "gesture", "bind",
    "window_rule", "workspace_rule", "layer_rule" }
for _, kind in ipairs(order) do
    for i, c in ipairs(calls[kind]) do
        print(kind .. "[" .. i .. "] " .. c)
    end
end
print("config " .. ser(calls.config))
