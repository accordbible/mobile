# Custom Resources (`data_custom/`)

Extend **AccordBible Mobile** with your own private or custom **Bibles, commentaries, lexicons, reference books, and audio modules** by placing them inside `<baseDir>/data_custom/`—or syncing them automatically using a read-only GitHub Fine-grained PAT.

---

## Step-by-Step User Guide

### Option A: Sync via Developer Data Token (Recommended)
1. Generate a read-only **GitHub Fine-grained Personal Access Token** (`Contents: Read-only`) for `accordbible/data_custom` (and any private audio repos).
2. Open **Settings → Data → Developer Data Token** and paste the token.
3. Wait for the green verified check badge.
4. Run **Check for data updates** or open **Manage Modules / More Audio**—custom modules appear alongside public ones automatically.

### Option B: Copy Files Manually
- **iOS / iPadOS**: Open the **Files** app → **On My iPhone/iPad → AccordBible → `data_custom/`**.
- **Android (Debug builds)**: Copy files into `/storage/emulated/0/Documents/accordbible/data_custom/`.
- After copying, open **Settings → Rescan Data** so the app indexes the new modules immediately.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Backend Sync** | [go/internal/install/custom.go](../../../go/internal/install/custom.go) (465 lines) |
| **RPC Methods** | `VerifyDeveloperDataToken(token)`, `InstallDataModule(category, name, custom)`, `DeleteDataModule(category, name, custom)`, `RescanResources()` |
| **Media Route Fallback** | `go/server.go` checks `<CustomDir>/books/` for `/bookmedia/` and `cfg.AudioCustom` for `/audio/`. |
| **Security** | Tokens are scoped via `install.WithToken(ctx, token)`, verified with a 5-minute in-memory cache, and stripped from `Authorization` headers on cross-host redirects. |
| **PAT Setup Walkthrough** | See [Data, RPC & HTTP API Reference](../development/data_and_api.md#creating-a-fine-grained-pat-for-data_custom). |
