# Bible Audio, Podcast & Mini Audio Bar

Listen to offline chapter/verse Bible recordings, **Hebrew/Greek word audio**, and **book-linked podcasts**—with background playback on Android/iOS and a floating **Mini Audio Bar** (`MiniAudioBar.vue`) featuring **A–B segment looping**, **sleep timers**, **±10s seeking**, and **variable playback speed**.

---

## Step-by-Step User Guide

### 1. Download Offline Audio
1. Open **Settings → Data → More Audio** (or **Library Dialog**).
2. Check estimated download size and free disk space.
3. Tap to install public audio packs (or authorized private audio packs when a `developer_data_token` is verified).
4. Toggle **Installed Audio** in Settings to inspect sizes or delete audio modules to free space.

### 2. Play Chapter Audio or Podcasts
- **Chapter Audio**: Open **Left Drawer → Study Tools → Bible Audio** (or **Bible Reader → Chapter Tools → Bible Audio** / **Verse Context Menu → Bible Audio**).
- **Bible Podcasts**: Open **Left Drawer → Study Tools → Bible Podcast** (or **Chapter Tools → Bible Podcast**) to list podcast episodes linked to the current book.
- **Keep Audio Playing**: Enable **Settings → Toggle Features → Keep Audio** so playback continues seamlessly when switching tabs.

### 3. Control Playback Anywhere with the Mini Audio Bar (`MiniAudioBar.vue`)
When audio is playing, a compact floating bar stays within thumb reach:
- **Play / Pause** (`play_arrow` / `pause`)
- **Skip `-10s` / `+10s`** (`replay_10` / `forward_10`)
- **Elapsed / Total Time** readout
- **Playback Speed (`1x`)**: Tap to cycle playback speeds.
- **A–B Segment Loop**: Tap once to mark **A** (start), tap again to mark **B** (end) to loop a tricky verse or Hebrew/Greek phrase, tap a third time to clear.
- **Sleep Timer (`bedtime`)**: Choose **Off**, **15 min**, **30 min**, **60 min**, or **End of track** (displays an active countdown badge).
- **Stop & Close (`close`)**.

### 4. Background Audio on iOS & Android
- On iOS/iPadOS, `UIBackgroundModes: ["audio"]` and `allowsInlineMediaPlayback` keep audio playing when your screen locks or you switch apps.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **UI Components** | [MiniAudioBar.vue](../../../frontend/src/components/common/MiniAudioBar.vue) (181 lines), [ReferenceToolsView.vue](../../../frontend/src/components/tools/ReferenceToolsView.vue) (`Audio` / `Podcast` modes) |
| **Composables** | [audioPlayback.ts](../../../frontend/src/composables/audioPlayback.ts), [audioRate.ts](../../../frontend/src/composables/audioRate.ts), [audioExtras.ts](../../../frontend/src/composables/audioExtras.ts) (A–B loop & sleep timer), [useAudioDownload.ts](../../../frontend/src/composables/useAudioDownload.ts) |
| **Backend RPCs** | `GetAudioFiles(version, b, c)`, `GetPodcastFilesByBook(b)`, `ListBibleAudio()`, `ResolveBibleAudioLabel(bible)`, `EstimateBibleAudio(label)`, `InstallBibleAudio(label)`, `GetBibleAudioSize(label)`, `DeleteBibleAudio(label)` |
| **HTTP Streaming Routes** | `/audio/<module>/<path>`, `/podcast/<name>/<path>`, `/ahb_audio/`, `/agnt_audio/`, `/bhs5_audio/`, `/ognt_audio/`, `/arlxx_audio/`, `/arlxx_a_audio/`, `/lxx_audio/`, `/lxx_a_audio/` in [go/server.go](../../../go/server.go) |
| **Playlists** | [go/playlist.go](../../../go/playlist.go) parses podcast `.m3u` playlists. |
