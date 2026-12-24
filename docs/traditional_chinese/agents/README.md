# 同心聖經 代理（行動版）

**同心聖經 代理（AccordBible Agents）** 讓您在 Android 與 iOS 的 **代理（Agents）** 分頁中使用已登入的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即時 `/` 經文查詢以及支援離線閱讀的研究檔案工作區。

> **行動版運作方式：** 所有離線研經、註釋書、原文字典、地圖與本機筆記皆在**手機／平板本機離線運作**。由於桌面 AI CLI 無法直接於 Android / iOS 執行，同心聖經行動版以**用戶端**身份連線至**遠端代理伺服器**。

---

## 行動版連線代理的兩種方式

### 方式一：向開發者／伺服器管理者索取配對連結（Pairing URI）*（最簡單）*
1. 取得 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）——或 **Server URL** 與 **Token**。
2. 開啟 **設定（齒輪圖示）→ 同心聖經代理（AccordBible Agents）**。
3. 貼上至 **Paste Pairing URI** 並點擊 **Import URI**（或手動填入網址與 Token 後點擊 **Test & Load**）。
4. 點擊**儲存**，前往 **Agents** 分頁開始使用。

### 方式二：自行架設遠端代理伺服器
1. 依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 架設 `accordbible-agent-server`（預設連接埠 `33378`），或參閱 [行動版遠端代理伺服器設定指南](remote_agent_server.md)。若已執行 `remote-agent-server-client-app`（連接埠 `9420`），直接加入 `~/accordbible/agentic-workspace` 即可。
2. 複製伺服器啟動時印出的 **`Pairing URI:`**，貼上至 **設定 → 同心聖經代理 → Paste Pairing URI** 並點擊 **Import URI → 儲存**。

---

## 完整代理介面操作指南

### 頂部工具列

| 按鈕 | 圖示 | 功能 |
|---|---|---|
| **後端選擇器** | 下拉選單 | 切換遠端伺服器的 `agy`、`claude`、`grok`、`codex`。 |
| **角色與技能** | `tune` | 展開／收合可搜尋的 **Persona** 與 **Skill** 下拉選單。 |
| **已儲存研究** | `folder` | 開啟工作區檔案瀏覽器（含 **Remote / Offline / Local** 標籤與 **Sync Offline** 按鈕）。 |
| **歷史對話** | `history` | 檢視、繼續或刪除先前對話。 |
| **新對話** | `add_comment` | 清除目前 CLI 工作階段並開始新對話。 |
| **清除** | `delete_sweep` | 清除目前畫面上的對話紀錄。 |
| **匯出 DOCX** | `download` | 匯出目前對話為 `.docx`。 |
| **分享** | `share` | 透過 Android / iOS 原生分享選單分享。 |

---

### 輸入框上方工具列

1. **引用反白文字（Quote highlight，`format_quote`）** — 擷取您在聖經窗格、研經工具或代理回覆中**實際反白選取的文字**及其所在的**精確經文出處**（而非頂端捲動節數），以可移除標籤顯示文字預覽 + 出處，長按／懸停可看完整內容。
2. **引用本節經文（Quote this verse，`menu_book`）** — 附上目前作用中經文的完整文字（如 `NET John 3:16`）。
3. **預設指令（Presets，`bolt`）** — 位於「引用本節經文」與「建議」之間，依序提供 10 個針對目前經文的指令：

   | 選單項目 | 送出指令 | 執行方式 |
   |---|---|---|
   | **Bible** | `/bible <目前譯本> <出處>` | 即時查詢 *（自動採用目前聖經窗格譯本，覆寫 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <書卷>` | 即時基準書卷導論查詢 |
   | **Chapter Summary** | `/summary <書卷> <章>` | 即時基準章節摘要查詢 |
   | **Commentary** | `/commentary <常用註釋> <出處>` | 即時查詢 |
   | **Cross-references** | `/xrefs <目前譯本> <出處>` | 即時查詢 |
   | **Morphology** | `/morphology <出處>` | 即時查詢 |
   | **Interlinear** | `/interlinear <出處>` | 即時查詢 |
   | **Hebrew/Greek** | `/original <出處>` | 即時查詢 |
   | **Testimony** | `/testimony <出處>` | **完整 AI CLI 技能**（本地資料庫 + 網路查證 + 經文查詢 + 儲存至 `studies/`） |
   | **Application** | `/application <出處>` | **完整 AI CLI 技能** |

4. **建議（Suggestion，`auto_awesome`）** — 5 種內建提問範本（**Full Analysis**、**Structural Outline**、**Word Study**、**Cross-references**、**Practical Living**），點選後自動附上目前經文並填入輸入框。
5. **自動捲動（Auto-scroll）** — 串流回覆時自動捲動至底部。

---

## `/` 指令、指定聖經譯本與離線快取

- **在 `/bible` 指定不同譯本**：將譯本縮寫放在 `/bible` 後面、出處前面（例如 `/bible KJV John 3:16`、`/bible KJV NET CUV John 3:16`、`/bible BSB, ESV Romans 8:1-4`）；省略時使用 `preferences/bible.md`；點擊 **Presets (`bolt`) → Bible** 自動採用目前聖經窗格譯本。
- **直接查詢**：`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`（透過 `POST /api/workspaces/:ws/lookup`）。
- **完整 AI CLI 技能**：`/testimony`、`/application`、`/update-agents` 與所有自由提問皆交由遠端 AI CLI 完整執行。
- **離線閱讀與同步**：每次開啟遠端研究或圖片會自動快取至 `.remote-cache/`；點擊檔案抽屜頂部的 **Sync Offline（`download_for_offline`）** 可增量鏡像同步所有遠端檔案（不影響本機 `notes/` 與 Google Drive 同步）；無網路時自動切換為 **`Offline`** 標籤並合併顯示本機筆記。

---

## 開發者參考與相關說明

- **元件**：`frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue`
- **選取追蹤**：`selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）
- **遠端用戶端與離線快取**：`go/remote_agent.go`、`go/remote_offline_cache.go`、`go/workspace_files.go`、`go/internal/ai/retriever.go`
- **[行動版遠端代理伺服器設定指南](remote_agent_server.md)** | **[`accordbible/agents`](https://github.com/accordbible/agents)**
