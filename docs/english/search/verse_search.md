# Bible Verse Search

Search across **one or multiple Bible translations** simultaneously with **Verse Search** (`VerseSearchView.vue`)—supporting **Literal**, **Regex**, and **Smart** search modes, book filters, search history, in-memory RAM caching, and **TXT / DOCX / XLSX** export.

---

## Step-by-Step User Guide

1. **Open Verse Search**:
   - **Left Drawer → Search Tools → Verses**,
   - **Selection Action Bar → Search Bible**, or
   - Enter keywords in **Quick Search (`Cmd/Ctrl + F`)**.
2. **Choose a Search Mode**:
   - **Literal (`1`)**: Exact phrase or word matching.
   - **Regex (`2`)**: Full regular expression pattern matching for advanced scholars.
   - **Smart (`3`)**: Flexible / fuzzy matching that handles spelling variations, multi-word concepts, and `ABHL`/`ABGL`/Strong's IDs (`ABHL7767`, `ABGL26`, `H2617`, `G26`).
3. **Enter Your Query**:
   - Type words, phrases, or verse references (autocomplete suggests book names across languages).
   - Tap **History (`history`)** to recall or clear recent searches, or press **Arrow Up** to restore your last query.
4. **Speed Up Repeated Searches**: Toggle **Settings → Toggle Features → In-Memory Search** to cache Bible search indexes in RAM.
5. **Export Results**: Tap **Download (`download`)** to export displayed (or full) results as **`.txt`**, **`.docx`**, or **`.xlsx`**.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [VerseSearchView.vue](../../../frontend/src/components/search/VerseSearchView.vue) (1,349 lines) |
| **Backend RPCs** | `SearchBible(query, bibles, bookFilter, mode, caseSensitive)`, `SearchBibleAll(...)` |
| **Backend Packages** | `go/internal/db/bible_search_cache.go`, `go/internal/db/smart_search.go`, `go/internal/db/fuzzy.go`, `go/internal/db/bibles.go` |
| **Search Helper** | `searchableBible()` in [bibleOptions.ts](../../../frontend/src/utils/bibleOptions.ts) maps audio-only codes (`BHS5`, `OGNT`, `AHB`, `AGNT`) onto `AHGB` for text search. |
| **Exports** | `ExportTXT`, `ExportDOCX`, `ExportXLSX` in `go/internal/export/export.go`. |
