# Navigation, Quick Search & Keyboard Shortcuts

Master moving between passages, tools, search results, and notes—whether you use touch gestures on a phone or a Bluetooth keyboard on an iPad / Android tablet.

---

## 1. Quick Search (`QuickSearch.vue`)

**Quick Search** is the fastest way to jump anywhere in AccordBible.

### How to Open
- Tap the **Quick Search** icon (magnifying glass) in the top bar.
- Or press **`Cmd + F`** (macOS/iPad) / **`Ctrl + F`** (Android/Windows).

### Step-by-Step Usage
1. **Jump to a Scripture reference**: Type `Gen 1:1`, `Jn 3:16`, `Psalm 23`, or abbreviated / Chinese book names (`創 1:1`, `约翰福音 3:16`). Autocomplete suggests matching books as you type.
2. **Switch tools or run triple-colon queries**: Enter structured commands like `COMMENTARY:::JHN 3:16`, `COMPARE:::ROM 8:28`, or `LEXICON:::G26` to dispatch straight into the query engine.
3. **Search words**: Type a word or phrase to launch a full **Bible Verse Search** in Area 2.
4. **Restore previous queries**: Inside tool input boxes, press **Arrow Up** to recall your last query.

---

## 2. Back / Forward History & Tab Navigation

- Every cross-pane jump (clicking a cross-reference, bookmark, Quick Search result, or commentary verse link) pushes onto the navigation stack (`navBack` / `navForward`).
- On tablets/keyboards, press **`Alt + Left`** (Back) and **`Alt + Right`** (Forward).
- On Android phones, the **hardware/gesture back button** closes open dialogs/bottom sheets first, then navigates back.
- **Sync Scroll**: When enabled (toolbar toggle or **Settings → Sync**), navigating in Area 1 automatically updates Area 2 (Commentary, Morphology, X-Refs, Notes, Indexes, etc.) to match your active verse.

---

## 3. Global Keyboard Shortcuts (Customizable)

All 12 global shortcuts can be viewed anytime by pressing **`?`** (or **Left Drawer → Information → Keyboard Shortcuts**) and customized in **Settings → Keyboard Shortcuts**:

| Action | Default (Mac / iPad) | Default (Android / Win) |
| :--- | :--- | :--- |
| Quick Search | `⌘F` | `Ctrl+F` |
| Bible Area Only | `⌘B` | `Ctrl+B` |
| Bible + Tool Areas (Split) | `⌘Y` | `Ctrl+Y` |
| Tool Area Only | `⌘T` | `Ctrl+T` |
| Fullscreen | `⌘W` | `Ctrl+W` |
| Left Menu Drawer | `⌘D` | `Ctrl+D` |
| Bible Menu | `⌘O` | `Ctrl+O` |
| Word Lookup | `⌘E` | `Ctrl+E` |
| Multi-Tool Workspace | `⌘M` | `Ctrl+M` |
| AccordBible Agents | `⌘G` | `Ctrl+G` |
| Share | `⌘P` | `Ctrl+P` |
| Keyboard Shortcuts Dialog | `⌘/` (or `?`) | `Ctrl+/` (or `?`) |

### Fixed Context Shortcuts
| Shortcut | Context | Action |
| :--- | :--- | :--- |
| `Alt + Left` / `Alt + Right` | Global | Back / Forward |
| `?` | Global (outside text inputs) | Open Keyboard Shortcuts dialog |
| `⌘S` / `Ctrl+S` | Notes / Notepad / Agents Edit | Save current note |
| `⌘S` / `Ctrl+S` or `⌘Enter` / `Ctrl+Enter` | AccordBible Agents Chat | Send prompt |
| `Arrow Up` / `Arrow Down` | Agents slash-command menu | Navigate suggestions |
| `Tab` / `Enter` | Agents slash-command menu | Insert selected `/` command |
| `Arrow Up` | Tool input boxes | Restore previous search/reference query |

---

## Developer Guide
- **Quick Search UI**: [QuickSearch.vue](../../../frontend/src/components/common/QuickSearch.vue)
- **Shortcuts Dialog**: [ShortcutsDialog.vue](../../../frontend/src/components/common/ShortcutsDialog.vue)
- **Shortcut Registry & Helpers**: [shortcuts.ts](../../../frontend/src/utils/shortcuts.ts) (`SHORTCUT_ITEMS`, `FIXED_SHORTCUT_ITEMS`, `shortcutKeyFor`, `isEditableTarget`)
- **History Stack**: `navBack`, `navForward`, and `navSilent` in [appStore.ts](../../../frontend/src/stores/appStore.ts)
- **Book Autocomplete**: [bookSuggest.ts](../../../frontend/src/utils/bookSuggest.ts) and `bookMatches()` in [bibleOptions.ts](../../../frontend/src/utils/bibleOptions.ts) (matches English, Traditional Chinese, and Simplified Chinese names).
