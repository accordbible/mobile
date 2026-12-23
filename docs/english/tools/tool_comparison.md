# Chapter & Verse Comparison

Compare multiple Bible translations (including original-language editions and Septuagint alignments) side by side with **Chapter Comparison** (`CompareChapterTool.vue`) and **Verse Comparison**. Toggle between **parallel columns** and **verse-by-verse** reading with **color-coded word diffs**.

---

## Step-by-Step User Guide

### Chapter Comparison
1. **Open Chapter Comparison**:
   - **Left Drawer → Study Tools → Chapter Comparison**, or
   - **Bible Reader → Chapter Tools (`list_alt`) → Chapter Comparison**.
2. **Choose Translations**: Use the multi-select **Version Picker** chip bar to add or remove translations (configure defaults in **Settings → Bible & Study Resources → Comparison Versions**).
3. **Navigate Chapters**: Use **Prev (`chevron_left`)** / **Next (`chevron_right`)**, or pick any book/chapter (typing supports English, Traditional Chinese, and Simplified Chinese).
4. **Switch Reading Mode**:
   - **Parallel Mode** (default): Full chapters displayed side by side.
   - **Verse-by-Verse Toggle**: Stacks translations for each verse together so wording differences stand out effortlessly on phones.
   - **Diff Toggle** (available in Verse-by-Verse mode): Highlights added, removed, and changed words between translations.

### Verse Comparison
1. Open **Left Drawer → Study Tools → Verse Comparison** (or **Verse Context Menu → Verse Comparison**).
2. Opens the active verse across your configured comparison versions inside the `Verses` view—automatically aligning Septuagint numbering (e.g., Psalm 10:1 ↔ LXX Psalm 9:22, Jeremiah 9:1 ↔ LXX Jeremiah 8:23) when comparing Hebrew and LXX editions!

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CompareChapterTool.vue](../../../frontend/src/components/tools/CompareChapterTool.vue) (591 lines) |
| **Verse Comparison Helper** | `verseComparisonBibles()` & `chapterComparisonBibles()` in [bibleOptions.ts](../../../frontend/src/utils/bibleOptions.ts) |
| **Word Diff Engine** | [wordDiff.ts](../../../frontend/src/utils/wordDiff.ts) (powered by `diff`) & `go/internal/parser/word_diff.go` |
| **Backend RPCs** | `GetBibleChapterVerses(bible, b, c)`, `CompareVerse(bibles, b, c, v)`, `GetLXXMappedVerse(...)`, `GetLXXVerseAlign(...)` |
