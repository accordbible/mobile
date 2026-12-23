# Chapter Summary

Get an instant, structured **summary of the active Bible chapter**—ideal for quick orientation before deep reading, group study prep, or reviewing a chapter you just read.

---

## Step-by-Step User Guide

1. **Open Chapter Summary**:
   - **Left Drawer → Study Tools → Chapter Summary**, or
   - **Bible Reader → Chapter Tools (`list_alt`) → Chapter Summary**.
2. **Follow Along Automatically**: With **Sync** enabled, moving to a new chapter in Area 1 loads its summary immediately.
3. **Jump to Key Verses**: Tap any inline verse link inside the summary to scroll Area 1 straight to that verse.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Frontend View** | [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (tab title: `Summary`) |
| **Backend RPC** | `GetChapterSummary(b, c int) string` in [go/app.go](../../../go/app.go) |
| **Backend Tests** | `go/internal/db/summary_test.go` |
