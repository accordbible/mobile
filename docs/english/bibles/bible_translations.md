# Bible Translations & Reader Features

The **Bible Reader** (`BibleReaderView.vue`) is the heart of **AccordBible Mobile**. It supports **100+ offline translations**, parallel reading, study-book introductions, reverse interlinear glosses, inline note markers, verse highlights, and rich book/chapter/verse action menus.

---

## Step-by-Step User Guide

### 1. Switching Translations
- **Toolbar Selector (`BibleSelector.vue`)**: Tap the version abbreviation (e.g., `NET`, `KJV`, `AHGB-Int`) to choose from grouped **Original languages** and **Translations**—filterable by code or full title.
- **Left Drawer (`LeftDrawer.vue`)**: Tap your pinned **Primary** or **Secondary** Bible, or flip the **Bible Area / Tool Area** toggle at the top of the drawer to open a second translation in Area 2 for side-by-side parallel reading.
- **More Bibles (`BibleSelectionDialog.vue`)**: Opens a full picker (with optional compact **Bible Grid** mode via **Settings → Toggle Features → Bible Grid**).

### 2. Navigating Books, Chapters & Verses
- Use the **Book**, **Chapter**, and **Verse** selectors in the reader toolbar. Typing in the Book menu matches abbreviations and full names across **English**, **Traditional Chinese**, and **Simplified Chinese**.
- Swipe/scroll seamlessly through the chapter. On phones, tap the **Focus Mode** button to hide toolbars for distraction-free reading.

### 3. Parallel Reading & Version Swap
- **In Area 1**: Tap the **Parallel Split** icon (`vertical_split`) in the reader toolbar to open a parallel translation in Area 2, synced to the same chapter.
- **In Area 2**: When viewing a Bible in Area 2, tap the **Swap Versions** icon (`swap_horiz`) to instantly swap Area 1 and Area 2 translations.

### 4. Book Tools Menu (`collections_bookmark`)
Highlighted in secondary color when you have a saved Book Note:
- **Bible Timelines** & **Introduction** (when the active study Bible includes a book introduction article)
- **Book Analysis sections**
- **Book Study** (multi-tool launch), **Book Indexes**, and **Book Note**

### 5. Chapter Tools Menu (`list_alt`)
Highlighted in secondary color when you have a saved Chapter Note:
- **Copy Chapter** & **Bookmark Chapter**
- **Bible Audio** & **Bible Podcast**
- **Chapter Comparison** & **Chapter Summary**
- **Chapter Map** & **Chapter Journey**
- **Chapter Study** (multi-tool launch), **Chapter Indexes**, **Chapter Note**, and **Add to Notepad**

### 6. Verse Tools & Context Menu (`format_list_bulleted` or tap a verse number)
Opens [VerseContextMenu.vue](selection_and_context_menu.md) for Copy, Bookmark, Audio, X-Refs, TSKe, Commentary, Journey, Morphology, Verse Comparison, Verse Deep Dive, Passage Overview, Verse Indexes, Verse Note, Add to Notepad, Quote in Agents, and **Highlight Colors**.

### 7. Reverse Interlinear & Note Markers
- Toggle **Settings → Toggle Features → Reverse Interlinear** to overlay original-language glosses on supported translations (and **Larger Interlinear** for easier touch reading).
- Toggle **Settings → Toggle Features → Note Markers** to show inline indicators on verses with saved notes.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Components** | [BibleReaderView.vue](../../../frontend/src/components/bibles/BibleReaderView.vue), [BibleSelector.vue](../../../frontend/src/components/common/BibleSelector.vue), [BibleSelectionDialog.vue](../../../frontend/src/components/common/BibleSelectionDialog.vue) |
| **Option & Canon Logic** | [bibleOptions.ts](../../../frontend/src/utils/bibleOptions.ts) — `renameBible()`, `bibleContainingBook()` (prevents NT refs in LXX-only readers and LXX-only refs like Baruch/Sirach in Protestant canons), `groupedBibleOptions()`, `bookMatches()`. |
| **Backend RPCs** | `GetBibleChapterHTML(bible, b, c)`, `GetBibleChapterVerses(bible, b, c)`, `GetBibleBookList(bible)`, `GetBibleChapterList(bible, b)`, `GetBibleVerseList(bible, b, c)`, `GetStudyArticle(bible, book)`, `HasStudyArticle(bible, book)`, `GetReverseInterlinear(bible, b, c)`. |
| **Backend Packages** | `go/internal/db/bibles.go`, `go/internal/db/reverse_interlinear.go`, `go/internal/parser/html_tags.go`. |
| **Event Delegation** | [useBibleEvents.ts](../../../frontend/src/composables/useBibleEvents.ts) handles clicks on verse numbers, Strong's links, note markers, and word notes inside rendered HTML. |
| **Media URL Rewriting** | `rewriteMediaURLs()` in [go/mobile_runtime.go](../../../go/mobile_runtime.go) ensures embedded images/audio load over the ephemeral loopback port. |
