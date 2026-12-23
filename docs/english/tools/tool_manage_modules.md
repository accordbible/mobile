# Library Setup & Manage Modules

Add, update, or remove offline **Bible translations, commentaries, lexicons, dictionaries, encyclopedias, reference books, and audio modules** anytime via **Manage Modules** (`ManageModulesDialog.vue`) and **Library Setup** (`LibrarySetup.vue`).

---

## Step-by-Step User Guide

### 1. Open Manage Modules
Go to **Settings → Data → Manage Modules** (or tap **More Audio** for Bible recordings).

### 2. Install Additional Modules
1. Pick a **Category** (Bibles, Commentaries, Lexicons, Books, etc.).
2. Browse the list of available modules—live availability is fetched from GitHub (`ListInstallableModules`).
3. Tap **Install** to download and unpack directly into `<baseDir>/data/`. Progress updates live on screen.

### 3. Remove Unused Modules to Save Storage
1. Switch to installed modules (or toggle **Installed Audio** in Settings).
2. Tap **Delete** on any module you no longer need. The app reports how much disk space was freed.

### 4. Access Custom / Private Modules (Optional)
If you have access to private `accordbible/data_custom` repositories:
1. Generate a read-only **GitHub Fine-grained PAT** (`Contents: Read-only`).
2. Paste it into **Settings → Data → Developer Data Token**.
3. Once the green check badge appears, private modules and custom audio appear automatically in **Manage Modules** and **More Audio**. See [Data, RPC & HTTP API Reference](../development/data_and_api.md#4-dynamic-audio-catalogs--custom-data-gointernalinstall).

### 5. Manual Files & Rescan
If you copy module files directly (debug Android `Documents/accordbible` or iOS **Files** app), tap **Settings → Rescan Data** so AccordBible immediately detects them.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Components** | [ManageModulesDialog.vue](../../../frontend/src/components/common/ManageModulesDialog.vue) (193 lines), [LibraryDialog.vue](../../../frontend/src/components/common/LibraryDialog.vue), [LibrarySetup.vue](../../../frontend/src/components/common/LibrarySetup.vue) |
| **Backend Package** | `go/internal/install/` (`setup.go`, `modules.go`, `custom.go`, `github.go`, `extract.go`, `manifest.go`, `disk_unix.go`, `disk_windows.go`) |
| **RPC Methods** | `PrepareLibrary()`, `ListInstallableModules(category, refresh)`, `InstallDataModule(category, name, custom)`, `DeleteDataModule(category, name, custom)`, `VerifyDeveloperDataToken(token)`, `RescanResources()` |
| **Safety Checks** | Pre-download free disk space checks, SHA-tracked `.manifest.json` incremental sync, and Authorization header stripping on cross-host redirects. |
