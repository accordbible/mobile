# Book, Chapter & Verse Indexes

Discover every **person, place, topic, theme, clause, and vocabulary item** connected to the current book, chapter, or verse—powered by **Scope Index** (`ScopeIndexTool.vue`). Filter chips live, expand an inline **Leaflet map** of all places in scope, and export a formatted **Study Sheet**.

---

## Step-by-Step User Guide

1. **Open Any Index Scope**:
   - **Book Indexes**: Left Drawer → **Study Tools → Book Indexes** (or **Bible Reader → Book Tools → Book Indexes**).
   - **Chapter Indexes**: Left Drawer → **Study Tools → Chapter Indexes** (or **Chapter Tools → Chapter Indexes**).
   - **Verse Indexes**: Left Drawer → **Study Tools → Verse Indexes** (or **Verse Context Menu → Verse Indexes**).
2. **Navigate & Filter**:
   - Use **Previous (`chevron_left`)** / **Next (`chevron_right`)** or type a passage and tap **Search (`search`)**.
   - Type into **Type to filter** to narrow down chips across sections instantly.
3. **Explore Categories**:
   - Tap any collapsible section header to lazy-load its chips (people, locations, topics, themes, vocabulary, etc.).
   - Tap a chip to inspect its article or jump to related passages.
4. **Built-in Map & Study Sheet Export**:
   - Expand the **Map (`map`)** section at the top to view pins for every location in the book/chapter directly inline—or tap the toolbar **Map (`map`)** icon to send them to [Bible Maps](tool_maps.md).
   - Tap **Download (`download`)** to **Copy** or export the complete **Study Sheet**.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [ScopeIndexTool.vue](../../../frontend/src/components/tools/ScopeIndexTool.vue) (899 lines, handles `BookIndex`, `ChapterIndex`, and `Indexes`) |
| **Backend RPCs** | `GetScopeIndex(b, c)`, `GetScopeIndexSection(b, c, section)`, `GetScopeVocabulary(b, c, bible)`, `GetIndexes(b, c, v)`, `GetIndexSection(b, c, v, section)`, `GetVerseIndexSection(b, c, v, section)`, `GetLocationPoints(paths)` |
| **Backend Files** | `go/internal/db/index_search.go`, `go/internal/db/vocabulary.go` |
| **Lazy Loading** | Sections load on demand when expanded (`sectionOpen[key]` / `sectionLoaded[key]`) so mobile memory stays light. |
