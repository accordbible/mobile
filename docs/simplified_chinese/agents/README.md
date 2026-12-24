# 同心圣经 代理（移动版）

**同心圣经 代理（AccordBible Agents）** 让您在 Android 与 iOS 的 **代理（Agents）** 标签页中使用已登录的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即时 `/` 经文查询以及支持离线阅读的研究文件工作区。

> **移动版运行方式：** 所有离线研经、注释书、原文字典、地图与本地笔记均在**手机／平板本地离线运行**。由于桌面 AI CLI 无法直接在 Android / iOS 运行，同心圣经移动版以**客户端**身份连接至**远程代理服务器**。

---

## 移动版连接代理的两种方式

### 方式一：向开发者／服务器管理员索取配对链接（Pairing URI）*（最简单）*
若开发者、教会同工或您自己在另一台电脑上已架设好 AccordBible 代理服务器：

1. 向对方获取 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）——或获取 **Server URL** 与 **Token**。
2. 打开 **同心圣经移动版 → 设置（齿轮图标）→ 同心圣经代理（AccordBible Agents）**。
3. 将配对链接粘贴至 **Paste Pairing URI** 并点击 **Import URI**（或手动填入网址与 Token 后点击 **Test & Load**）。
4. 点击**保存**，即可前往 **代理（Agents）** 标签页开始使用。

---

### 方式二：自行架设远程代理服务器
在您自己的 Mac、Linux、Windows 电脑或云端 VPS 上启动独立代理服务器：

1. 请依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的安装与启动说明架设 `accordbible-agent-server`（默认端口 `33378`，首次启动会自动配置工作区并下载圣经数据库）——或参阅 [移动版远程代理服务器配置指南](remote_agent_server.md)。
   - *已在使用 **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**（端口 `9420`）？* 直接将 `~/accordbible/agentic-workspace` 加入现有服务器即可，无需另架第二台服务器。
2. 复制服务器启动时在终端打印的 **`Pairing URI:`**（`agentapp://connect?...`）。
3. 打开 **同心圣经移动版 → 设置 → 同心圣经代理**，粘贴至 **Paste Pairing URI**，点击 **Import URI** 并点击**保存**。

---

## 使用代理与离线阅读文件

- **打开代理**：点击底部导航栏的 **Agents** 标签页（或在经文／选中文本菜单中点选 **Quote in Agents**）。
- **后端、角色与技能**：在左上角选择远程 AI CLI 后端，点击 **调整（`tune`）** 挑选角色（Persona）与技能（Skill）。
- **快速查询（`⋮ 更多` 菜单与 `/` 指令）**：点击顶部工具栏最右侧的 **⋮（更多）** 按钮，或在输入框输入 `/`，即可执行快速查询（`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`、`/testimony`）以及 `/update-agents` 等技能。
- **引用与建议**：输入框上方的图标按钮可快速 **引用选中文本**（`format_quote`）、**引用本节经文**（`menu_book`）、打开 **建议提示**（`auto_awesome`）并切换 **自动滚动（Auto-scroll）**。
- **已保存研究与离线缓存（`folder`）**：
  - 点击 **文件夹** 按钮可浏览、筛选、新建、编辑、重命名、删除与导出工作区文件（`studies/`、`preferences/`、`images/`、`export/`、`bibles/`、`notes/`）。
  - **自动离线缓存**：每次打开的远程研究文件或图片都会自动缓存至设备本地。
  - **一键离线同步（`download_for_offline`）**：点击文件抽屉顶部的离线下载图标，即可将所有远程工作区文件增量同步至手机缓存（`.remote-cache/`），且不影响本地 `notes/` 与 Google Drive 同步。
  - **无网络自动回退**：在飞行模式或无网络时，文件抽屉会自动切换为 **`Offline`** 标签，让您离线阅读所有已缓存的远程研究、图片与本地笔记。
- **智能链接**：点击经文链接直接跳转至本地圣经窗格；点击研究报告或图片链接则直接在阅读器打开（在线或离线缓存均适用）。

---

## 相关说明

- **[移动版远程代理服务器配置指南](remote_agent_server.md)**
- **[AccordBible Agents 服务器项目（`accordbible/agents`）](https://github.com/accordbible/agents)**
