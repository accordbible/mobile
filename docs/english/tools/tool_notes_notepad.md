# Notes, Notepad & Google Drive Sync

Write **local-first Markdown (`.md`) notes** for any **Book**, **Chapter**, **Verse**, **Topic**, or global **Notepad** (`NotesTool.vue`)—with auto-linked Scripture references, full-text search, `.zip`/`.md`/`.docx` export & import, and optional **Google Drive (`drive.appdata`)** sync.

---

## Step-by-Step User Guide

### 1. Choose the Right Note Scope
- **Book Note**: Left Drawer → **Book Note** (or **Bible Reader → Book Tools → Book Note**). Saved as `c=0, v=0`.
- **Chapter Note**: Left Drawer → **Chapter Note** (or **Chapter Tools → Chapter Note**). Saved as `v=0`.
- **Verse Note**: Left Drawer → **Verse Note** (or **Verse Context Menu → Verse Note**).
- **Notepad & Topic Notes**: Left Drawer → **Notepad**. Tap **List (`list`)** to switch between your main Notepad and free-form Topic Notes, or tap **Add Note (`note_add`)** to create a new topic note.

### 2. Edit, Preview & Save
- Toggle between **Edit (`edit`)** and **Read / Preview (`visibility`)** mode anytime. In Read mode, Bible references like `John 3:16` automatically become clickable links (`LinkNoteHTML`).
- Tap **Save (`save`)** or press **`Cmd/Ctrl + S`** on a keyboard.
- Use `#tags` inside notes so they appear neatly organized inside [Study Hub](tool_study_hub.md).

### 3. Sync with Google Drive (Optional)
- Tap the **Cloud (`cloud`)** icon to check sync status, connect Google Drive, or trigger an immediate two-way sync.
- See [Google Drive Notes Sync Setup & Troubleshooting](../integrations/google_drive_sync.md) for OAuth 2.0 client ID/secret setup.

### 4. Export, Backup & Import
Tap **Download (`download`)** in the Notes toolbar to:
- Save the current note as **Markdown (`.md`)** or **Word (`.docx`)**.
- **Import** a `.md`, `.json`, or `.zip` notes archive (`ImportNotesArchiveBytes` on mobile).
- Create a full **Notes ZIP backup** (`ExportNotesZip`).

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [NotesTool.vue](../../../frontend/src/components/tools/NotesTool.vue) (628 lines) |
| **Backend Package** | `go/internal/notes/` (`notes.go`, `drive.go`, `drive_google.go`, tests: `backup_test.go`, `drive_test.go`) |
| **RPC Methods** | `GetNote`, `SaveNote`, `GetChapterNotesVerses`, `HasBookNote`, `GetNotepad`, `SaveNotepad`, `ListTopicNotes`, `GetTopicNote`, `SaveTopicNote`, `DeleteTopicNote`, `LinkNoteHTML`, `SearchNotes`, `ListAllNotes`, `NotesSyncStatus`, `ConnectGoogleDrive`, `SyncNotesNow`, `ExportNotesZip`, `ImportNotesArchiveBytes` |
| **Disk Location** | Plain `.md` files stored inside `<baseDir>/notes/`. |
| **Reactivity** | Mutations increment `store.noteRevision` so Bible reader note markers and Study Hub refresh immediately. |
