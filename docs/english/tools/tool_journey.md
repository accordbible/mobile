# Journey Builder

Plot multi-stop biblical journeys—from Abraham's migration to Paul's missionary voyages—on an interactive **Leaflet** route map (`JourneyTool.vue`) with leg-by-leg distances, drag-and-drop stop ordering, location articles, itinerary copying, and shareable PNG exports.

---

## Step-by-Step User Guide

1. **Open Journey Builder**:
   - **Left Drawer → Search Tools → Journey**,
   - **Bible Reader → Chapter Tools (`list_alt`) → Chapter Journey** (or **Verse Context Menu → Journey**), or
   - Send pins directly from [Bible Maps](tool_maps.md) using the **Route (`route`)** button.
2. **Add Stops**:
   - Enter a **Journey Title** (saved automatically).
   - Search for a place or passage in the input box and tap **Add (`add`)** (or pick from autocomplete suggestions).
   - Tap the **Chapter button (`menu_book`)** to append every place mentioned in the current Bible chapter in one tap.
3. **Order & Edit the Route**:
   - Drag and drop stops (or use **Move Up `arrow_upward` / Move Down `arrow_downward`**) to match the sequence of the journey.
   - Each leg displays its distance in **`km`** or **`miles`**, with the total journey distance shown in the header.
   - Tap **Reverse (`swap_vert`)** to flip the entire itinerary direction instantly.
   - Tap **Article (`article`)** on any stop to read its encyclopedia/location entry.
   - Tap **Remove (`close`)** to drop a stop or **Clear (`clear`)** to start fresh.
4. **Copy or Export**:
   - Tap **Copy Itinerary (`content_copy`)** to copy the ordered stop list and distances.
   - Tap **Export Image (`image`)** to render and save/share a PNG route map (`RenderJourneyMap` + `SavePNG`).

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [JourneyTool.vue](../../../frontend/src/components/tools/JourneyTool.vue) (577 lines, powered by `leaflet`) |
| **Backend RPCs** | `ListMapPlaces()`, `SearchMapLocations(query)`, `GetLocationArticle(path)`, `RenderJourneyMap(stops)`, `SavePNG(defaultName, payload)` |
| **Map Rendering** | [go/journey_map.go](../../../go/journey_map.go), [go/map_tiles.go](../../../go/map_tiles.go), [go/internal/mapimg/render.go](../../../go/internal/mapimg/render.go) |
| **Tile Fallback** | Offline/cached map tiles served via `/maptile/...` so routes stay legible even without cellular signal. |
