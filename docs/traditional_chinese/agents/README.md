# 同心聖經 代理（行動版）

**同心聖經 代理（AccordBible Agents）** 讓您在 Android 與 iOS 的 **代理（Agents）** 分頁中使用已登入的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即時 `/` 經文查詢以及支援離線閱讀的研究檔案工作區。

> **行動版運作方式：** 所有離線研經、註釋書、原文字典、地圖與本機筆記皆在**手機／平板本機離線運作**。由於桌面 AI CLI 無法直接於 Android / iOS 執行，同心聖經行動版以**用戶端**身份連線至**遠端代理伺服器**。

---

## 行動版連線代理的兩種方式

### 方式一：向開發者／伺服器管理者索取配對連結（Pairing URI）*（最簡單）*
若開發者、教會同工或您自己在另一台電腦上已架設好 AccordBible 代理伺服器：

1. 向對方取得 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）——或取得 **Server URL** 與 **Token**。
2. 開啟 **同心聖經行動版 → 設定（齒輪圖示）→ 同心聖經代理（AccordBible Agents）**。
3. 將配對連結貼上至 **Paste Pairing URI** 並點擊 **Import URI**（或手動填入網址與 Token 後點擊 **Test & Load**）。
4. 點擊**儲存**，即可前往 **代理（Agents）** 分頁開始使用。

---

### 方式二：自行架設遠端代理伺服器
在您自己的 Mac、Linux、Windows 電腦或雲端 VPS 上啟動獨立代理伺服器：

1. 請依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的安裝與啟動說明架設 `accordbible-agent-server`（預設連接埠 `33378`，首次啟動會自動設定工作區並下載聖經資料庫）——或參閱 [行動版遠端代理伺服器設定指南](remote_agent_server.md)。
   - *已在使用 **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**（連接埠 `9420`）？* 直接將 `~/accordbible/agentic-workspace` 加入現有伺服器即可，無需另架第二台伺服器。
2. 複製伺服器啟動時在終端機印出的 **`Pairing URI:`**（`agentapp://connect?...`）。
3. 開啟 **同心聖經行動版 → 設定 → 同心聖經代理**，貼上至 **Paste Pairing URI**，點擊 **Import URI** 並點擊**儲存**。

---

## 使用代理與離線閱讀檔案

- **開啟代理**：點擊底部導覽列的 **Agents** 分頁（或在經文／反白文字選單中點選 **Quote in Agents**）。
- **後端、角色與技能**：於左上角選擇遠端 AI CLI 後端，點擊 **調整（`tune`）** 挑選角色（Persona）與技能（Skill）。
- **快速查詢（`⋮ 更多` 選單與 `/` 指令）**：點擊頂部工具列最右側的 **⋮（更多）** 按鈕，或在輸入框輸入 `/`，即可執行快速查詢（`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`、`/testimony`）以及 `/update-agents` 等技能。
- **引用與建議**：輸入框上方的圖示按鈕可快速 **引用反白文字**（`format_quote`）、**引用本節經文**（`menu_book`）、開啟 **建議提示**（`auto_awesome`）並切換 **自動捲動（Auto-scroll）**。
- **已儲存研究與離線快取（`folder`）**：
  - 點擊 **資料夾** 按鈕可瀏覽、篩選、新增、編輯、重新命名、刪除與匯出工作區檔案（`studies/`、`preferences/`、`images/`、`export/`、`bibles/`、`notes/`）。
  - **自動離線快取**：每次開啟的遠端研究檔案或圖片皆會自動快取至裝置本機。
  - **一鍵離線同步（`download_for_offline`）**：點擊檔案抽屜頂部的離線下載圖示，即可將所有遠端工作區檔案增量同步至手機快取（`.remote-cache/`），且不影響本機 `notes/` 與 Google Drive 同步。
  - **無網路自動回退**：在飛航模式或無網路時，檔案抽屜會自動切換為 **`Offline`** 標籤，讓您離線閱讀所有已快取的遠端研究、圖片與本機筆記。
- **智慧連結**：點擊經文連結直接跳轉至本機聖經窗格；點擊研究報告或圖片連結則直接於閱讀器開啟（線上或離線快取皆適用）。

---

## 相關說明

- **[行動版遠端代理伺服器設定指南](remote_agent_server.md)**
- **[AccordBible Agents 伺服器專案（`accordbible/agents`）](https://github.com/accordbible/agents)**
