-- Run from the repository root: lua5.1 tests/lua/test_farm_export.lua
-- Loads FarmMonitor.lua with minimal game stubs and checks the farm.json
-- export: farm finances, the in-game calendar, and the isolation of its
-- failures from the goods export that follows it.

addModEventListener = function() end
Class = function(_, base) return { __index = base } end
InitEventClass = function() end
Event = {}
MathUtil = { round = function(v, p)
    local m = 10 ^ (p or 0)
    return math.floor(v * m + 0.5) / m
end }

dofile("FS25_FarmMonitor/FarmMonitor.lua")

local failures, passes = 0, 0
local function eq(actual, expected, label)
    if actual == expected then
        passes = passes + 1
    else
        failures = failures + 1
        print(string.format("FAIL %s: got %s, want %s", label, tostring(actual), tostring(expected)))
    end
end

local farms = {
    [1] = { name = "My farm", money = 9810760.5, loan = 20000, loanMax = 500000 },
}
g_farmManager = { getFarmById = function(_, id) return farms[id] end }
g_currentMission = {
    environment = {
        currentYear = 2, currentPeriod = 6, currentDayInPeriod = 3, daysPerPeriod = 4,
        currentMonotonicDay = 27, currentSeason = 1, currentHour = 14, currentMinute = 35,
    },
    missionInfo = { timeScale = 5 },
    getFarmId = function() return 1 end,
}

-- collectFarm reads the farm's finances.
local f = FarmMonitor:collectFarm(1)
eq(f.name, "My farm", "farm name")
eq(f.money, 9810760.5, "farm money")
eq(f.loan, 20000, "farm loan")
eq(f.loanMax, 500000, "farm loanMax")
eq(FarmMonitor:collectFarm(7), nil, "unknown farm gives nil")

-- collectGameTime reads the raw calendar.
local t = FarmMonitor:collectGameTime()
eq(t.year, 2, "gameTime year")
eq(t.period, 6, "gameTime period")
eq(t.dayInPeriod, 3, "gameTime dayInPeriod")
eq(t.daysPerPeriod, 4, "gameTime daysPerPeriod")
eq(t.monotonicDay, 27, "gameTime monotonicDay")
eq(t.season, 1, "gameTime season")
eq(t.hour, 14, "gameTime hour")
eq(t.minute, 35, "gameTime minute")
eq(t.timeScale, 5, "gameTime timeScale")

g_currentMission.missionInfo = nil
eq(FarmMonitor:collectGameTime().timeScale, nil, "no missionInfo gives nil timeScale")
g_currentMission.missionInfo = { timeScale = 5 }

-- Without a farm manager, collectFarm gives nil instead of failing.
local savedManager = g_farmManager
g_farmManager = nil
eq(FarmMonitor:collectFarm(1), nil, "no farm manager gives nil")
g_farmManager = savedManager

-- collectAndSave writes farm.json, and a failure inside the farm export does
-- not stop goods.json. writeJSON is captured instead of writing files.
getDate = function() return "2026-11-28T19:00:00" end
g_modIsLoaded = {}
FarmMonitor.savegameName = "savegame2"
FarmMonitor.savegameId = "MAP_savegame2"
FarmMonitor.paths = {
    silos = "silos.json", productions = "productions.json", husbandries = "husbandries.json",
    farm = "farm.json", goods = "goods.json",
}
FarmMonitor.collectSilos = function() return FarmMonitor.arr() end
FarmMonitor.collectProductions = function() return FarmMonitor.arr() end
FarmMonitor.collectHusbandries = function() return FarmMonitor.arr() end
FarmMonitor.collectGoods = function() return FarmMonitor.arr() end

local written = {}
FarmMonitor.writeJSON = function(_, path, data) written[path] = data end

FarmMonitor:collectAndSave()
eq(written["farm.json"] ~= nil, true, "farm.json written")
eq(written["farm.json"].savegameId, "MAP_savegame2", "farm.json savegameId")
eq(written["farm.json"].farm.money, 9810760.5, "farm.json farm.money")
eq(written["farm.json"].gameTime.monotonicDay, 27, "farm.json gameTime.monotonicDay")
eq(written["goods.json"] ~= nil, true, "goods.json written")

local json = FarmMonitor:encodeJSON(written["farm.json"])
eq(json:find('"daysPerPeriod"', 1, true) ~= nil, true, "encoded farm.json has daysPerPeriod")
eq(json:find('"loanMax"', 1, true) ~= nil, true, "encoded farm.json has loanMax")

written = {}
g_currentMission.environment = nil
local printed = {}
local realPrint = print
print = function(msg) printed[#printed + 1] = msg end
FarmMonitor:collectAndSave()
print = realPrint
eq(written["farm.json"], nil, "failing farm export writes no farm.json")
eq(written["goods.json"] ~= nil, true, "goods.json still written after farm failure")
eq(printed[1] ~= nil and printed[1]:find("farm export", 1, true) ~= nil, true, "farm failure is logged")

print(string.format("%d passed, %d failed", passes, failures))
if failures > 0 then os.exit(1) end
