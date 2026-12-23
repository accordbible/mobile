# Parallels Collection

Compare **parallel Scripture passages** side by side (`CollectionTool.vue` in `Parallels` mode)—including Gospel harmonies (Matthew / Mark / Luke / John), Kings vs. Chronicles accounts, and Old Testament prophecies paired with New Testament fulfillments.

---

## Step-by-Step User Guide

1. **Open Parallels**: Go to **Left Drawer → Search Tools → Parallels** (or launch **Search Tools → Parallels** from the Selection Action Bar).
2. **Search an Event or Passage**: Type keywords like `feeding`, `transfiguration`, `resurrection`, or a verse reference.
3. **Compare Accounts**: Tap a parallel topic to view all corresponding verses rendered together in your active Bible translation.
4. **Explore in Context**: Tap any verse link to jump directly to its chapter in **Area 1**, or open **Chapter Comparison** / **Verse Comparison** to inspect wording differences closely.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CollectionTool.vue](../../../frontend/src/components/tools/CollectionTool.vue) (shared with [Promises Collection](tool_promises.md)) |
| **Backend RPCs** | `GetCollectionList(table, query)`, `ListCollectionTopics(table, query)`, `GetCollectionVerses(table, key, bible)`, `GetCollectionVersesAll(table, key, bible)`, `GetChapterCollections(b, c)`, `GetVerseCollections(b, c, v)` |
| **Tool Registration** | `Parallels` in `toolOptions` and `searchToolIds` ([toolMenu.ts](../../../frontend/src/utils/toolMenu.ts)). |
