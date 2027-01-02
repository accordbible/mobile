# AccordBible Mobile Documentation

Complete **user and developer documentation** for **AccordBible Mobile** (Android & iOS / iPadOS)—every single feature has its own dedicated comprehensive guide covering both **step-by-step usage** (appreciating the adaptive UI) and **developer architecture** (exact files, RPC methods, and maintenance notes).

---

## Quick Start Table

| I want to... | Go to |
| :--- | :--- |
| Learn the Phone 5-tab bar, Focus Mode, bottom-sheet tooltips & Tablet split view | [Mobile Layout & Adaptive UI](layout/README.md) |
| Configure every toggle, color, resource, shortcut & sync option | [Settings & Preferences](settings/README.md) |
| Sideload onto Android or iOS / iPadOS | [Android Sideloading](SIDELOAD_ANDROID.md) · [iOS Sideloading](SIDELOAD_IOS.md) |
| Use AccordBible Agents, personas, skills & offline `/` lookups | [AccordBible Agents & AI Chat](agents/README.md) |
| Understand the `gomobile` + Capacitor 7 + loopback RPC architecture | [Mobile Architecture](development/architecture.md) |
| Browse every Go RPC & HTTP endpoint | [Data, RPC & HTTP API Reference](development/data_and_api.md) |
| Learn the Vue 3 + Quasar + Pinia frontend & add a new tool | [Frontend Architecture Guide](development/frontend_guide.md) |
| Build, test, or publish to Google Play | [Building & Testing](development/building_and_testing.md) · [Play Store Guide](development/publishing_android_play_store.md) |

---

## For Users (Step-by-Step Guides)

### Getting Started, Layout & Settings
- [Mobile Layout, Adaptive UI & Focus Mode](layout/README.md) — Phone (`< 768px`) 5-tab bar, draggable Focus Mode button, `bm-tooltip-sheet`, Tablet (`>= 768px`) split view
- [Getting Started](basics/getting_started.md) — First launch, library setup, offline use
- [Navigation, Quick Search & Keyboard Shortcuts](basics/navigation_and_shortcuts.md)
- [Settings & Preferences](settings/README.md) — Every toggle, theme, resource, sync, API & shortcut option
- [Languages, Fonts & Appearance](basics/languages_and_fonts.md)
- [FAQ & Troubleshooting](basics/faq.md)
- [Android Sideloading & Troubleshooting](SIDELOAD_ANDROID.md)
- [iOS / iPadOS Sideloading & Troubleshooting](SIDELOAD_IOS.md)

### Bibles & Reading Experience
- [Bible Translations & Reader Features](bibles/bible_translations.md)
- [Original-Language Modes (`AHGB*`, `ARLXX*`)](bibles/original_language_bibles.md)
- [Original-Language Tooltips & English / Chinese Dictionary Lookup](bibles/tooltips_and_english_lookup.md)
- [Selection Action Bar & Verse Context Menu](bibles/selection_and_context_menu.md)

### Study Tools (One Guide Per Feature)
- [Bible Commentary](tools/tool_commentary.md)
- [Book Analysis](tools/tool_analysis.md)
- [Chapter Summary](tools/tool_summary.md)
- [Cross-References](tools/tool_xrefs.md)
- [Treasury of Scripture Knowledge (TSKe)](tools/tool_treasury.md)
- [Word Morphology](tools/tool_morphology.md)
- [Book, Chapter & Verse Indexes](tools/tool_indexes.md)
- [Chapter & Verse Comparison](tools/tool_comparison.md)
- [Bible Audio, Podcast & Mini Audio Bar](tools/tool_audio_podcast.md)
- [Bible Timelines](tools/tool_timelines.md)
- [Bible Chronology](tools/tool_chronology.md)
- [Bible Reading Plan](tools/tool_reading_plan.md)
- [Reference Books](tools/tool_books.md)
- [Notes, Notepad & Google Drive Sync](tools/tool_notes_notepad.md)
- [Study Hub](tools/tool_study_hub.md) — Highlights, `#tags`, SRS memory verses & named study sessions
- [Multi-Tool Workspace](tools/tool_multi_tool.md) — Configurable 1–5 column dashboard & presets
- [Word Study](tools/tool_word_study.md)
- [Word Lookup & Offline TTS](tools/tool_word_lookup.md)
- [Bible Maps](tools/tool_maps.md)
- [Journey Builder](tools/tool_journey.md)
- [Family Tree & Relationship Graphs](tools/tool_family_graph.md)
- [Bible Names Directory](tools/tool_bible_names.md)
- [Promises Collection](tools/tool_promises.md)
- [Parallels Collection](tools/tool_parallels.md)
- [Parousia Event Timeline](tools/tool_parousia.md)
- [Library Setup & Manage Modules](tools/tool_manage_modules.md)

### Search & Reference
- [Bible Verse Search](search/verse_search.md)
- [Study & Reference Search](search/study_and_reference_search.md)

### AI, Integrations & Exports
- [AccordBible Agents & AI Chat](agents/README.md)
- [Remote Agent Server Setup](agents/remote_agent_server.md)
- [Google Drive Notes Sync — Setup & Troubleshooting](integrations/google_drive_sync.md)
- [Exports, Printing & Chart Images](integrations/export_and_print.md)
- [Deep Links & Local API](integrations/deep_links_and_local_api.md)
- [Custom Resources (`data_custom/`)](integrations/custom_resources.md)

---

## For Developers (Architecture & Maintenance)

- [Mobile Architecture (`gomobile` + Capacitor 7 + Loopback RPC)](development/architecture.md)
- [Project Structure](development/project_structure.md)
- [Data, RPC & HTTP API Reference](development/data_and_api.md)
- [Frontend Architecture Guide (Vue 3 + Quasar + Pinia)](development/frontend_guide.md)
- [Native Android & iOS Plugins](development/native_plugins.md)
- [Building, Dependencies & Testing](development/building_and_testing.md)
- [Publishing to Google Play Store](development/publishing_android_play_store.md)
