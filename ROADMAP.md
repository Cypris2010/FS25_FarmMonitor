# FarmMonitor Roadmap

## v0.2.2 — Bugfix: Productions with silo extension
- **Bug:** Production stock levels are not shown when a silo extension is connected
- **Cause:** `pp.storage:getCapacity(fillTypeId)` returns 0 when the storage is replaced by a silo extension — the `if capacity > 0` check then filters out every entry
- ✅ **Fix Lua:** `pp:getFillLevel/getCapacity` called directly on ProductionPoint instead of `pp.storage:`; entries with `level > 0` are exported even when `capacity == 0`
- ✅ **Fix Lua:** Production inputs read correctly from the global silo network — already solved by calling `pp:getFillLevel()` directly on ProductionPoint (confirmed in game)
- ✅ **Fix Dashboard:** Alert guard — fill-level alerts only when `capacity > 0` is known

## v0.2.3 — Bugfixes & QoL
- ✅ **Bug Lua:** Empty arrays serialised as `{}` instead of `[]`
- ✅ **Bug Lua:** Savegame switch without server restart — savegameDirectory comparison in `update()` detects a new savegame and resets the cache
- ✅ **Bug Lua:** Silo extension capacity in the Silos view — not reproducible, `storage.capacity` is correct in every tested extension

## v0.2.4 — Smart husbandry alerts & configurable warning levels
- ✅ **Lua:** `animalFood.json` exports `consumptionType` (SERIAL/PARALLEL) and `eatWeight` per food group
- ✅ **Dashboard:** Alert thresholds for PARALLEL animals (e.g. pigs) are scaled by `eatWeight` — a group with a 5% share only triggers an alert at `crit × 0.05`
- ✅ **Dashboard:** Bar colours (green/yellow/red) follow the same weighted scheme
- ✅ **Dashboard:** All alert thresholds (inputs, outputs, occupancy) configurable in Settings and persisted

## v0.3.0 — Goods overview & field overview
- ✅ **Lua:** All stock quantities aggregated by fill type across every source (silos + object storages + husbandry + productions + pallets + bales)
- ✅ **Lua:** Production inputs excluded from the goods aggregation
- ✅ **Lua:** UniqueId deduplication for storage locations sharing the same name
- ✅ **Lua:** Selling prices via `g_currentMission.storageSystem:getUnloadingStations()`:
  - Current price per station: `station:getEffectiveFillTypePrice(fillType)`
  - Best current price & best station
  - Price trend: FALLING / CLIMBING / GREAT_DEMAND (`station:getCurrentPricingTrend`)
  - Demand highlight: `station.greatDemandFillType`
- ✅ **Lua:** Maximum price across all 12 periods of the year, including the economic difficulty multiplier
- ✅ **Lua:** Best selling month per good
- ✅ **Dashboard:** "Goods" view — table with good, total quantity, current/maximum price & value, best month, price trend indicator, colour highlighting (blue ≥100%, dark green ≥95%, yellow ≥90%)
- ✅ **Dashboard:** Production usage indicator on goods cards
- ✅ **Dashboard:** Clickable input links in the Productions view → Goods view
- ✅ **Lua:** Field export via `g_farmlandManager.farmlands` + DensityMapModifier (3×3 grid, 60 s interval)
- ✅ **Lua:** Field data: area, fruit type & growth stage, harvest-ready flag, plough/fertiliser/lime/weed/mulch/stone state, ownership
- ✅ **Lua:** Soil state maximum values exported to `fieldMeta.json`
- ✅ **Dashboard:** "Fields" view — grid with field state (coloured bars), alerts for harvest-ready or neglected fields
- ✅ **Dashboard:** Projected harvest on field cards
- ✅ **Dashboard:** Per-field requirements calculator — seed, lime, fertiliser, herbicide
- ✅ **Dashboard:** Seed selector dropdown on field cards (pre-selects the current crop)
- ✅ **Dashboard:** Quicknav + responsive grid in the Productions and Husbandry views
- ✅ **Dashboard:** Card flash highlight on quicknav and cross-view navigation
- ✅ **Dashboard:** Safari CPU/GPU performance fix (mix-blend-mode removed)
- ✅ **Lua/modDesc:** Multiplayer enabled (`multiplayer supported="true"`)
- ✅ **Lua:** `isServer` guard in `update()` — skips execution on dedicated servers

## v0.4.0 — Object storages, AutoDrive & Courseplay integration

### Vehicles view
- ✅ **Lua:** `vehicles.json` exports every farm vehicle every 2 s: name, type, speed, fill levels (fuel/DEF/electric charge/methane), damage, operating hours, driver, engine state, position & rotation
- ✅ **Lua:** `vehicleMeta.json` exports static metadata every 10 s: brand, shop category, purchase price, ownership type (bought/leased), age, engine power (kW), working width, vehicle colours (hex, diagonally split circle)
- ✅ **Lua:** `vehicleCategories.json` exports shop categories once via `g_storeManager` + `ShopMenu`
- ✅ **Dashboard:** "Vehicles" view — fleet cards with name, brand, type icon, speed, fuel, damage, driver
- ✅ **Dashboard:** Vehicle detail panel — tanks, implements, operating hours, purchase price, working width, vehicle colour
- ✅ **Dashboard:** "Nearby" vehicle location — shows the closest field or hotspot
- ✅ **Dashboard:** Combination view — root vehicle + attached implements as stacked sections
- ✅ **Dashboard:** Category filter buttons (dynamic, only categories present)
- ✅ **Dashboard:** Free-text search, status filter, condition filter
- ✅ **Dashboard:** "Recently moved" sort mode (tracked client-side)
- ✅ **Dashboard:** AD/CP done pulse — the km/h block pulses after an AD/CP stop (configurable)
- ✅ **Dashboard:** Display options modal reworked (wider, 2-column layout)

### Object storages (pallet & bale storage)
- ✅ **Lua:** All storage sources exported via `g_currentMission.placeableSystem.placeables`:
  - ✅ Giants object storage (`spec_objectStorage`) — pallets, bales including fermentation status
  - ✅ Object storage mods (`spec_objectStorageMod`) — e.g. bale storage mods
  - ✅ Bunker silo (`spec_bunkerSilo`) — including fermentation status & compaction level
  - ✅ Manure heap (`spec_manureHeap`)
  - **Beehive pallets (`spec_beehivePalletSpawner`) — pendingLiters only in goods.json, no dedicated entry in the Silos view**
- ✅ **Lua:** Loose bales from `g_currentMission.itemSystem.itemsToSave` (Bale objects)
- ✅ **Lua:** Loose pallets & shipping containers from `g_currentMission.vehicleSystem.vehicles`
- ✅ **Lua:** uniqueId deduplication between object storage and the bale list
- ✅ **Dashboard:** Silos view shows every storage type (bunker silos, pallet/bale storage, manure heaps) with filter buttons + fermentation display — no separate "Storage" view needed

### AutoDrive integration
- ✅ **Lua:** `autoDriveMarkers.json` exports every marker (name, group, markerIndex) via an iterator trick over `sm:setFirstMarker(id)` — because `ADGraphManager` is not accessible from the FarmMonitor sandbox
- ✅ **Lua:** Incremental export every 60 s: quick test with `lastMaxId+1`, re-export only when new markers exist
- ✅ **Lua:** `vehicles.json` contains AutoDrive status per vehicle: `adActive`, `adMode`, `adDriverName`, `adDestination`, `adDestination2`, `adRemainingTime`, extended states (`adBlocked`, `adError`, `adOnRouteToRefuel`, `adOnRouteToPark`, `adIsLoading`, `adIsUnloading`, `adModeState`)
- ✅ **Lua:** IPC commands `autodrive.configure` (mode, marker1, marker2, fillType) and `autodrive.startStop`
- ✅ **Dashboard:** AutoDrive tab in the vehicle detail panel with mode dropdown, marker dropdowns, fill type dropdown, start/stop buttons
- ✅ **Dashboard:** Fleet card shows AutoDrive status with detailed badges (error, blocked, reversing, refuelling, parking, loading, unloading, CombineUnloader states)

### Courseplay integration
- ✅ **Lua:** `vehicles.json` contains Courseplay status per vehicle: `cpActive`, `cpStatus`, `cpJobType`, `cpWaypointCurrent`, `cpWaypointTotal`, `cpRemainingTime`
- ✅ **Dashboard:** Fleet card shows Courseplay status with detailed badges (stuck, no path, tank empty, repair, error, full, refuelling, blocked, weather, job types)
- ✅ **Dashboard:** Courseplay banner in the vehicle detail panel with job type, waypoint progress, remaining time

### Map view
- ✅ **Lua:** `mapMeta.json` exported once: `terrainSize`, `mapName`, `overviewDdsPath`, `savegameDir`
- ✅ **Lua:** `hotspots.json` exports every map hotspot once: name, type (SELLING_STATION, PRODUCTION_POINT, FUEL, SHOP, BEE, MISC, husbandry type), world coordinates
- ✅ **Lua:** `fields.json` contains the field polygon (`densityMapPolygon.pointsX/Z`) per field for the map overlay
- ✅ **Lua:** `vehicles.json` contains vehicle position (`x`, `z`) and heading (`rot`) for live tracking on the map
- ✅ **Lua:** Player positions included in `vehicles.json` (`playerSystem.players`)
- ✅ **Server:** `/api/map/overview` — reads `overview.dds` from the map directory or ZIP, decodes DDS → PNG, caches it in memory
- ✅ **Server:** `/api/map/heightmap` — heightmap endpoint
- ✅ **Dashboard:** "Map" view — map overview as background image (`overview.dds` → PNG)
- ✅ **Dashboard:** SVG overlay with three layers: field polygons, hotspot pins, vehicle pins
- ✅ **Dashboard:** Field polygons from `densityMapPolygon` correctly projected into map coordinates
- ✅ **Dashboard:** Hotspot pins colour-coded by type, with tooltip
- ✅ **Dashboard:** Vehicle pins updated live via SSE — colour-coded by type (tractor/combine/truck/trailer/player), with heading arrow
- ✅ **Dashboard:** Vehicle pins with smooth CSS motion interpolation (`transform 2s linear`)
- ✅ **Dashboard:** Zoom (mouse wheel + buttons), pan (drag), pinch-to-zoom (touch)
- ✅ **Dashboard:** IPC command `player.teleportToPlaceable` — teleport the player to a hotspot
- ✅ **Dashboard:** IPC command `vehicle.teleport` — teleport the player to a vehicle

## v0.6.0 — Field overview extensions
- **Lua:** Optional with the Precision Farming DLC (`g_modIsLoaded["FS25_precisionFarming"]`):
  - Soil moisture
  - N/P/K values (nitrogen, phosphorus, potassium)

## v0.7.0 — Mobile web & network
- **Server:** mDNS/Bonjour — announces itself as `farmmonitor.local` on the LAN
- **Server:** API versioning (`/api/v1/...`)
- **Dashboard:** Responsive layout for smartphone/tablet
- **Dashboard:** PWA manifest + offline support (installable as an app on the home screen)

## v0.8.0 — Historical data & alert notifications
- Time series for silo fill levels, prices, production output
- Charts in the dashboard
- Data persistence on the server (SQLite or CSV)
- **Dashboard:** Notification banner at the top of the dashboard on new alerts
  - Fingerprint-based delta tracking: each alert gets a stable key built from type + name + resource + level (e.g. `"husbandry:Chickens:water:crit"`)
  - `seenFingerprints` in localStorage (`farmmonitor_seen_alerts`) — no server state needed
  - After each SSE update: new fingerprints (not in seen) → show the banner; resolved fingerprints → remove from seen (allows re-triggering)
  - Banner shows the number of new alerts + the most severe level; click navigates to the Alerts view; dismiss adds the fingerprints to seen
  - Only `dashboard.html` is affected (~50–80 lines of JS + ~20 lines of CSS)

## v0.9.0 — Polish & QoL
- Localisation (DE/EN)
- **QoL Dashboard:** Alert thresholds (e.g. food below X%) configurable in Settings instead of hardcoded
