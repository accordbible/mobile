# Exports, Printing & Chart Images

Export your Bible study offline to **`.txt`**, **`.md`**, **`.docx`**, **`.xlsx`**, **`.png`**, and **`.zip`**—and share directly via the native **Android / iOS share sheet** (`@capacitor/share`).

---

## Supported Formats & Where to Find Them

| Format | Available In |
| :--- | :--- |
| **`.txt` (Plain Text)** | Commentary, Cross-References, Treasury (TSKe), Verse Search, Reference Search |
| **`.md` (Markdown)** | Notes, Notepad, Topic Notes, Workspace Files |
| **`.docx` (Microsoft Word)** | Commentary, Treasury (TSKe), Notes, Verse Search, Reference Search, AI Chat |
| **`.xlsx` (Excel Spreadsheet)** | Morphology word tables, Verse Search results, Bible Names directory |
| **`.png` (Image)** | Bible Maps, Journey Builder routes, Cross-Reference distribution charts |
| **`.zip` (Backup Archive)** | Full Notes backup (`ExportNotesZip`) & restore (`ImportNotesArchiveBytes`) |

---

## How Sharing & Printing Works on Mobile

1. Trigger any export button (`download` or `image`) inside a tool.
2. The embedded Go engine writes the file cleanly into `<baseDir>/exports/` (zero internet or external servers required).
3. Go emits a `mobile:export` WebSocket event with `{ filename, downloadUrl, path, mimeType }`.
4. The frontend bridge ([wails.ts](../../../frontend/src/bridge/wails.ts)) opens the native **Android/iOS Share Sheet** (`Share.share`) so you can save to Files, email, message, or print—falling back to browser download when running in desktop dev preview.
5. For **Share / Print** from the Left Drawer (`Bible Area Only`, `Tool Area Only`, `Bible + Tool Areas`, or `URL & QR Code`), `print.ts` formats clean printable HTML served via `/print/<token>`.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Pure-Go Exporters** | [go/internal/export/export.go](../../../go/internal/export/export.go) (uses `excelize/v2` for `.xlsx`; zero CGO or LibreOffice dependency) |
| **Map & Route PNGs** | [go/journey_map.go](../../../go/journey_map.go), [go/internal/mapimg/render.go](../../../go/internal/mapimg/render.go) |
| **Chart PNGs & Printing** | [chartImage.ts](../../../frontend/src/utils/chartImage.ts), [print.ts](../../../frontend/src/utils/print.ts) |
| **RPC Methods** | `ExportTXT`, `ExportMarkdown`, `ExportDOCX`, `ExportXLSX`, `ExportTimeline`, `ExportNotesZip`, `ImportNotesArchiveBytes`, `SavePNG`, `PrintHTML`, `GetChapterExport`, `ExportWorkspaceFile`, `EncodeQR` |
| **HTTP Routes** | `GET /exports/<filename>` (downloads with `Content-Disposition: attachment`), `GET /print/<token>` |
| **Mobile Event Handler** | `onGoEvent('mobile:export', ...)` in [frontend/src/bridge/wails.ts](../../../frontend/src/bridge/wails.ts) |
