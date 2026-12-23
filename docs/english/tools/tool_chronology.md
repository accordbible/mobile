# Bible Chronology

**Bible Chronology** lets you search and browse dated biblical events—connecting kings, prophets, journeys, and historical milestones directly to their Scripture passages.

---

## Step-by-Step User Guide

1. **Open Bible Chronology**: Go to **Left Drawer → Study Tools → Bible Chronology**.
2. **Search or Filter Events**: Type a keyword (e.g., `Exodus`, `David`, `exile`, `Pentecost`), person name, or year range.
3. **Jump to Scripture**: Tap any Bible reference inside a chronology entry to open that passage directly in **Area 1** (Bible Reader).
4. **Cross-Study**: Open **Bible Timelines** or **Maps** in a split pane / Multi-Tool card to visualize the era geographically and chronologically at the same time.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Frontend View** | [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (tab title: `Chronology`) |
| **Backend RPC** | `GetChronology(query string) []staticdata.BibleEvent` in [go/app.go](../../../go/app.go) |
| **Static Dataset** | Embedded inside [go/internal/staticdata/staticdata.go](../../../go/internal/staticdata/staticdata.go) and `static_data.json` (zero extra downloads required, 100% offline). |
| **Query Engine** | Accessible via triple-colon API queries in [go/internal/api/query_engine.go](../../../go/internal/api/query_engine.go). |
