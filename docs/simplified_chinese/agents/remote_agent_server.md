# 远程代理服务器设置指南

AccordBible Mobile 在 AI CLI 代理功能上为**纯客户端**。若要在手机或平板上使用 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 或 **Codex (`codex`)**，请连接至以下任一兼容服务器：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（推荐 — 默认端口 `33378`）*：
   - 独立 Go 服务器（`accordbible-agent-server`），内置 AccordBible 工作区与圣经数据库自动配置（`~/accordbible/agentic-workspace/` 与 `~/accordbible/data/`），并内嵌 Web/PWA 界面。
   - 使用独立的 `ACCORDBIBLE_AGENT_SERVER_*` 环境变量，不会与同机的 `remote-agent-server-client-app` 冲突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（默认端口 `9420`）*：
   - 若您已架设 `agent-server`，只需将 `~/accordbible/agentic-workspace` 加入现有服务器的工作区列表即可，无需额外架设第二台服务器。

---

## 第一步：启动 AccordBible Agent Server

在您的 Mac、Linux 电脑或云端 VM 上（已安装 Go 1.23+ 与至少一个已登录的 AI CLI）：

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 与自定义端口：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

首次启动时，`accordbible-agent-server` 会自动初始化 `~/accordbible/agentic-workspace/`（包含 `.agents/`、`.claude/`、`.codex/`、`.grok/` 与 `studies/`）并同步圣经数据库至 `~/accordbible/data/`，终端亦会输出 **`Pairing URI:`**（`agentapp://connect?...`）。

---

## 第二步：连接 AccordBible Mobile

1. 在手机打开 **AccordBible Mobile → 设置（齿轮图标）→ AccordBible Agents**。
2. **快速配对：** 将终端输出的 **`Pairing URI:`**（`agentapp://connect?url=...&token=...`）粘贴至 **Paste Pairing URI**，点击 **Import URI**。
3. **手动配置：**
   - **Remote Agent Server URL：** 例如 `http://192.168.1.50:33378`（局域网）、`http://100.x.y.z:33378`（Tailscale）或 `https://agent.yourdomain.com`
   - **Remote Agent Token：** 对应 `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - 点击 **Test & Load** 验证连接并选择 **Remote Workspace**（默认自动选择 `accordbible`）。
4. 点击 **保存**，然后打开 **AI** 标签页即可使用。

---

## 工作原理

| 功能 | 执行位置 | 说明 |
|---|---|---|
| **离线研经与 `/` 快速查询** | **手机 / 平板** | 直接查询设备本地 SQLite 数据库，飞行模式亦可运作。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **远程代理服务器** | 通过 `/events` WebSocket 与 `POST /api/workspaces/:ws/chat/stream` 实时流式传输思考过程、工具调用与回复，支持进程组中止（`POST /chat/cancel`）。 |
| **工作区文件（`studies/`、`preferences/`、`images/` 等）** | **远程代理服务器 + 离线缓存** | 连接时，AI 标签页的文件浏览器直接读取、编辑、重命名与删除远程工作区文件。每次打开远程文件都会自动缓存至本地，也可点击 **Sync Offline**（`download_for_offline`）按钮将全部远程文件增量同步至本地离线缓存（`.remote-cache/`），不影响本地 `notes/` 与 Google Drive 同步；无网络时自动切换为 **Offline** 缓存并合并显示本地笔记供离线阅读。 |
| **智能链接点击** | **混合模式** | 点击经文链接会直接跳转至本地圣经窗口；点击代理生成的 `.md` 研经报告或图片则会直接从远程工作区打开查看。 |
