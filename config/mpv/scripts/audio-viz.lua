-- Minimal audio visualizer: when a file has no video track and no cover
-- art, render a visualization instead of a black window.
--
-- Each file gets a random preset and a random color (configurable in
-- script-opts/audio-viz.conf). Live controls (script-bindings):
--   audio_viz/next    switch to the next preset
--   audio_viz/recolor pick a new random color
--   audio_viz/random  new random preset and color
-- Uses file-local lavfi-complex, so files with video are never touched.

local options = require "mp.options"

local o = {
    -- preset name, or "random"
    mode = "random",
    -- "random", "theme" (OSD selected color) or a hex color like "#1F8A8A"
    color = "random",
    -- presets used by mode=random and by audio-viz/next, comma separated
    presets = "waves,line,bars",
    -- rendered small on purpose; mpv upscales on the GPU
    width = 960,
    height = 540,
    fps = 30,
}
options.read_options(o, "audio-viz")

math.randomseed(os.time() + math.floor((mp.get_time() % 1) * 1e6))

-- Only cheap, flat 2D presets: FFT-heavy ones (showcqt, showspectrum,
-- avectorscope, ahistogram) made audio stutter on window resize.
-- Each preset returns a filter chain from [a] to an unscaled video stream [v].
-- c = { hex = "RRGGBB", r = 0..1, g = 0..1, b = 0..1 }
local PRESETS = {
    waves = function(W, H, F, c)
        return string.format("showwaves=s=%dx%d:r=%d:mode=cline:scale=sqrt:draw=full:colors=0x%s",
            W, H, F, c.hex)
    end,
    line = function(W, H, F, c)
        return string.format("showwaves=s=%dx%d:r=%d:mode=p2p:scale=cbrt:draw=full:colors=0x%s",
            W, H, F, c.hex)
    end,
    bars = function(W, H, F, c)
        return string.format("showfreqs=s=%dx%d:mode=bar:ascale=sqrt:fscale=log:win_size=2048:colors=0x%s|0x%s",
            W, H, c.hex, c.hex)
    end,
}

local pool = {}
for name in o.presets:gmatch("[^,%s]+") do
    if PRESETS[name] then pool[#pool + 1] = name
    else mp.msg.warn("unknown preset: " .. name) end
end
if #pool == 0 then pool = { "waves" } end

local function hsv_to_rgb(h, s, v)
    local i = math.floor(h * 6)
    local f = h * 6 - i
    local p, q, t = v * (1 - s), v * (1 - f * s), v * (1 - (1 - f) * s)
    i = i % 6
    if i == 0 then return v, t, p elseif i == 1 then return q, v, p
    elseif i == 2 then return p, v, t elseif i == 3 then return p, q, v
    elseif i == 4 then return t, p, v else return v, p, q end
end

local function color_from_hex(hex)
    return {
        hex = hex:upper(),
        r = tonumber(hex:sub(1, 2), 16) / 255,
        g = tonumber(hex:sub(3, 4), 16) / 255,
        b = tonumber(hex:sub(5, 6), 16) / 255,
    }
end

-- mpv reports colors as #AARRGGBB (or #RRGGBB).
local function prop_hex(prop, fallback)
    local c = mp.get_property(prop, "")
    return c:match("^#%x%x(%x%x%x%x%x%x)$") or c:match("^#(%x%x%x%x%x%x)$") or fallback
end

local function pick_color()
    local hex = o.color:match("^#?(%x%x%x%x%x%x)$")
    if hex then return color_from_hex(hex) end
    if o.color == "theme" then return color_from_hex(prop_hex("osd-selected-color", "1F8A8A")) end
    -- random hue, saturated and bright enough to read on a dark background
    local r, g, b = hsv_to_rgb(math.random(), 0.55 + math.random() * 0.35, 0.85 + math.random() * 0.15)
    return color_from_hex(string.format("%02X%02X%02X",
        math.floor(r * 255 + 0.5), math.floor(g * 255 + 0.5), math.floor(b * 255 + 0.5)))
end

local function pick_preset(exclude)
    if o.mode ~= "random" and PRESETS[o.mode] and not exclude then return o.mode end
    if #pool == 1 then return pool[1] end
    local name
    repeat name = pool[math.random(#pool)] until name ~= exclude
    return name
end

local state = { aid = nil, preset = nil, color = nil }

local function build()
    local W, H, F = o.width, o.height, o.fps
    local bg = prop_hex("osd-outline-color", "0B0B0B")
    return string.format(
        "[aid%d] asplit [ao][a];" ..
        "[a] %s [v];" ..
        "color=c=0x%s:s=%dx%d:r=%d [bg];" ..
        "[bg][v] overlay=x=(W-w)/2:y=(H-h)/2:shortest=1:format=auto [vo]",
        state.aid, PRESETS[state.preset](W, H, F, state.color), bg, W, H, F)
end

local function apply(announce)
    mp.set_property("file-local-options/lavfi-complex", build())
    if announce then
        mp.osd_message(string.format("viz: %s  #%s", state.preset, state.color.hex), 2)
    end
end

mp.add_hook("on_preloaded", 50, function()
    state.aid = nil
    for _, t in ipairs(mp.get_property_native("track-list", {})) do
        if t.type == "video" then return end -- real video or cover art: leave it
        if t.type == "audio" and not state.aid then state.aid = t.id end
    end
    if not state.aid then return end
    state.preset = pick_preset(state.preset ~= nil and o.mode == "random" and state.preset or nil)
    state.color = pick_color()
    apply(false)
end)

local function active() return state.aid ~= nil and mp.get_property("lavfi-complex", "") ~= "" end

mp.add_key_binding(nil, "next", function()
    if not active() then return end
    local idx = 1
    for i, name in ipairs(pool) do if name == state.preset then idx = i % #pool + 1 end end
    state.preset = pool[idx]
    apply(true)
end)

mp.add_key_binding(nil, "recolor", function()
    if not active() then return end
    state.color = pick_color()
    apply(true)
end)

mp.add_key_binding(nil, "random", function()
    if not active() then return end
    state.preset = pick_preset(state.preset)
    state.color = pick_color()
    apply(true)
end)
