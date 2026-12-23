# Bible Names Directory

Search and discover the **meanings, etymologies, and cross-references** of thousands of biblical people and place names—completely offline.

---

## Step-by-Step User Guide

1. **Open Bible Names**: Launch from **Quick Search**, **Scope Index**, or **Search Tools → Characters / Locations / Names**.
2. **Search by Name or Meaning**: Type a name (e.g., `Isaac`, `Bethlehem`, `Peter`) or a meaning keyword (e.g., `laughter`, `house of bread`, `rock`).
3. **Inspect & Cross-Link**: Tap any entry to read its meaning and jump directly to related Scripture passages or encyclopedia entries.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [NamesTool.vue](../../../frontend/src/components/tools/NamesTool.vue) (179 lines) |
| **Backend RPCs** | `ListBibleNames()`, `SearchBibleNames(query)`, `GetBibleNames(query)` |
| **Static Dataset** | [go/internal/staticdata/names.go](../../../go/internal/staticdata/names.go) (tests: `go/internal/staticdata/names_test.go`) |
