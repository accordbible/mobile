# AccordBible Agents & AI Chat

**AccordBible Agents** (`AiChatView.vue`) brings AI-assisted Bible study, **personas**, **skills**, **saved study workspace files**, conversation history, and **100% offline `/` lookups** right into the **AI** tab on your phone or the tool pane on your tablet.

---

## Step-by-Step User Guide

### 1. Open AccordBible Agents
- **Phone (`< 768px`)**: Tap the **AI** tab in the bottom 5-tab navigation bar.
- **Tablet / Desktop**: Open **Left Drawer → AccordBible Agents**, or press **`Cmd/Ctrl + G`**.
- **Quote Directly from Scripture**: Select any text or tap a verse number → **Quote in Agents** (`smart_toy`) to pre-load the passage into your chat input!

### 2. Choose a Backend, Persona & Skill
1. Use the top-left **Backend selector** to choose your active local or remote agent backend.
2. Tap **Tune (`tune`)** to expand the **Persona** and **Skill** selectors so you can tailor responses (e.g., exegetical scholar, sermon prep assistant, devotion guide, original-language tutor).
3. To connect your mobile device to a self-hosted desktop/server running AccordBible Agents, see [Remote Agent Server Setup](remote_agent_server.md).

### 3. Use Offline `/` Slash Commands
Type `/` in the prompt box to open the autocomplete suggestion menu for fast offline lookups directly through the embedded Go engine—even without an internet connection!
- Use **Arrow Up / Arrow Down** to navigate suggestions, and **Tab / Enter** to insert.

### 4. Manage Conversations & Saved Studies
- **History (`history`)**: Switch between saved conversations or delete old threads (each shows backend name and timestamp).
- **New Conversation (`add_comment`)** / **Clear (`delete_sweep`)**: Start fresh anytime.
- **Saved Studies (`folder`)**: Browse, open, edit, rename, save, delete, or export workspace Markdown documents right alongside your chat.
- **Export (`download`)**: Export the current conversation to **`.docx`**.
- **Share (`share`)**: Share via the native Android/iOS share sheet.
- **Keyboard Shortcuts**: Press **`Cmd/Ctrl + Enter`** or **`Cmd/Ctrl + S`** to send a prompt.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [AiChatView.vue](../../../frontend/src/components/ai/AiChatView.vue) (1,632 lines) |
| **Agent Handoff** | `store.agentInbox` (`{ n, quotes, prompt }`) in [appStore.ts](../../../frontend/src/stores/appStore.ts) |
| **Backend AI Package** | `go/internal/ai/` (`agents.go`, `client.go`, `retriever.go`, `agy_live.go`) |
| **Remote Agent Client** | [go/remote_agent.go](../../../go/remote_agent.go) |
| **Workspace Files** | [go/workspace_files.go](../../../go/workspace_files.go) — `ListWorkspaceFiles`, `ReadWorkspaceFile`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `RevealWorkspaceFile`, `ExportWorkspaceFile`, `ReadAgentFileLink`, `ResolveAgentLink` |
| **RPC Methods** | `GetMCPTools()`, `CancelAIChat()`, `GetWorkspaceBackends()`, `GetAgentBackends()`, `GetAgentCatalog(backend)`, `ClearAgentSession(backend)`, `RunAgentLookup(query)`, `StreamWorkspacePrompt(streamID, backend, prompt, persona, skill)`, `GetRemoteServerInfo(url, token)`, `GetWorkspaceFileSource()`, `SetWorkspaceFileSource(mode)` |
| **Streaming Transport** | Local events stream over WebSocket `/events` (`workspace:event`); remote agents connect via the unified `accordbible/agents` / `remote-agent-server-client-app` REST + WebSocket protocol (`/api/workspaces/:ws/chat/stream` + `/events`). |
