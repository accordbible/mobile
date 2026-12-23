# Book Analysis

Explore structural **book outlines, literary overviews, historical backgrounds, themes, and key sections** for every book of the Bible—offline and synced to your current reading location.

---

## Step-by-Step User Guide

1. **Open Book Analysis**:
   - **Left Drawer → Study Tools → Book Analysis**, or
   - **Bible Reader → Book Tools (`collections_bookmark`)**, where individual analysis sections appear directly in the menu.
2. **Browse Sections**: Switch between outline, author/date, themes, and structural breakdown sections for the active book.
3. **Jump to Scripture**: Tap any verse or chapter reference inside the analysis to open it in **Area 1** (Bible Reader).
4. **Pair with Study Tools**: Open **Book Analysis** alongside **Book Indexes** or **Bible Timelines** in **Multi-Tool Workspace** when starting a new book study.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Frontend View** | [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (tab title: `Analysis`) |
| **Backend RPCs** | `GetBookAnalysis(b int) []string`, `GetOutlineChapters(kind string)`, `GetOutlineChapter(kind string, rowID int)` |
| **Backend Tests** | `go/internal/db/outline_test.go` |
| **Event Handling** | Clickable references inside returned HTML are handled by [useBibleEvents.ts](../../../frontend/src/composables/useBibleEvents.ts). |
