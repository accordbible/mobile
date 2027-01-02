# AccordBible Mobile (Android & iOS)

**Deep, offline-first, AI-powered Bible study—now in your pocket and on your tablet.**

AccordBible Mobile brings the complete **AccordBible Desktop** study engine to **Android** and **iOS / iPadOS** with **zero feature downgrades**. Powered by the same embedded pure-Go SQLite engine and Vue 3 + Quasar interface, it gives you instant offline access to translations, original-language tools, commentaries, maps, notes, and AI study companions wherever you go.

---

## Screenshots

<table>
  <tr>
    <td align="center" width="62%">
      <strong>Tablet &amp; Foldable Workspace (Two-Pane Split &amp; Multi-Tool View)</strong><br/><br/>
      <img width="1180" height="820" alt="AccordBible Mobile on Tablet" src="https://github.com/user-attachments/assets/329d9f36-c2aa-4233-a98c-feb759c17b23" />
    </td>
    <td align="center" width="38%">
      <strong>Phone Experience (Adaptive Bottom Tabs &amp; Focus Mode)</strong><br/><br/>
      <img width="717" height="1600" alt="AccordBible Mobile on Phone" src="https://github.com/user-attachments/assets/9f27da80-82e0-494c-bf40-1db294c69008" />
    </td>
  </tr>
</table>

---

## Why AccordBible Mobile?

- **Complete Desktop Power, 100% Local-First**: Access **100+ Bible translations**, **6 reading modes** (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`, standard/tagged), **30+ commentaries**, TSKe, cross-references, biblical maps, family graphs, audio/podcasts, and local Markdown notes—all working offline.
- **Original Language & Instant Tooltips**: Tap any Hebrew or Greek word or Strong's link to inspect morphology, definitions, and matching clauses in a smooth bottom-sheet tooltip (`bm-tooltip-sheet`).
- **AI Agents, Remote Server & Offline Cache**: Connect to [AccordBible Agents](https://github.com/accordbible/agents) (or [Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)) via Pairing URI for Antigravity, Claude Code, Grok Build, and Codex, with personas, skills, `/` lookups, automatic read-through offline caching, and a one-tap **Sync Offline** button—plus optional meaning-based semantic search powered by Ollama.
- **Adaptive UI for Every Screen**:
  - **Phones (`< 768px`)**: Clean 5-tab bottom navigation (**Bible**, **Tools**, **Split**, **AI**, **More**), draggable **Focus Mode** floating button (enabled by default via **Settings → Focus Button** to hide toolbars and maximize reading space), single-column stacked Multi-Tool cards, safe-area insets, and Android hardware back-button support.
  - **Tablets & Foldables (`>= 768px`)**: Full desktop-style two-pane resizable split view and multi-column Multi-Tool workspace.
- **Sync & Export Anywhere**: Sync your notes with Google Drive and export study results offline to `.txt`, `.docx`, `.xlsx`, and `.png`.

---

## Get Started on Your Device

Install **AccordBible** on Android from [**Google Play Store**](https://play.google.com/store/apps/details?id=org.accordbible.mobile), or download pre-built binaries from [**GitHub Releases (v2.2)**](https://github.com/accordbible/mobile/releases/tag/v2.2):

> **Latest Release (`v2.2` — 2027-01-02):** Completes first-class **`ABHL` / `ABGL`** support across tooltips, Encyclopedia, Discourse/word clicks, Smart Search, and Query Engine; adds custom two-layer **`-Int` Interlinear** language mixing (`EN | 繁 | 简 | Hide`) and trilingual **Word Study** with scope-reset fixes (`All:::`); and finalizes the **v2.2 Data Ecosystem** (`morphology*.sqlite` comma-free `ABHL`/`ABGL` keys + 9 trilingual columns, dynamic `-Int` placeholders, renamed `Forms*`/`Books*` concordances, unified `ABE*.data` + `abe_index.sqlite`, `collections.sqlite`, and retirement of legacy `Morphology*.lexicon`, `Concordance*.lexicon`, `collections3.sqlite`, `indexes2.sqlite`, `dictionary.data`, `encyclopedia.data`, `exlb3.data`, `biblePeople.data`, and `vectors/*.db`). See [Data Access & v2.2 Database Migration](docs/english/development/data_and_api.md).

- **Android (`AccordBible-Android-debug.apk.zip`)**: Extract `app-debug.apk` and sideload it directly onto your Android device (allow **Install unknown apps** when prompted), or install from a computer with `adb install -r app-debug.apk`.
- **iOS / iPadOS (`AccordBible-iOS.ipa.zip`)**: Extract the unsigned `AccordBible.ipa` and sideload it onto your iPhone or iPad using **Sideloadly** (Mac/Windows), **AltStore**, or **SideStore** with your own Apple ID—or build directly from source with Xcode.
  - *Note*: On iOS/iPadOS, trust your certificate in **Settings → General → VPN & Device Management → Developer App** after first install. Apps signed with a free Apple ID expire after **7 days** and must be re-signed/refreshed.

Step-by-step sideloading and troubleshooting guides:

- **Android Sideloading & Troubleshooting**: [English](docs/english/SIDELOAD_ANDROID.md) | [繁體中文](docs/traditional_chinese/SIDELOAD_ANDROID.md) | [简体中文](docs/simplified_chinese/SIDELOAD_ANDROID.md)
- **iOS / iPadOS Sideloading & Troubleshooting**: [English](docs/english/SIDELOAD_IOS.md) | [繁體中文](docs/traditional_chinese/SIDELOAD_IOS.md) | [简体中文](docs/simplified_chinese/SIDELOAD_IOS.md)

---

## Documentation

Read the structured documentation in **English**, **繁體中文 (Traditional Chinese)**, and **简体中文 (Simplified Chinese)** at [docs/README.md](docs/README.md):

| Section | English | 繁體中文 | 简体中文 |
|---|---|---|---|
| **Documentation Home** | [English](docs/english/README.md) | [繁體中文 (directory)](docs/traditional_chinese/) | [简体中文 (directory)](docs/simplified_chinese/) |
| **Getting Started** | [Getting Started](docs/english/basics/getting_started.md) | [快速入門](docs/traditional_chinese/basics/getting_started.md) | [快速入门](docs/simplified_chinese/basics/getting_started.md) |
| **AccordBible Agents** | [AccordBible Agents](docs/english/agents/README.md) | [同心聖經 代理](docs/traditional_chinese/agents/README.md) | [同心圣经 代理](docs/simplified_chinese/agents/README.md) |
| **Remote Agent Server Setup** | [Remote Agent Server](docs/english/agents/remote_agent_server.md) | [遠端代理伺服器設定指南](docs/traditional_chinese/agents/remote_agent_server.md) | [远程代理服务器设置指南](docs/simplified_chinese/agents/remote_agent_server.md) |
| **Building & Dependencies** | [Building & Dependencies](docs/english/development/building_and_testing.md) | [編譯、依賴環境與測試](docs/traditional_chinese/development/building_and_testing.md) | [编译、依赖环境与测试](docs/simplified_chinese/development/building_and_testing.md) |

---

## Architecture

- **`go/`**: Embedded pure-Go AccordBible engine (`modernc.org/sqlite`, `excelize/v2`, `go-qrcode`, parsers, search, notes + Google Drive sync, AI client, pure-Go `.txt`/`.docx`/`.xlsx`/`.png` exports) exposed via:
  - `go/server.go`: Local HTTP + WebSocket RPC (`/rpc/<Method>`, `/events`, `/exports/`, `/bhs5_audio/`, `/ognt_audio/`, `/audio/`, `/podcast/`, `/timelines/`, `/bookmedia/`, `/dbimage/`, `/api/data`).
  - `go/mobilecore/`: `gomobile`-compatible entrypoint (`StartServer(baseDir)`, `StopServer()`, `AcceptDeepLink(url)`).
  - `go/cmd/devpreview/`: Loopback-only (`127.0.0.1`) bridge for desktop browser / DevTools mobile UI preview.
  - **Remote AI Agents:** Hosted separately by [AccordBible Agents](https://github.com/accordbible/agents) (default port `33378`) or [Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app) (default port `9420`). AccordBible Mobile connects as a unified REST + WebSocket client.
- **`frontend/`**: Shared Vue 3 + Quasar + Pinia UI + Capacitor 7 (`@capacitor/app`, `@capacitor/browser`, `@capacitor/filesystem`, `@capacitor/share`, `@capacitor/status-bar`).
  - **`frontend/android/`**: Capacitor Android project wired with `AccordBibleCorePlugin.java` (uses app-private `files/accordbible` in release builds; in debug builds reads `/storage/emulated/0/Documents/accordbible` when present and permitted), storage permissions, `accordbible://` deep links, and cleartext `127.0.0.1` localhost networking.
- **`ios_template/`**: Ready-to-drop-in Swift `AccordBibleCorePlugin.swift` and `Info.plist.additions.xml` (Files app sharing, `accordbible://` URL scheme, local networking, background audio) for `npx cap add ios`.

---

## Developer Quick Start

### Browser Mobile Preview

Run the Go backend + Vite frontend locally and inspect in Chrome/Safari mobile device mode:

```bash
./scripts/dev_desktop_preview.sh ~/accordbible
```

### Building Native Android & iOS

#### Prerequisites
- **Android**: Android Studio (or Android SDK + NDK + `adb`) and Java 17+
- **iOS**: Xcode + CocoaPods (`brew install cocoapods`)
- **Go Mobile**: `go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init`

#### 1. Build Embedded Go Core
```bash
./scripts/build_go_mobile.sh android   # -> frontend/android/app/libs/accordbible.aar
./scripts/build_go_mobile.sh ios       # -> ios_template/Mobilecore.xcframework
```

#### 2. Sync & Run on Android
```bash
cd frontend
npm run cap:sync
npx cap open android   # or build APK via Gradle and install with adb
```

#### 3. Add & Sync iOS (once CocoaPods + Xcode are installed)
```bash
cd frontend
npx cap add ios
cp ../ios_template/AccordBibleCorePlugin.swift ios/App/App/
# Add Mobilecore.xcframework and merge ios_template/Info.plist.additions.xml into ios/App/App/Info.plist
npx cap sync ios
npx cap open ios
```

## License

<a href="https://github.com/accordbible/mobile">AccordBible Mobile App</a> © 2026 by <a href="https://github.com/accordbible">Eliran Wong</a> is licensed under <a href="https://creativecommons.org/licenses/by-nc-sa/4.0/">Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International</a><img src="https://mirrors.creativecommons.org/presskit/icons/cc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/by.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/nc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/sa.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;">