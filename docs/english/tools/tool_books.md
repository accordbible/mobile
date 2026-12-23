# Reference Books

Read and search full **commentaries, theological works, study guides, and classic Christian books** offline inside AccordBible Mobile—complete with chapter trees, full-text search, embedded images, and clickable Bible links.

---

## Step-by-Step User Guide

1. **Open Books**: Go to **Left Drawer → Study Tools → Books**.
2. **Choose a Book**: Pick any installed `.book` module from the selector. (Install more anytime via **Settings → Data → Manage Modules**.)
3. **Browse Chapters**: Expand the table of contents / chapter list and tap any section to read.
4. **Search Inside a Book**: Enter a keyword to search across chapters and jump directly to matching hits.
5. **Follow Scripture Links**: Every Bible reference inside a book is interactive—tap it to open that passage in **Area 1** (Bible Reader), or tap words for dictionary lookup.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Frontend View** | [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (tab title: `Books`) |
| **Backend RPCs** | `ListReferenceBooks()`, `GetBookChapters(bookName)`, `SearchBook(bookName, query)`, `GetBookContent(bookName, rowID)` in [go/app.go](../../../go/app.go) |
| **Media Route** | `GET /bookmedia/<path>` in [go/server.go](../../../go/server.go) safely serves media from both `<DataDir>/books/` and `<CustomDir>/books/` (with path-traversal guards). |
| **Module Format** | SQLite `.book` files scanned into `store.resources.books` during `GetResources()` / `RescanResources()`. |
