# Remote Agent Server Setup Guide

AccordBible Mobile is **client-only** for AI CLI agents. To use **Antigravity (`agy`)**, **Claude Code (`claude`)**, **Grok Build (`grok`)**, or **Codex (`codex`)** from your phone or tablet, connect AccordBible Mobile to either:

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *(Recommended — default port `33378`)*:
   - Standalone Go server (`accordbible-agent-server`) with built-in AccordBible workspace & Bible database auto-setup (`~/accordbible/agentic-workspace/` and `~/accordbible/data/`) and an embedded Web/PWA UI.
   - Uses `ACCORDBIBLE_AGENT_SERVER_*` environment variables so it runs cleanly alongside `remote-agent-server-client-app` on the same host.
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *(default port `9420`)*:
   - If you already run `agent-server`, simply add `~/accordbible/agentic-workspace` to your existing server's workspace list—no second server is needed.

---

## Step 1: Start the Standalone AccordBible Agent Server

On your Mac, Linux PC, or cloud VM (with Go 1.23+ and at least one signed-in AI CLI installed):

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

Or with a fixed token and custom port:

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

On first run, `accordbible-agent-server` automatically initializes `~/accordbible/agentic-workspace/` (including `.agents/`, `.claude/`, `.codex/`, `.grok/`, and `studies/`) and syncs Bible databases into `~/accordbible/data/`. It prints a **`Pairing URI:`** (`agentapp://connect?...`) in the terminal.

---

## Step 2: Connect AccordBible Mobile

1. Open **AccordBible Mobile → Settings (gear icon) → AccordBible Agents**.
2. **Fastest option:** Paste the **`Pairing URI:`** (`agentapp://connect?url=...&token=...`) into **Paste Pairing URI** and tap **Import URI**.
3. **Manual option:** Enter:
   - **Remote Agent Server URL:** e.g. `http://192.168.1.50:33378` (LAN), `http://100.x.y.z:33378` (Tailscale), or `https://agent.yourdomain.com`
   - **Remote Agent Token:** matching `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - Tap **Test & Load** to verify the connection and pick a **Remote Workspace** (defaults automatically to `accordbible`).
4. Tap **Save**, then open the **AI** tab.

---

## How It Works

| Responsibility | Where It Runs | Notes |
|---|---|---|
| **Offline Bible Study & Tools** | **Phone / Tablet** | Local SQLite databases work even in Airplane Mode. |
| **Fast `/` Lookups** (`/bible`, `/commentary`, etc.) | **Remote Agent Server** | Calls `POST /api/workspaces/:ws/lookup` on `accordbible-agent-server` (and automatically falls through to the remote CLI if connected to a server without `/lookup`). |
| **AI CLI Agents** (`agy`, `claude`, `grok`, `codex`) | **Remote Agent Server** | Streams live reasoning, tool calls, and replies over `/events` WebSocket + `POST /api/workspaces/:ws/chat/stream` with process-group stop (`POST /chat/cancel`). |
| **Agent Workspace Files (`studies/`, `preferences/`, `images/`, etc.)** | **Remote Agent Server + Offline Cache** | When connected, the AI tab's touch-friendly Files drawer (with **Filter files…** and full-row folder/file tap) browses, reads, edits, renames, and deletes files directly on the remote workspace. Every remote file you open is automatically cached locally for offline reading, and you can tap the **Sync Offline** (`download_for_offline`) button to incrementally mirror all remote workspace files into the local offline cache (`.remote-cache/`) without affecting local `notes/` or Google Drive sync. When offline, the drawer automatically switches to the **Offline** cache and merges any local notes. |
| **Smart Reply Links** | **Hybrid** | Clicking scripture references jumps straight to the local Bible pane; clicking generated `.md` studies or images opens them directly from the remote workspace reader. |
