# 同心圣经 代理（移动版）

**同心圣经 代理（AccordBible Agents）** 让您在 Android 与 iOS 的 **代理（Agents）** 标签页中使用已登录的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即时 `/` 经文查询以及支持离线阅读的研究文件工作区。

> **移动版运行方式：** 所有离线研经、注释书、原文字典、地图与本地笔记均在**手机／平板本地离线运行**。由于桌面 AI CLI 无法直接在 Android / iOS 运行，同心圣经移动版以**客户端**身份连接至**远程代理服务器**。

---

## 移动版连接代理的两种方式

### 方式一：向开发者／服务器管理员索取配对链接（Pairing URI）*（最简单）*
1. 获取 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）——或 **Server URL** 与 **Token**。
2. 打开 **设置（齿轮图标）→ 同心圣经代理（AccordBible Agents）**。
3. 粘贴至 **Paste Pairing URI** 并点击 **Import URI**（或手动填入网址与 Token 后点击 **Test & Load**）。
4. 点击**保存**，前往 **Agents** 标签页开始使用。

### 方式二：自行架设远程代理服务器
1. 依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 架设 `accordbible-agent-server`（默认端口 `33378`），或参阅 [移动版远程代理服务器配置指南](remote_agent_server.md)。若已运行 `remote-agent-server-client-app`（端口 `9420`），直接加入 `~/accordbible/agentic-workspace` 即可。
2. 复制服务器启动时打印的 **`Pairing URI:`**，粘贴至 **设置 → 同心圣经代理 → Paste Pairing URI** 并点击 **Import URI → 保存**。

---

## 完整代理界面操作指南

### 顶部工具栏

| 按钮 | 图标 | 功能 |
|---|---|---|
| **后端选择器** | 下拉菜单 | 切换远程服务器的 `agy`、`claude`、`grok`、`codex`。 |
| **角色与技能** | `tune` | 展开／收起可搜索的 **Persona** 与 **Skill** 下拉菜单。 |
| **已保存研究** | `folder` | 打开工作区文件浏览器（含 **Remote / Offline / Local** 标签与 **Sync Offline** 按钮）。 |
| **历史对话** | `history` | 查看、继续或删除先前对话。 |
| **新对话** | `add_comment` | 清除当前 CLI 会话并开始新对话。 |
| **清除** | `delete_sweep` | 清除当前画面上的对话记录。 |
| **导出 DOCX** | `download` | 导出当前对话为 `.docx`。 |
| **分享** | `share` | 通过 Android / iOS 原生分享菜单分享。 |

---

### 输入框上方工具栏

1. **引用选中文本（Quote highlight，`format_quote`）** — 截取您在圣经窗格、研经工具或代理回复中**实际选中高亮的文字**及其所在的**精确经文出处**（而非顶部滚动节数），以可移除标签显示文字预览 + 出处，长按／悬停可看完整内容。
2. **引用本节经文（Quote this verse，`menu_book`）** — 附上当前活动经文的完整文本（如 `NET John 3:16`）。
3. **预设指令（Presets，`bolt`）** — 位于「引用本节经文」与「建议」之间，按以下顺序提供 10 个针对当前经文的指令：

   | 菜单项 | 发送指令 | 执行方式 |
   |---|---|---|
   | **Bible** | `/bible <当前译本> <出处>` | 即时查询 *（自动采用当前圣经窗格译本，覆盖 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <书卷>` | 即时基准书卷导论查询 |
   | **Chapter Summary** | `/summary <书卷> <章>` | 即时基准章节摘要查询 |
   | **Commentary** | `/commentary <常用注释> <出处>` | 即时查询 |
   | **Cross-references** | `/xrefs <当前译本> <出处>` | 即时查询 |
   | **Morphology** | `/morphology <出处>` | 即时查询 |
   | **Interlinear** | `/interlinear <出处>` | 即时查询 |
   | **Hebrew/Greek** | `/original <出处>` | 即时查询 |
   | **Testimony** | `/testimony <出处>` | **完整 AI CLI 技能**（本地数据库 + 网络查证 + 经文查询 + 保存至 `studies/`） |
   | **Application** | `/application <出处>` | **完整 AI CLI 技能** |

4. **建议（Suggestion，`auto_awesome`）** — 5 种内置提问模板（**Full Analysis**、**Structural Outline**、**Word Study**、**Cross-references**、**Practical Living**），点选后自动附上当前经文并填入输入框。
5. **自动滚动（Auto-scroll）** — 流式回复时自动滚动至底部。

---

## `/` 指令、指定圣经译本与离线缓存

- **在 `/bible` 指定不同译本**：将译本缩写放在 `/bible` 后面、出处前面（例如 `/bible KJV John 3:16`、`/bible KJV NET CUV John 3:16`、`/bible BSB, ESV Romans 8:1-4`）；省略时使用 `preferences/bible.md`；点击 **Presets (`bolt`) → Bible** 自动采用当前圣经窗格译本。
- **直接查询**：`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`（通过 `POST /api/workspaces/:ws/lookup`）。
- **完整 AI CLI 技能**：`/testimony`、`/application`、`/update-agents` 与所有自由提问均交由远程 AI CLI 完整执行。
- **离线阅读与同步**：每次打开远程研究或图片会自动缓存至 `.remote-cache/`；点击文件抽屉顶部的 **Sync Offline（`download_for_offline`）** 可增量镜像同步所有远程文件（不影响本地 `notes/` 与 Google Drive 同步）；无网络时自动切换为 **`Offline`** 标签并合并显示本地笔记。

---

## 开发者参考与相关说明

- **组件**：`frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue`
- **选区追踪**：`selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）
- **远程客户端与离线缓存**：`go/remote_agent.go`、`go/remote_offline_cache.go`、`go/workspace_files.go`、`go/internal/ai/retriever.go`
- **[移动版远程代理服务器配置指南](remote_agent_server.md)** | **[`accordbible/agents`](https://github.com/accordbible/agents)**
