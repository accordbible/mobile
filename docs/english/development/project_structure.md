# Project Structure

Complete directory map of **AccordBible Mobile** (`github.com/accordbible/mobile`).

```text
mobile/
├── README.md                       # Top-level overview, install links & quick start
├── PRIVACY_POLICY.md               # App privacy policy
├── accordbible-privacy.html        # Hosted HTML version of privacy policy
├── assets/                         # Store graphics, app icons & device screenshots
├── docker/                         # Optional containerized Go server (Dockerfile, compose, .env.example)
├── docs/                           # User & developer documentation
│   ├── README.md                   # Documentation hub
│   ├── english/                    # Complete English user + developer documentation
│   ├── traditional_chinese/        # Existing Traditional Chinese guides
│   └── simplified_chinese/         # Existing Simplified Chinese guides
├── scripts/
│   └── dev_desktop_preview.sh      # Runs standalone Go server (:33356) + Vite (:5173) for browser preview
├── ios_template/                   # Drop-in iOS native files for `npx cap add ios`
│   ├── AccordBibleCorePlugin.swift # Swift Capacitor plugin wrapping Mobilecore.xcframework
│   ├── AccordBibleViewController.swift # Custom CAPBridgeViewController (SPA router + inline audio)
│   ├── Info.plist.additions.xml    # Files sharing, local networking, accordbible://, background audio
│   ├── AppIcon-1024.png            # App Store icon
│   └── Mobilecore.xcframework/     # Pre-built gomobile framework (arm64 + simulator)
├── frontend/                       # Shared Vue 3 + Quasar + Pinia + Capacitor 7 frontend
│   ├── capacitor.config.ts         # App ID (org.accordbible.mobile), http scheme, StatusBar config
│   ├── package.json                # Dependencies & npm scripts (dev, build, preview, cap:sync)
│   ├── android/                    # Capacitor Android Studio / Gradle project
│   │   └── app/src/main/java/org/accordbible/mobile/
│   │       ├── MainActivity.java   # Registers AccordBibleCorePlugin
│   │       └── AccordBibleCorePlugin.java # Storage resolution, Mobilecore start/stop, deep links
│   └── src/
│       ├── main.ts                 # Vue/Quasar/Pinia bootstrap
│       ├── App.vue                 # Shell: phone 5-tab bar, tablet split view, drawers, modals, back button
│       ├── bridge/wails.ts         # Universal RPC + WebSocket event bridge (mobile HTTP/WS & desktop Wails)
│       ├── stores/appStore.ts      # Central Pinia store (tabs, BCV state, settings, resources, navigation)
│       ├── assets/                 # Fonts (KoineGreek, SILEOT), CSS (bible.css), images
│       ├── composables/            # Reusable reactive logic (tooltips, lookup, audio, highlights, scroll)
│       ├── utils/                  # Tool registry, Bible options, shortcuts, TTS, printing, chart export
│       └── components/
│           ├── ai/                 # AiChatView.vue
│           ├── bibles/             # BibleReaderView.vue
│           ├── common/             # Dialogs, QuickSearch, Tooltips, ContextMenu, AudioBar, Focus Button
│           ├── layout/             # LeftDrawer.vue
│           ├── search/             # VerseSearchView.vue, ReferenceSearchView.vue
│           ├── teachings/          # ParousiaView.vue
│           └── tools/              # All study tools, MultiTool, StudyHub, Maps, Journey, Notes, etc.
└── go/                             # Embedded pure-Go AccordBible engine
    ├── go.mod / go.sum             # Go module dependencies (modernc.org/sqlite, excelize, websocket, etc.)
    ├── app.go                      # Main *App struct and ~120+ RPC methods
    ├── server.go                   # HTTP (/rpc/*, /api/data, media, static) + WebSocket (/events)
    ├── mobile_runtime.go           # Event bus, exports dir, media URL rewriting, mobile update stubs
    ├── journey_map.go              # Journey/route map image rendering & SavePNG RPCs
    ├── map_tiles.go                # Offline/cached map tile HTTP handler (/maptile/)
    ├── playlist.go                 # Podcast .m3u playlist parsing
    ├── remote_agent.go             # Unified remote agent REST/WS client (accordbible/agents & remote-agent-server-client-app)
    ├── workspace_files.go          # Workspace file tree listing, read, save, rename, delete, export (remote + local fallback)
    ├── mobilecore/mobilecore.go    # gomobile entrypoint (StartServer, StopServer, AcceptDeepLink)
    ├── cmd/devpreview/main.go      # Loopback-only (127.0.0.1) HTTP bridge for browser dev preview
    └── internal/
        ├── ai/                     # AI client, agents, personas/skills, RAG retriever, live AGY backend
        ├── api/                    # Triple-colon query engine (query_engine.go)
        ├── config/                 # UserSettings, paths, book metadata, highlight palettes
        ├── db/                     # SQLite pool, Bible/tool queries, search caches, tooltips, WordNet, etc.
        ├── deeplink/               # accordbible:// URL parser & router
        ├── export/                 # Pure-Go .txt, .md, .docx, .xlsx exporters
        ├── i18n/                   # English, Traditional Chinese (tc), Simplified Chinese (sc) bundles
        ├── install/                # Module catalog, downloader, SHA sync, custom PAT, disk checks
        ├── mapimg/                 # Pure-Go PNG map/route rendering
        ├── notes/                  # Local Markdown notes, backups, Google Drive OAuth2 sync
        ├── parser/                 # Verse parser, HTML tags, reading plans, word diff, chapter markdown
        ├── staticdata/             # Embedded chronology, Bible names, location tuples
        └── tts/                    # Offline TTS audio download & playback helpers
```

---

## Key Frontend Files at a Glance

### Composables (`frontend/src/composables/`)
| File | Responsibility |
| :--- | :--- |
| `useBibleEvents.ts` | Global click/tap delegation inside rendered Bible/tool HTML (Strong's links, verse refs, tooltips, selection, audio links). |
| `useTooltip.ts` | Original-language word & morphology tooltip state and bottom-sheet (`bm-tooltip-sheet`) positioning. |
| `useEnglishLookup.ts` | WordNet / Chinese dictionary popup state & lookup. |
| `useOriginalHighlight.ts` | Highlights matching Hebrew/Greek lemmas/roots across parallel/interlinear views. |
| `lxxHighlight.ts` | Aligns and highlights Septuagint (`ARLXX*`) ↔ Hebrew (`AHGB*`) word pairs. |
| `useSyncScroll.ts` | Synchronized scrolling between Area 1 (Bible) and Area 2 (Study Tool / Comparison). |
| `audioPlayback.ts` | Active audio track, queue, play/pause, seek, auto-advance state. |
| `audioRate.ts` | Playback speed control (`0.5×`–`2.0×`) persisted across tracks. |
| `audioExtras.ts` | A-B repeat, sleep timer, and extra playback controls. |
| `useAudioDownload.ts` | On-demand Bible audio module estimation and download orchestration. |

### Utilities (`frontend/src/utils/`)
| File | Responsibility |
| :--- | :--- |
| `toolMenu.ts` | Canonical registry of all tool IDs (`toolOptions`), `searchToolIds`, `studyToolIds`, `paneToolOptions`, labels, short mobile labels, icons, and `openQuickTool()`. |
| `bibleOptions.ts` | Original-language module order (`AHGB*`, `ARLXX*`), legacy alias mapping (`ORB` → `AHGB`, etc.), canon checks (NT vs. LXX-only books), comparison lists, grouped select options. |
| `bookSuggest.ts` | Fuzzy book name autocomplete helpers. |
| `chartImage.ts` | Renders HTML/SVG charts to PNG data URLs for saving/sharing. |
| `print.ts` | Builds styled printable HTML documents and invokes `PrintHTML`. |
| `shortcuts.ts` | Keyboard shortcut definitions and dispatch matching. |
| `textFold.ts` | Case/diacritic folding helper for client-side filtering. |
| `tts.ts` | Unified TTS wrapper (Go audio files vs. `@capacitor-community/text-to-speech`). |
| `wordDiff.ts` | Token-level diff renderer for chapter and verse comparisons. |

---

## Common Developer Tasks

- **Fast browser mobile preview**: Run `./scripts/dev_desktop_preview.sh ~/accordbible` and open `http://localhost:5173` in Chrome/Safari mobile device emulation.
- **Type-check & build frontend**: `cd frontend && npm run build` (runs `vue-tsc --noEmit && vite build`).
- **Sync Capacitor web assets**: `cd frontend && npm run cap:sync`.
- **Run Go unit tests**: `cd go && go test ./internal/...`.
- **Rebuild Android APK**: After updating `accordbible.aar` (when Go code changes) and running `npm run cap:sync`, run `cd frontend/android && ./gradlew assembleDebug` (or `./gradlew installDebug` with a device connected).
