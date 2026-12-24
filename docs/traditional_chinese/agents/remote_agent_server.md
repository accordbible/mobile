# 遠端代理伺服器設定指南

AccordBible Mobile 在 AI CLI 代理功能上為**純用戶端**。若要在手機或平板上使用 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 或 **Codex (`codex`)**，請連線至以下任一相容伺服器：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（建議 — 預設連接埠 `33378`）*：
   - 獨立 Go 伺服器（`accordbible-agent-server`），內建 AccordBible 工作區與聖經資料庫自動設定（`~/accordbible/agentic-workspace/` 與 `~/accordbible/data/`），並內嵌 Web/PWA 介面。
   - 使用獨立的 `ACCORDBIBLE_AGENT_SERVER_*` 環境變數，不會與同機的 `remote-agent-server-client-app` 衝突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（預設連接埠 `9420`）*：
   - 若您已架設 `agent-server`，只需將 `~/accordbible/agentic-workspace` 加入現有伺服器的工作區列表即可，無需額外架設第二台伺服器。

---

## 第一步：啟動 AccordBible Agent Server

在您的 Mac、Linux 電腦或雲端 VM 上（已安裝 Go 1.23+ 與至少一個已登入的 AI CLI）：

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 與自訂連接埠：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

首次啟動時，`accordbible-agent-server` 會自動初始化 `~/accordbible/agentic-workspace/`（包含 `.agents/`、`.claude/`、`.codex/`、`.grok/` 與 `studies/`）並同步聖經資料庫至 `~/accordbible/data/`，終端機亦會印出 **`Pairing URI:`**（`agentapp://connect?...`）。

---

## 第二步：連線 AccordBible Mobile

1. 在手機開啟 **AccordBible Mobile → 設定（齒輪圖示）→ AccordBible Agents**。
2. **快速配對：** 將終端機印出的 **`Pairing URI:`**（`agentapp://connect?url=...&token=...`）貼入 **Paste Pairing URI**，點擊 **Import URI**。
3. **手動設定：**
   - **Remote Agent Server URL：** 例如 `http://192.168.1.50:33378`（區域網路）、`http://100.x.y.z:33378`（Tailscale）或 `https://agent.yourdomain.com`
   - **Remote Agent Token：** 對應 `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - 點擊 **Test & Load** 驗證連線並選擇 **Remote Workspace**（預設自動選擇 `accordbible`）。
4. 點擊 **儲存**，然後開啟 **AI** 分頁即可使用。

---

## 運作方式

| 功能 | 執行位置 | 說明 |
|---|---|---|
| **離線研經與 `/` 快速查詢** | **手機 / 平板** | 直接查詢裝置本機 SQLite 資料庫，飛航模式亦可運作。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **遠端代理伺服器** | 透過 `/events` WebSocket 與 `POST /api/workspaces/:ws/chat/stream` 即時串流思考過程、工具呼叫與回覆，支援行程群組中止（`POST /chat/cancel`）。 |
| **工作區檔案（`studies/`、`preferences/`、`images/` 等）** | **遠端代理伺服器 + 離線快取** | 連線時，AI 分頁的檔案瀏覽器直接讀取、編輯、重新命名與刪除遠端工作區檔案。每次開啟遠端檔案皆會自動快取至本機，亦可點擊 **Sync Offline**（`download_for_offline`）按鈕將全部遠端檔案增量同步至本機離線快取（`.remote-cache/`），不影響本機 `notes/` 與 Google Drive 同步；無網路時自動切換為 **Offline** 快取並合併顯示本機筆記供離線閱讀。 |
| **智慧連結點擊** | **混合模式** | 點擊經文連結會直接跳轉至本機聖經視窗；點擊代理產生的 `.md` 研經報告或圖片則會直接從遠端工作區開啟檢視。 |
