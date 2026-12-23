# Settings & Preferences Guide

Every customization option in **AccordBible Mobile** lives in the **Settings** dialog (`SettingsDialog.vue`), accessible from the top toolbar gear icon (or **More** menu on phones). Changes save directly to your device's configuration file.

---

## Step-by-Step Guide to Every Section

### 1. Appearance
- **Language**: Switch UI language between English (`eng`), Traditional Chinese (`tc`), and Simplified Chinese (`sc`).
- **English Accent / Chinese Accent**: Choose the preferred pronunciation accent for offline dictionary TTS.
- **Theme Colors**: Customize **Primary** (default `#827e67`), **Secondary** (default `#b8b158`), and **Negative** (default `#ff384f`) colors with an interactive color picker or hex input.
- **Verse Display Limit**: Control the maximum number of verses rendered at once in large search/comparison results.

### 2. Toggle Features
| Toggle | What It Does |
| :--- | :--- |
| **Dark Mode** | Switches between light and dark reading themes. |
| **Bible Grid** | Uses a compact grid picker in the Bible selector menu. |
| **Bible Compare** | Opens chapter comparison directly inside the Bible area. |
| **Focus Button** | Shows or hides the draggable floating Focus Mode button (enabled by default). |
| **Swap Layout** | Shows a button to swap Area 1 and Area 2 sides on tablets/foldables. |
| **Bible Menu** | Shows the quick Bible selector button in the toolbar. |
| **Selection Bar** | Enables the floating action bar when you select text inside a chapter. |
| **Hover Tooltip** | Enables hover tooltips on devices with a mouse/trackpad or stylus. |
| **In-Memory Search** | Caches Bible search indexes in RAM for faster repeated searches. |
| **AHGB Bibles** | Shows the 5 `AHGB*` Hebrew-Greek original-language editions in the left drawer. |
| **ARLXX Bibles** | Shows the Rahlfs Septuagint (`ARLXX`, `ARLXX-Int`, `ARLXX-Par`) group in the drawer. |
| **ARLXX-a Bibles** | Shows the alternate Septuagint (`ARLXX-a`, `ARLXX-Int-a`, `ARLXX-Par-a`) group in the drawer. |
| **Note Markers** | Displays subtle inline markers on verses that have saved personal notes. |
| **Reverse Interlinear** | Overlays original-language glosses on supported Bible translations. |
| **Larger Interlinear** | Increases font size on interlinear lines for easier touch reading. |
| **Keep Audio** | Keeps the audio player running when switching tabs or views. |
| **Sync** | Synchronizes scrolling and active verse between Area 1 and Area 2. |
| **Fullscreen** | Toggles native status bar / fullscreen reading mode. |

### 3. Bible & Study Resources
- **Primary Bible / Secondary Bible**: Your two default translations pinned to the top of the drawer.
- **Comparison Versions**: Configure default version lists for **Chapter Comparison** and **Verse Comparison**.
- **Favorite Tool**: Choose which tool opens first when launching quick study actions.
- **Favorite Commentaries**: Pick your preferred commentaries for instant switching.
- **Hebrew Lexicon / Greek Lexicon**: Default lexicons opened when tapping Hebrew or Greek words.
- **Parallel & Discourse Clause Alignments**: Configure `AHGB-Par` OT/NT translations 1 & 2, `AHGB-Dis` OT/NT translations, `ARLXX-Par` translations 1 & 2, and `ARLXX-Par-a` translations 1 & 2.
- **Septuagint Pairing & Mapped Words**: Adjust minimum confidence for LXX ↔ Hebrew alignment and toggle mapped-word display.

### 4. Cloud Notes Sync
Enter your optional **Google client ID** and **Google client secret** to enable Google Drive (`drive.appdata`) note sync. Tap **Notes sync instructions** for the step-by-step setup guide (also at [Google Drive Notes Sync](../integrations/google_drive_sync.md)).

### 5. Smart Searches
Tune optional semantic/smart search behavior when paired with a local or remote embedding provider.

### 6. AccordBible Agents
Configure **Remote Agent Server URL** and optional **Remote Agent Token** to connect your phone/tablet to a desktop/server running AccordBible Agents. See [Remote Agent Server Setup](../agents/remote_agent_server.md).

### 7. Local HTTP API
- **Enable Local HTTP API (restart required)** and **Port**: Configures the optional local `/api/data` query server. See [Deep Links & Local API](../integrations/deep_links_and_local_api.md).

### 8. Data
- **Manage Modules**: Open the module downloader to install or remove Bibles, commentaries, lexicons, and books.
- **More Audio / Installed Audio**: Download or remove offline Bible audio modules.
- **Replace / Delete**: Manage existing installed data.
- **Developer Data Token**: Optional read-only GitHub Fine-grained PAT for `data_custom` and private audio repos (with live verified/error badge).

### 9. Updates
- **Data updates at launch** / **App updates at launch**: Toggle automatic launch checks.
- **Check for data updates** / **Check for app updates**: Trigger manual checks.
- **Rescan Data**: Re-indexes `<baseDir>/data` and `<baseDir>/data_custom` immediately after copying files manually.

### 10. Keyboard Shortcuts
Customize single-key combos for all 12 global shortcuts (for tablets with Bluetooth keyboards or desktop preview), or tap **Reset Defaults**.

---

## Developer Guide
- **UI Component**: [SettingsDialog.vue](../../../frontend/src/components/common/SettingsDialog.vue) (1,249 lines)
- **Backend Struct & Persistence**: `config.UserSettings` in [go/internal/config/config.go](../../../go/internal/config/config.go)
- **RPC Methods**: `GetSettings()`, `DefaultSettings()`, `SaveSettings(s)`, `RescanResources()`, `VerifyDeveloperDataToken(token)`
- **Store Sync**: Changes update `store.settings` and persist via `SaveSettings`. Note that `show_focus_button` defaults to `true` on load in `appStore.init()` if absent from older configs.
- **Adding a New Setting**:
  1. Add the field (with JSON tag) to `config.UserSettings` in `go/internal/config/config.go` and set its default in `DefaultSettings()`.
  2. Bind a control in `SettingsDialog.vue` to `store.settings.<field>`.
  3. Add translation keys (`eng`, `tc`, `sc`) in `go/internal/i18n/translations_data.json`.
