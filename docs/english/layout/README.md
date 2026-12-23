# Mobile Layout, Adaptive UI & Focus Mode

**AccordBible Mobile** adapts automatically between **phones (`< 768px`)** and **tablets / foldables (`>= 768px`)**, giving you the full desktop Bible study workspace in a layout tailored to your screen.

---

## Phone Experience (`< 768px`)

### 1. Five-Tab Bottom Navigation Bar
Designed for comfortable one-handed thumb reach, the bottom bar stays anchored inside the safe area:

| Tab | What It Opens |
| :--- | :--- |
| **Bible** | Focuses **Area 1** — your active Bible translation or original-language reader. |
| **Tools** | Focuses **Area 2** — your active study tool, search results, notes, or Multi-Tool workspace. |
| **Split** | Shows both **Area 1** and **Area 2** together so you can read Scripture alongside commentary, cross-references, or notes. |
| **AI** | Jumps directly to **AccordBible Agents** (`AiChatView.vue`). |
| **More** | Opens quick access to drawer navigation, settings, and extra actions. |

### 2. Draggable Focus Mode Button (`FloatingMinimalButton.vue`)
- **What it looks like**: A sleek, translucent circular floating button (`42×42px`, frosted blur) that defaults to the bottom-right corner above the tab bar.
- **Tap to focus**: Instantly toggles **Focus Mode** (`bm-minimal`), hiding toolbars and chrome to maximize reading space. Tap again (or exit icon) to restore the full UI.
- **Drag to move**: Press and hold, then drag it anywhere along the screen edges where your thumb prefers it. Its position is remembered automatically across app launches and clamped to screen bounds when you rotate your device.
- **Show / Hide**: Controlled by **Settings → Toggle Features → Focus Button** (enabled by default).

### 3. Bottom-Sheet Tooltips (`bm-tooltip-sheet`)
On phones, tapping a Hebrew/Greek word, Strong's link, or morphology badge opens a smooth, touch-friendly **bottom sheet** instead of a tiny floating desktop popover—so definitions, parsing tags, and pronunciation controls are easy to read and scroll with one thumb.

### 4. Stacked Multi-Tool & Safe-Area Ergonomics
- **Single-column Multi-Tool cards**: Multi-Tool Workspace automatically stacks its panes vertically on phones for effortless scrolling.
- **Safe-area insets**: Respects notched screens, Dynamic Island iPhones, and Android gesture navigation bars.
- **Android Hardware Back Button**: Closes open dialogs, sheets, or drawers first, then steps through navigation history before exiting the app.

---

## Tablet & Foldable Experience (`>= 768px`)

When the viewport width reaches `768px` (iPad, Android tablets, or unfolded foldables), AccordBible unlocks the full **desktop-style workspace**:
- **Resizable Two-Pane Split View**: Area 1 (Bible Reader) and Area 2 (Study Tools / Search / Agents) sit side by side.
- **Multi-Column Multi-Tool Workspace**: View Commentary, Cross-References, Morphology, Maps, and Notes simultaneously in configurable columns.
- **Anchored Floating Tooltips**: Hover or tap words to inspect crisp inline tooltip cards without obscuring the chapter.
- **Optional Layout Swap Button**: Flip Area 1 and Area 2 left/right via **Settings → Toggle Features → Swap Layout**.

---

## Left Navigation Drawer (`LeftDrawer.vue`)

Open the drawer by tapping the menu icon (top-left) or pressing `Cmd/Ctrl + D`. From top to bottom, it organizes:
1. **Bible Area / Tool Area Target Toggle**: Choose whether tapping a Bible version opens it in **Area 1** or **Area 2** (ideal for reading two translations side by side!).
2. **Bible Versions**: Primary Bible, Secondary Bible, optional `AHGB*` original-language modes, `ARLXX*` / `ARLXX-a*` Septuagint editions, and **More Bibles**.
3. **Study Tools**: All 23 study tools in a consistent, scannable list (Book/Chapter/Verse Indexes, Analysis, Summary, X-Refs, Treasury, Commentary, Morphology, Chapter/Verse Comparison, Timelines, Chronology, Audio, Podcast, Reading Plan, Books, Book/Chapter/Verse Notes, Notepad, Study Hub, Multi-Tool Workspace).
4. **Search Tools**: Verses, Parallels, Promises, Topics, Relationships, Characters, Maps, Journey, Locations, Dictionaries, Encyclopedia, Lexicons.
5. **AccordBible Agents**: One-tap launch into AI chat and offline `/` lookups.
6. **Bookmarks**: Your top 10 saved bookmarks for instant jump navigation.
7. **Share**: URL & QR Code, Bible Area Only, Tool Area Only, or Bible + Tool Areas.
8. **Information**: Source code, Documentation (auto-matched to your UI language), and Keyboard Shortcuts.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Shell & Breakpoint** | [App.vue](../../../frontend/src/App.vue) (`< 768px` phone vs. `>= 768px` tablet/foldable) |
| **Drawer** | [LeftDrawer.vue](../../../frontend/src/components/layout/LeftDrawer.vue) |
| **Focus Mode Button** | [FloatingMinimalButton.vue](../../../frontend/src/components/common/FloatingMinimalButton.vue) — persists position in `localStorage['bm-minimal-btn-pos']`, uses Pointer Events with `DRAG_THRESHOLD = 6` to cleanly separate taps from drags. |
| **Focus Mode State** | `store.minimalMode` / `store.setMinimalMode(on)` in [appStore.ts](../../../frontend/src/stores/appStore.ts) — persists in `localStorage['bm-minimal']` and toggles `body.bm-minimal`. |
| **Tooltip Sheet Class** | `.bm-tooltip-sheet` in [TooltipPopup.vue](../../../frontend/src/components/common/TooltipPopup.vue) and [useTooltip.ts](../../../frontend/src/composables/useTooltip.ts). |
| **Status Bar Integration** | `capacitor.config.ts` sets `StatusBar.overlaysWebView: false`; Focus/Fullscreen calls `SetFullscreen(on)` → `mobile:fullscreen` → `@capacitor/status-bar`. |
