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

## Using Agents & Reading Files Offline

- **Open AccordBible Agents**: Tap the **Agents** tab in the bottom navigation bar (or **Quote in Agents** from any verse / highlight).
- **Backend, Persona & Skill**: Pick your remote CLI backend from the top-left selector and tap **Tune (`tune`)** to choose a Persona and Skill.
- **Quick Lookups (`⋮ More` Menu & `/` Commands)**: Tap the top-right **⋮ (More)** button—or type `/` in the prompt box—for fast lookups (`/bible`, `/commentary`, `/xrefs`, `/lexicon`, `/morphology`, `/interlinear`, `/original`, `/search`, `/summary`, `/analysis`, `/testimony`) and skills like `/update-agents`.
- **Quote & Suggestions**: Use the compact icon buttons above the prompt box to **Quote highlight** (`format_quote`), **Quote this verse** (`menu_book`), or open **Suggestion** (`auto_awesome`) presets, plus toggle **Auto-scroll**.
- **Saved Studies & Offline Reading (`folder`)**:
  - Tap the **Folder** button to browse, filter, create, edit, rename, delete, and export workspace files (`studies/`, `preferences/`, `images/`, `export/`, `bibles/`, `notes/`).
  - **Automatic Read-Through Cache**: Every remote study or image you open is automatically cached locally on your device.
  - **Sync Offline Button (`download_for_offline`)**: Tap the **Sync Offline** icon in the Files drawer header to incrementally mirror all remote workspace files into your phone's local cache (`.remote-cache/`), without touching your local `notes/` or Google Drive sync.
  - **Offline Fallback**: When you have no internet (e.g., Airplane Mode), the Files drawer automatically shows an **`Offline`** badge and lets you read all cached remote studies, images, and local notes.
- **Smart Reply Links**: Tapping scripture links jumps to the local Bible pane; tapping study or image links opens them in the study reader (online or from offline cache).
- **History / Export / Share**: Switch conversations (`history`), start fresh (`add_comment`), clear (`delete_sweep`), export `.docx` (`download`), or share (`share`).

---

## More Documentation

- **[Mobile Remote Agent Server Setup Guide](remote_agent_server.md)**
- **[AccordBible Agents Server Repo (`accordbible/agents`)](https://github.com/accordbible/agents)**
