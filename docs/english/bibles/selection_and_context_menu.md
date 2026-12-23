# Selection Action Bar & Verse Context Menu

Two touch-first overlays make studying, highlighting, quoting, and sharing fast on both phones and tablets.

---

## 1. Selection Action Bar (`SelectionActionBar.vue`)

Whenever you highlight/select text inside the Bible reader or a study tool (and you are not inside an `<input>` or `<textarea>`), a sleek floating pill bar appears automatically.

### Actions (Left to Right)
| Icon | Action | What It Does |
| :--- | :--- | :--- |
| `share` | **Share** | Opens the native Android/iOS share sheet (`@capacitor/share`) with the selected text. |
| `content_copy` | **Copy** | Copies the selected text to your clipboard with a confirmation toast. |
| `abc` | **Lookup** | Opens the offline [English / Chinese Dictionary Popup](tooltips_and_english_lookup.md) for the selection. |
| `menu_book` | **Search Bible** | Runs a Bible Verse Search for the selected text inside the active Bible version. |
| `construction` | **Search Tools** | Opens a compact menu to search the selection in Parallels, Promises, Topics, Relationships, Characters, Maps, Journey, Locations, Dictionaries, Encyclopedia, or Lexicons. |
| `edit_note` | **Verse Note** | Opens the Verse Note editor for the active verse. |
| `smart_toy` | **Quote in Agents** | Sends the selection straight into `AccordBible Agents` (`store.agentInbox`) ready for your question. |
| `close` | **Dismiss** | Hides the bar until you make a new selection. |

> [!TIP]
> Toggle the floating bar on or off in **Settings → Toggle Features → Selection Bar**.

---

## 2. Verse Context Menu (`VerseContextMenu.vue`)

Tap any **verse number** (or choose **Verse Tools** in the reader toolbar) to open the full verse action sheet labeled with the exact translation and reference (e.g., `NET John 3:16`).

### Complete Action List
- **Copy** — Copies the verse text and reference.
- **Bookmark Verse / Remove bookmark** — Pins or unpins the verse in your Left Drawer Bookmarks.
- **Bible Audio** — Plays audio for the current chapter/verse.
- **Cross-references** — Opens `CrossReferencesTool.vue` for this verse.
- **Treasury** — Opens **TSKe** entries for this verse.
- **Commentary** — Opens `CommentaryTool.vue` synced to this verse.
- **Journey** — Plots biblical places referenced in the verse on **Journey Builder**.
- **Morphology** — Opens word-by-word original-language parsing.
- **Verse Comparison** — Compares the verse across your configured versions.
- **Verse Deep Dive** — Launches a pre-configured multi-tool view focused on this verse.
- **Passage Overview** — Opens a broader multi-tool passage overview.
- **Verse Indexes** — Opens topical, person, location, and clause index chips.
- **Verse Note** — Opens/creates the Markdown note for this exact verse.
- **Add to Notepad** — Appends the verse to your global scratchpad.
- **Quote in Agents** — Quotes the verse into `AccordBible Agents`.
- **Highlight Color Swatches** — One-tap color highlights from `store.highlightPalette`, plus **Clear Highlight** (`format_color_reset`).

---

## Developer Guide
- **Components**: [SelectionActionBar.vue](../../../frontend/src/components/common/SelectionActionBar.vue), [VerseContextMenu.vue](../../../frontend/src/components/common/VerseContextMenu.vue)
- **Selection Tracking**: `hasWordSelection`, `selectedText`, and `selectionForSearchWithArea()` in [useBibleEvents.ts](../../../frontend/src/composables/useBibleEvents.ts)
- **Agent Handoff**: Populates `store.agentInbox = { n, quotes, prompt }` in [appStore.ts](../../../frontend/src/stores/appStore.ts)
- **Highlight Palette**: Loaded via `GetHighlightPalette()` from `go/internal/config/config.go`; saved highlights emit `@highlighted` so `BibleReaderView.vue` refreshes the verse styling immediately.
