-- Run from the repository root: lua5.1 tests/lua/test_json_numbers.lua
-- Checks the text encodeJSON writes for numbers: integers must keep every
-- digit, decimals must keep enough precision, and non-finite values must
-- still give valid JSON.

addModEventListener = function() end
Class = function(_, base) return { __index = base } end
InitEventClass = function() end
Event = {}

dofile("FS25_FarmMonitor/FarmMonitor.lua")

local failures, passes = 0, 0
local function enc(value, expected, label)
    local actual = FarmMonitor:encodeJSON(value)
    if actual == expected then
        passes = passes + 1
    else
        failures = failures + 1
        print(string.format("FAIL %s: got %s, want %s", label, actual, expected))
    end
end

enc(0, "0", "zero")
enc(42, "42", "small integer")
enc(-17, "-17", "negative integer")
enc(1234567, "1234567", "large integer (silo litres)")
enc(1250000, "1250000", "round large integer (loanMax)")
enc(4545127, "4545127", "money as integer")
enc(2 ^ 53 - 1, "9007199254740991", "largest exact integer")
enc(4545127.35, "4545127.35", "money with cents")
enc(0.33951234, "0.33951234", "small decimal (price per litre)")
enc(0.1, "0.1", "decimal without float noise")
enc(-2.5, "-2.5", "negative decimal")
enc(1e20, "1e+20", "integer beyond 2^53 stays in exponent form")
enc(0 / 0, "null", "nan")
enc(1 / 0, "null", "inf")
enc(-1 / 0, "null", "-inf")

print(string.format("%d passed, %d failed", passes, failures))
if failures > 0 then os.exit(1) end
