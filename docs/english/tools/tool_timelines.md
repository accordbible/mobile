# Bible Timelines

**Bible Timelines** gives you instant offline access to high-resolution historical and biblical timeline charts organized by era, book, and theme—complete with zoom/pan viewing and PNG/file export.

---

## Step-by-Step User Guide

1. **Open Bible Timelines**:
   - From **Left Drawer → Study Tools → Bible Timelines**, or
   - From **Bible Reader → Book Tools (`collections_bookmark`) → Bible Timelines**.
2. **Browse & Pick a Timeline**: Select a category and timeline chart from the list.
3. **Inspect Details**: Zoom and scroll smoothly on both phones and tablets to read dates, reigns, prophets, and parallel empires.
4. **Export**: Use the export action to save or share a timeline chart via the native Android/iOS share sheet (`ExportTimeline`).

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Frontend View** | [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (tab title: `Timelines`) |
| **Backend RPCs** | `GetTimelines()` (returns `map[string][]string`), `ExportTimeline(name)` in [go/app.go](../../../go/app.go) |
| **Media Route** | `GET /timelines/<path>` in [go/server.go](../../../go/server.go) serves assets from `<DataDir>/books/Timelines/`. |
| **URL Rewriting** | `rewriteMediaURLs()` in [go/mobile_runtime.go](../../../go/mobile_runtime.go) prefixes `/timelines/` with the active loopback URL. |
