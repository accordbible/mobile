# Bible Commentary

Read and search **30+ offline Bible commentaries** (`CommentaryTool.vue`) synced live to your active passage—complete with quick module switching, book autocomplete, query history, copy, and `.txt`/`.docx` export.

---

## Step-by-Step User Guide

1. **Open Commentary**:
   - **Left Drawer → Study Tools → Commentary**, or
   - Tap **Verse Context Menu → Commentary** on any verse.
2. **Switch Commentary Module**: Tap the module dropdown (left side of the toolbar) and type to filter your installed commentaries. Pin your favorites in **Settings → Bible & Study Resources → Favorite Commentaries**.
3. **Jump to Any Passage**:
   - When **Sync** is enabled, scrolling/selecting verses in Area 1 updates the commentary automatically.
   - Or type a reference (e.g., `Rom 8:28`, `John 3:16-21`) with book autocomplete and tap **Search (`search`)**.
   - Tap **History (`history`)** or press **Arrow Up** to recall your previous passage.
4. **Follow Embedded Links**: Tap any Scripture citation, Strong's link, or cross-reference inside the commentary to inspect it without losing your place.
5. **Copy or Export**: Tap **Download (`download`)** to **Copy**, export as **`.txt`**, or export as **`.docx`**.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CommentaryTool.vue](../../../frontend/src/components/tools/CommentaryTool.vue) (317 lines) |
| **Backend RPCs** | `GetCommentary(module, b, c, v)`, `GetCommentarySpan(module, b, c, verses)`, `CommentaryPassages(query)`, `ExportTXT`, `ExportDOCX` |
| **Backend Files** | `go/internal/db/tools.go` (tests: `go/internal/db/commentary_test.go`) |
| **Resource Discovery** | Installed `.commentary` SQLite modules populate `store.resources.commentaries` and `commentary_names`. |
| **Media & Links** | `rewriteMediaURLs()` rewrites `/dbimage/` and `/bookmedia/` URLs; `useBibleEvents.ts` delegates link clicks. |
