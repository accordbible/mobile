# Bible Maps

Explore biblical geography on an interactive **Leaflet** map (`MapTool.vue`)—search places or Scripture references, measure straight-line distances (`km` / `miles`), view every mapped place at once, export high-resolution PNG images, and send places directly into **Journey Builder**.

---

## Step-by-Step User Guide

1. **Open Bible Maps**:
   - **Left Drawer → Search Tools → Maps**, or
   - **Bible Reader → Chapter Tools (`list_alt`) → Chapter Map** to plot every place mentioned in the current chapter automatically!
2. **Search Places or Passages**:
   - Type a place name (e.g., `Jerusalem`, `Ephesus`, `Patmos`) or a verse reference (e.g., `Acts 13`, `Gen 12:1-9`) in the search box.
   - Tap autocomplete suggestions or press **Enter** / the **Search (`search`)** button to add pins.
   - Tap **History (`history`)** (or press **Arrow Up**) to recall your last query.
3. **Explore & Measure Distances**:
   - Tap **Globe (`public`)** to display every mapped biblical location.
   - Tap **Fit Markers (`center_focus_strong`)** to zoom cleanly around your current pins.
   - Choose **From** and **To** locations and toggle **`km` / `miles`** to calculate the exact distance between them.
   - Tap any item in the virtual-scrolled location list below the map to center and inspect its coordinates.
4. **Export or Build a Journey**:
   - Tap **Image (`image`)** to render and save/share a crisp PNG map (`RenderMapPicture` + `SavePNG`).
   - Tap **Route (`route`)** to send the active pins straight into [Journey Builder](tool_journey.md).
   - Tap **Clear (`clear`)** to remove all markers.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [MapTool.vue](../../../frontend/src/components/tools/MapTool.vue) (551 lines, powered by `leaflet`) |
| **Backend RPCs** | `ListMapPlaces()`, `SearchMapLocations(query)`, `GetLocations()`, `GetLocationPoints(paths)`, `GetLocationArticle(path)`, `RenderMapPicture(places, fromID, toID)`, `SavePNG(defaultName, payload)` |
| **Map Tiles Route** | `GET /maptile/...` handled by [go/map_tiles.go](../../../go/map_tiles.go) |
| **PNG Rendering** | [go/journey_map.go](../../../go/journey_map.go) & [go/internal/mapimg/render.go](../../../go/internal/mapimg/render.go) (pure-Go PNG rendering, zero browser dependency) |
| **Static Coordinates** | [go/internal/staticdata/staticdata.go](../../../go/internal/staticdata/staticdata.go) (`GetLocations`) |
