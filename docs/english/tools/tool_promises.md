# Promises Collection

Browse, search, and read curated **Bible Promises** (`CollectionTool.vue` in `Promises` mode)—organized by topic (faith, peace, guidance, healing, provision, forgiveness, and more) with instant verse expansion and cross-pane Bible navigation.

---

## Step-by-Step User Guide

1. **Open Promises**: Go to **Left Drawer → Search Tools → Promises** (or launch **Search Tools → Promises** from the Selection Action Bar).
2. **Search or Browse Topics**: Type a keyword (e.g., `peace`, `wisdom`, `strength`) or browse the curated topic list.
3. **Read All Matching Verses**: Tap any topic to expand every promise verse rendered in your active translation (using `activeTranslation()` if you're currently reading an original-language edition).
4. **Jump to Context**: Tap any verse reference to open the full chapter in **Area 1** (Bible Reader), or highlight/copy/quote a promise straight into **Notes** or **AccordBible Agents**.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CollectionTool.vue](../../../frontend/src/components/tools/CollectionTool.vue) (shared with [Parallels Collection](tool_parallels.md)) |
| **Backend RPCs** | `GetCollectionList(table, query)`, `ListCollectionTopics(table, query)`, `GetCollectionVerses(table, key, bible)`, `GetCollectionVersesAll(table, key, bible)`, `GetChapterCollections(b, c)`, `GetVerseCollections(b, c, v)` |
| **Backend Tests** | `go/internal/db/collection_test.go` |
| **Tool Registration** | `Promises` in `toolOptions` and `searchToolIds` ([toolMenu.ts](../../../frontend/src/utils/toolMenu.ts)). |
