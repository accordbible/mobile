# Word Morphology

Inspect every Hebrew, Aramaic, or Greek word in a verse—card by card—with **Word Morphology** (`MorphologyTool.vue`). View manuscript forms, lemmas, glosses, transliterations, pronunciations, interactive parsing chips, one-tap lemma searches, and **XLSX spreadsheet export**.

---

## Step-by-Step User Guide

1. **Open Morphology**:
   - **Left Drawer → Study Tools → Morphology**, or
   - **Verse Context Menu → Morphology** on any verse.
2. **Step Verse by Verse**: Use **Previous (`chevron_left`)** / **Next (`chevron_right`)** buttons or type any reference (e.g., `John 1:1`) to jump straight there. The header displays the total word count.
3. **Inspect Each Word Card**:
   - **Manuscript word & Lemma**: Tap the inflected word for its tooltip/audio, or tap the **lemma** link to open its full lexicon entry.
   - **Gloss & Pronunciation**: View the interlinear gloss, spoken form, transliteration, and pronunciation guide.
   - **Interactive Morphology Chips**: Tap orange parsing chips (part of speech, tense, voice, mood, case, number, gender, Hebrew stem) to select/combine grammatical criteria.
4. **Search Matching Occurrences**: Tap the Bible buttons (`AHGB`, or Septuagint readers on LXX passages) under any word card to search that exact lemma/morphology across Scripture.
5. **Copy or Export to Excel**: Tap **Download (`download`)** to **Copy** or export the full morphological table as **`.xlsx`**.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [MorphologyTool.vue](../../../frontend/src/components/tools/MorphologyTool.vue) (284 lines) |
| **Backend RPCs** | `GetMorphology(b, c, v, bible)`, `GetMorphologyBreakdown(query, books, chapter, bible)`, `GetParsingDescription(bible, code)`, `ExportXLSX(...)` |
| **Backend Files** | `go/internal/db/morphology_search_cache.go` (tests: `morphology_hits_test.go`, `morphology_search_test.go`) |
| **Typography** | Uses `<heb>` and `<grk>` tags styled with bundled `sileot.ttf` / `KoineGreek.ttf` fonts. |
