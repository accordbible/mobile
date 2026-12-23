# Treasury of Scripture Knowledge (TSKe)

Explore the classic **Treasury of Scripture Knowledge (Enhanced)** (`CrossReferencesTool.vue` in `Treasury` mode)—organized phrase-by-phrase with thousands of curated parallel verses, one-tap batch opening in **Verses**, copy, and `.txt` / `.docx` export.

---

## Step-by-Step User Guide

1. **Open Treasury**:
   - **Left Drawer → Study Tools → Treasury**, or
   - **Verse Context Menu → Treasury** on any verse.
2. **Browse Phrase-by-Phrase References**: Read each phrase of the verse paired with its linked Scripture citations. Tap any reference to open it in Area 1.
3. **Open All Cited Verses Together**: Tap **Open References in Verses (`open_in_new`)** (shows the total reference count) to read every cited verse side by side in a single view.
4. **Copy or Export**: Use **Copy (`content_copy`)**, **Download (`download`)** for `.txt`, or **DOCX (`description`)** for a formatted Word document.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [CrossReferencesTool.vue](../../../frontend/src/components/tools/CrossReferencesTool.vue) (renders TSKe mode when `tab.title === 'Treasury'`) |
| **Backend RPCs** | `GetTSKE(b, c, v int) string`, `GetTreasury(query string) string`, `ExportTXT`, `ExportDOCX` |
| **Store Integration** | Opens all cited references in Area 2 `Verses` tab via `store.openInArea2(...)`. |
