# Study Hub

**Study Hub** (`StudyHubTool.vue`) brings your entire personal study life together in one fast, offline-first dashboard with four focused sections: **Highlights**, **Notes & Tags**, **Memory Verses (SRS)**, and **Named Study Sessions**.

---

## Step-by-Step User Guide

Open **Left Drawer → Study Tools → Study Hub** and switch sections using the top toggle bar:

### 1. Highlights
- View every verse you've highlighted across the entire Bible.
- Filter by **Highlight Color / Category** chips (showing live counts per color) or search text inside **Filter highlights...**.
- Tap any verse card to jump straight to that passage in **Area 1** (Bible Reader).

### 2. Notes & Tags
- Browse all saved book, chapter, verse, and topic notes together.
- Filter by `#tags` embedded in your Markdown notes to group sermon prep, devotionals, or thematic studies effortlessly.

### 3. Memory Verses (Spaced Repetition / SRS)
- Save key verses for memorization and review them using built-in **spaced repetition scheduling**—all stored 100% offline on your device.

### 4. Named Study Sessions
- Snapshot your open tabs and study state as a named session so you can jump cleanly between Sunday sermon prep, personal devotions, and Greek class without losing your place.

Tap **Refresh (`refresh`)** in the top-right corner anytime to reload counts after editing notes or highlights.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [StudyHubTool.vue](../../../frontend/src/components/tools/StudyHubTool.vue) (700 lines) |
| **State & Reactivity** | Reads `store.highlightPalette`, `store.settings.highlights`, `store.noteRevision`, and session snapshots from [appStore.ts](../../../frontend/src/stores/appStore.ts). |
| **Notes Backend** | Calls `ListAllNotes()`, `ListTopicNotes()`, and `SearchNotes(query)` from `go/internal/notes/`. |
| **Offline-First** | Zero network calls required; all highlights, SRS cards, and sessions persist locally. |
