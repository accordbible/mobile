# Cross-References

Trace Scripture interpreting Scripture with **Cross-References** (`CrossReferencesTool.vue`), featuring passage search, OT/NT/Apocrypha match counts, interactive **distribution bar charts** with one-tap book filtering, PNG chart export, and multi-format export.

---

## Step-by-Step User Guide

1. **Open Cross-References**:
   - **Left Drawer → Study Tools → Cross-references**, or
   - **Verse Context Menu → Cross-references** on any verse.
2. **Search or Sync**: With **Sync** on, Area 1 verse changes update cross-references automatically. Or enter any reference with book autocomplete (tap **History `history`** / **Arrow Up** to recall your last query).
3. **Visualize the Distribution Chart**:
   - Tap **Distribution (`bar_chart`)** to toggle a chart showing where cross-references cluster across the Bible.
   - Review the compact summary counters (`OT · NT · Apocrypha · total`).
   - **Tap a bar** to filter results to that single book; tap **Reset Filter (`filter_alt_off`)** to restore all hits.
   - Tap **Image (`image`)** to save/share the chart as a PNG.
4. **Export**: Tap **Download (`download`)** to copy or export cross-references offline.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CrossReferencesTool.vue](../../../frontend/src/components/tools/CrossReferencesTool.vue) (550 lines, shared with [Treasury / TSKe](tool_treasury.md)) |
| **Backend RPCs** | `GetXrefs(bible, b, c, v, query)`, `GetXrefsAll(...)`, `GetCRBooks()` |
| **Chart Export** | [chartImage.ts](../../../frontend/src/utils/chartImage.ts) + `SavePNG` |
| **Backend Tests** | `go/internal/db/xref_integration_test.go`, `go/internal/staticdata/cr_books_test.go` |
