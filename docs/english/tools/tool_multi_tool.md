# Multi-Tool Workspace

The **Multi-Tool Workspace** (`MultiTool.vue`) lets you assemble multiple Bible study tools into a single unified dashboard—ideal for **Verse Deep Dive**, **Passage Overview**, and custom sermon-prep layouts.

- **On Phones (`< 768px`)**: Cards stack cleanly in a single scrollable column with compact headers.
- **On Tablets & Foldables (`>= 768px`)**: Arranges panes in a configurable **1 to 5 column grid** with adjustable pane heights.

---

## Step-by-Step User Guide

### 1. Open Multi-Tool Workspace
- Open **Left Drawer → Study Tools → Multi-Tool Workspace**, or press **`Cmd/Ctrl + M`**.
- Or tap **Verse Deep Dive** / **Passage Overview** from any verse's [Context Menu](../bibles/selection_and_context_menu.md) to launch a pre-configured layout.

### 2. Use Built-in & Custom Presets
1. Tap the **Presets** icon (`bookmarks`) in the toolbar to pick a built-in layout.
2. Customize panes however you like, then tap the **Save** icon (`save`) to save your current arrangement as a **Custom Preset**.
3. Open **Presets** again to switch back anytime—or tap the trash icon next to a custom preset to remove it.

### 3. Add, Reorder, Resize & Sync Panes
- **Add Tool (`add`)**: Pick any study or search tool (every tool except `MultiTool` itself) to append a new pane.
- **Columns (`1`–`5`)**: Choose how many columns appear side-by-side on wide screens.
- **Pane Height**: Scale card height to fit more tools on screen or give each pane generous reading room.
- **Sync All (`sync`)**: Aligns every pane to the active Bible passage shown in the top-left badge.
- **Per-Pane Controls**:
  - Dropdown selector to swap the tool inside a pane without losing its position.
  - Individual **Sync (`sync`)** toggle and **Refresh (`refresh`)** button.
  - **Move Earlier / Later (`chevron_left` / `chevron_right`)** to reorder cards.
  - **Maximize (`fullscreen`)** to temporarily expand one pane to full width (`col-12`).
  - Collapse or close panes individually.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [MultiTool.vue](../../../frontend/src/components/tools/MultiTool.vue) (436 lines) |
| **Allowed Pane Tools** | `paneToolOptions` in [toolMenu.ts](../../../frontend/src/utils/toolMenu.ts) (`toolOptions.filter((id) => id !== 'MultiTool')` prevents recursive nesting). |
| **Persistence** | Layout (`cols`, `scale`, `panels[]`) is stored on `TabItem.workspace` inside [appStore.ts](../../../frontend/src/stores/appStore.ts) and persisted with session state. |
| **CSS Class** | `.bm-multi-panel` uses CSS custom property `--bm-multi-scale` to drive dynamic pane height. |
| **Adding a New Tool** | Register the tool in `toolMenu.ts` and render it inside the dynamic pane switcher in `MultiTool.vue`. |
