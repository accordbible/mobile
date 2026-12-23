# Study & Reference Search

Search and browse **Lexicons**, **Dictionaries**, **Encyclopedias**, **Topics**, **Bible Characters**, **Locations**, **Names**, and the **API Query Console** inside one unified, keyboard-and-touch-friendly browser (`ReferenceSearchView.vue`).

---

## Step-by-Step User Guide

1. **Open Any Reference Search Tool**:
   - From **Left Drawer → Search Tools**: **Topics**, **Characters**, **Locations**, **Dictionaries**, **Encyclopedia**, or **Lexicons**.
   - Or select a word in the Bible Reader and choose **Selection Action Bar → Search Tools (`construction`)**.
2. **Switch Modules**:
   - In **Lexicons**, pick your lexicon module from the dropdown.
   - In **Encyclopedias**, pick and filter installed encyclopedias.
3. **Browse or Search with Live Suggestions**:
   - Tap **Menu (`menu` / `menu_open`)** to show or hide the entry list sidebar.
   - Type in the search box to see instant autocomplete suggestions (tap or use Arrow keys + Enter).
   - Tap **History (`history`)** / **Arrow Up** to restore your previous query.
4. **One-Tap Cross-Tool Actions**:
   - **Show All Verses (`auto_stories`)**: Opens every verse linked to the current topic/entry.
   - **Relationships (`hub`)** *(Characters)*: Jumps straight into [Family Tree & Relationship Graphs](../tools/tool_family_graph.md).
   - **Maps (`map`)** *(Locations)*: Pins the location on [Bible Maps](../tools/tool_maps.md).
5. **Export Entries**: Tap **Download (`download`)** to export articles as **`.txt`**, **`.docx`**, or **`.xlsx`** (for Bible Names spreadsheets).

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [ReferenceSearchView.vue](../../../frontend/src/components/search/ReferenceSearchView.vue) (814 lines) |
| **Backend RPCs** | `GetLexiconEntry`, `ListLexiconTopics`, `SearchLexiconTopics`, `GetDictionaryEntry`, `SearchDictionary`, `ListDictionaryTitles`, `SearchDictionaryTitles`, `GetEncyclopediaEntry`, `SearchEncyclopedia`, `ListEncyclopediaTitles`, `SearchEncyclopediaTitles`, `GetEXLBEntry`, `SearchEXLB`, `ListEXLBTitles`, `SearchEXLBTitles`, `ExecuteAPIQuery` |
| **Backend Files** | `go/internal/db/study_search_cache.go`, `go/internal/db/tools.go`, `go/internal/api/query_engine.go` |
| **Tests** | `go/internal/db/lexicon_browse_test.go`, `lexicon_search_test.go`, `study_titles_test.go`, `study_html_test.go`, `location_test.go` |
