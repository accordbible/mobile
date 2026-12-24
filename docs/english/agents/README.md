# AccordBible Agents (Mobile)

**AccordBible Agents** brings signed-in AI CLI agents (**Antigravity `agy`**, **Claude Code `claude`**, **Grok Build `grok`**, **Codex `codex`**), personas, skills, instant `/` Scripture lookups, and offline-cached study workspace files right into the **Agents** tab on Android and iOS.

> **How Mobile Agents Work:** All offline Bible study, commentaries, lexicons, maps, and local notes run **100% locally on your phone/tablet**. Because desktop AI CLIs (`agy`, `claude`, `grok`, `codex`) cannot run natively on Android/iOS, AccordBible Mobile connects as a **client** to a **Remote Agent Server**.

---

## Two Ways to Connect AccordBible Mobile

### Option 1: Ask a Developer / Server Owner for a Pairing URI *(Easiest)*
If someone (such as a developer, church team, or yourself on another machine) already runs an AccordBible Agent Server:

1. Ask them for the **`Pairing URI`** (`agentapp://connect?url=...&token=...`) — or the **Server URL** and **Token**.
2. Open **AccordBible Mobile → Settings (gear icon) → AccordBible Agents**.
3. Paste the Pairing URI into **Paste Pairing URI** and tap **Import URI** (or enter URL + Token manually and tap **Test & Load**).
4. Tap **Save**, then open the **Agents** tab.

---

### Option 2: Set Up Your Own Remote Agent Server
Run your own standalone agent server on a Mac, Linux PC, Windows PC, or cloud VPS:

1. Follow the server installation and startup instructions at **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** (`accordbible-agent-server`, default port `33378`, automatic workspace & Bible database setup) — or read our [Mobile Remote Agent Server Setup Guide](remote_agent_server.md).
   - *Already running **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** (port `9420`)?* Simply add `~/accordbible/agentic-workspace` to your existing server—no second server is needed.
2. Copy the **`Pairing URI:`** (`agentapp://connect?...`) printed by the server on startup.
3. Open **AccordBible Mobile → Settings → AccordBible Agents**, paste the Pairing URI into **Paste Pairing URI**, tap **Import URI**, and tap **Save**.

---

## Complete Agents UI Guide

### Top Toolbar Controls

| Control | Icon | Action |
|---|---|---|
| **Backend selector** | Dropdown | Switch between `agy`, `claude`, `grok`, and `codex` on your remote server. |
| **Persona & Skill** | `tune` | Expand/collapse searchable **Persona** and **Skill** dropdowns loaded from the remote workspace. |
| **Saved studies** | `folder` | Open the workspace file browser drawer (with **Remote / Offline / Local** chip and **Sync Offline** button). |
| **History** | `history` | Browse, resume, or delete saved conversations (each shows backend and timestamp). |
| **New conversation** | `add_comment` | Clear the active CLI session and start a fresh conversation. |
| **Clear** | `delete_sweep` | Clear the current conversation view. |
| **Export DOCX** | `download` | Export the current conversation to a `.docx` file. |
| **Share** | `share` | Share via the native Android/iOS share sheet. |

---

### Input Toolbar Controls (Above the Prompt Box)

All compact action buttons sit in a single row directly above the prompt input:

1. **Quote highlight (`format_quote`)** — Quotes the **exact words you highlighted** (from the Bible pane, a study tool, or an Agent reply) along with the **exact verse reference** where the selection lives (not just the top scrolled verse).
   - Appears as a removable chip showing a preview of the quoted words and reference (e.g., `"lived with Laban" · Genesis 32:4`). Long-press / hover to preview the full quoted text.
   - Tip: You can also tap **Quote in Agents** from the floating selection action bar, a verse context menu, or a search result.
2. **Quote this verse (`menu_book`)** — Fetches and attaches the **full text of the currently active Bible verse** (with version + reference label, e.g., `NET John 3:16`).
3. **Presets (`bolt`)** — Opens a one-tap menu of 10 contextual commands for the currently open book, chapter, and verse (in this exact order):

   | Menu Item | Sent Command | Execution Mode |
   |---|---|---|
   | **Bible** | `/bible <active_version> <ref>` | Instant lookup *(uses the active Bible pane's version, overriding `preferences/bible.md`)* |
   | **Book Analysis** | `/analysis <book>` | Instant baseline DB lookup |
   | **Chapter Summary** | `/summary <book> <chapter>` | Instant baseline DB lookup |
   | **Commentary** | `/commentary <fav_commentary> <ref>` | Instant DB lookup |
   | **Cross-references** | `/xrefs <active_version> <ref>` | Instant DB lookup |
   | **Morphology** | `/morphology <ref>` | Instant DB lookup |
   | **Interlinear** | `/interlinear <ref>` | Instant DB lookup |
   | **Hebrew/Greek** | `/original <ref>` | Instant DB lookup |
   | **Testimony** | `/testimony <ref>` | **Full AI CLI skill** (local DB + web search + Bible lookup + saves to `studies/`) |
   | **Application** | `/application <ref>` | **Full AI CLI skill** |

4. **Suggestion (`auto_awesome`)** — Opens ready-made AI study prompt presets. Selecting one automatically attaches the active verse (if no quote chip is present yet) and fills the prompt box so you can review, edit, and send:
   - **Full Analysis** — Exegesis covering historical context, structure, key themes, and theological significance.
   - **Structural Outline** — Sermon/teaching outline with main idea, 3–4 points with supporting verses, and application.
   - **Word Study** — Key Hebrew/Greek terms, lexical nuances, and cross-Scripture usage.
   - **Cross-references** — Synthesis of major OT/NT cross-references illuminating the passage.
   - **Practical Living** — Concise devotional reflection with takeaways, reflection questions, and prayer focus.
5. **Auto-scroll toggle** — Automatically scrolls to the bottom as the AI streams its reply (saved in `settings.auto_scroll`).

---

## Slash Commands (`/`), Direct Lookups & Bible Version Selection

Type `/` in the prompt box to open the autocomplete suggestion menu for lookups, skills, and command files.

### Specifying Bible Versions in `/bible`
Put one or more installed Bible version abbreviations **right after `/bible` and before the reference** (case-insensitive, separated by spaces, commas, or semicolons):
- **Single version**: `/bible KJV John 3:16` or `/bible CUV John 3:16-18`
- **Multiple versions (comparison)**: `/bible KJV NET CUV John 3:16` or `/bible BSB, ESV Romans 8:1-4`
- **Default version**: `/bible John 3:16` uses `preferences/bible.md` (default `NET`).
- Any `.bible` file inside `~/accordbible/data/bibles/` or `~/accordbible/data_custom/bibles/` on the server is recognized automatically by its filename stem.
- Tapping **Presets (`bolt`) → Bible** automatically passes the **active Bible pane's version**.

### Instant Remote Lookups vs. Full AI Agent Skills
- **Direct DB Lookups** (no AI model invoked): `/bible`, `/commentary`, `/xrefs`, `/lexicon`, `/morphology`, `/interlinear`, `/original`, `/search`, `/summary` (`/chapter-summary`), `/analysis` (`/book-analysis`). Executed via `POST /api/workspaces/:ws/lookup` on `accordbible-agent-server` (with graceful CLI fallthrough if connected to a server without `/lookup`).
- **Full AI CLI Skills**: `/testimony`, `/application`, `/update-agents`, sermon/devotion workflows, and any freeform question always run through the remote AI CLI so it executes the full `SKILL.md` workflow.

---

## Saved Studies & Offline Reading (`folder`)

- Tap the **Folder** button to browse, filter (`Filter files…`), create, edit, rename, delete, and export workspace files (`studies/`, `preferences/`, `images/`, `export/`, `bibles/`, `notes/`), sorted newest-modified first.
- **Full-Row Tap**: Tap anywhere on a folder name to expand/collapse, or anywhere on a file name to open it (auto-closing the drawer on phones).
- **Automatic Read-Through Cache**: Every remote study or image you open is automatically cached locally on your device inside `.remote-cache/`.
- **Sync Offline Button (`download_for_offline`)**: Tap the **Sync Offline** icon in the Files drawer header to incrementally mirror all remote workspace files into your phone's local cache (`.remote-cache/`), without touching your local `notes/` or Google Drive sync.
- **Offline Fallback**: When you have no internet (e.g., Airplane Mode), the Files drawer automatically shows an amber **`Offline`** badge and lets you read all cached remote studies, images, and local notes.
- **Smart Reply Links**: Tapping scripture links jumps to the local Bible pane; tapping study or image links (even when the link text mentions a verse) opens them in the study reader (online or from offline cache).

---

## Developer Reference

| Aspect | Implementation |
|---|---|
| **UI Components** | [AiChatView.vue](../../../frontend/src/components/ai/AiChatView.vue), [AgentFileTreeNode.vue](../../../frontend/src/components/ai/AgentFileTreeNode.vue), [SettingsDialog.vue](../../../frontend/src/components/common/SettingsDialog.vue) |
| **Selection Helper** | `selectionForSearchWithArea()` in `frontend/src/composables/useBibleEvents.ts` (returns `{ text, area, bcv }` for `quoteHighlight()`) |
| **Direct Lookup Router** | `go/internal/ai/retriever.go` (`localRetrievers` — excludes `/testimony`, `/application`, and non-lookup skills) |
| **Remote Agent Client** | [go/remote_agent.go](../../../go/remote_agent.go) (`POST /api/workspaces/:ws/lookup`, `/chat/stream`, `/chat/cancel`, `/chat/clear`, `/events` WebSocket) |
| **Offline Cache & Sync** | [go/remote_offline_cache.go](../../../go/remote_offline_cache.go) (`SyncRemoteWorkspaceOffline`, read-through caching into `.remote-cache/`, `mergeWorkspaceTrees`) |
| **Workspace Files** | [go/workspace_files.go](../../../go/workspace_files.go) (`GetWorkspaceFileSource`, `SetWorkspaceFileSource`, `ListWorkspaceFiles`, `ReadWorkspaceFile`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `ExportWorkspaceFile`, `ResolveAgentLink`, `mirrorPreferenceFile`) |

---

## More Documentation

- **[Mobile Remote Agent Server Setup Guide](remote_agent_server.md)**
- **[AccordBible Agents Server Repo (`accordbible/agents`)](https://github.com/accordbible/agents)**
