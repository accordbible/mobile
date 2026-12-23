# FAQ & Troubleshooting

Quick answers to the most common questions on **Android**, **iOS / iPadOS**, and **desktop browser preview**.

---

### Does AccordBible Mobile work 100% offline?
**Yes.** After the initial library download on first launch, all Bible translations, original-language readers, commentaries, lexicons, cross-references, maps, family graphs, Study Hub, and Markdown notes work completely offline. Only module downloads, Google Drive sync, and optional remote AI agents need internet access.

### Where are my downloaded Bibles, notes, and exports stored?
- **Android (Google Play release)**: App-private internal storage (`files/accordbible`).
- **Android (Debug builds)**: Uses `/storage/emulated/0/Documents/accordbible` if it exists and All Files Access is granted; otherwise app-private `files/accordbible`.
- **iOS / iPadOS**: App `Documents/accordbible`, accessible anytime in the Apple **Files** app (**On My iPhone/iPad → AccordBible**).

### How do I hide toolbars for distraction-free reading on my phone?
Tap the translucent floating **Focus Mode** button in the bottom-right corner (`FloatingMinimalButton.vue`). Drag it anywhere you like—its position is remembered automatically. To show or hide the button, toggle **Settings → Toggle Features → Focus Button**.

### Why does my iOS sideloaded app stop opening after 7 days?
Apps signed with a free Apple ID expire after **7 days**. Refresh/re-sign using Sideloadly, AltStore, or SideStore—your downloaded data and notes inside **Files → AccordBible** are preserved when refreshing with the same bundle ID. See [iOS Sideloading Guide](../SIDELOAD_IOS.md).

### I tapped a Hebrew/Greek word and don't see its English partner word—why?
Enable **Settings → Bible & Study Resources → Mapped words**, and adjust **Septuagint pairing** (`30–97`, default `50`) if needed. Higher values show only closer alignment pairs.

### Audio isn't playing or stops when I switch tabs
1. Enable **Settings → Toggle Features → Keep Audio**.
2. On iOS, ensure your ring/silent switch isn't muting playback if testing older WebKit versions, and verify the audio module is downloaded under **Settings → Data → More Audio**.

### Google Drive notes sync says authorization failed
Double-check your **Google client ID** and **Google client secret** in **Settings → Cloud Notes Sync** and confirm the `drive.appdata` scope is enabled. See [Google Drive Notes Sync Guide](../integrations/google_drive_sync.md).

### I copied custom `.bible` or `.book` files manually, but they don't appear
Open **Settings → Rescan Data** to rebuild the resource list immediately.

### How do I run a quick mobile preview on my computer without building an APK/IPA?
Run `./scripts/dev_desktop_preview.sh ~/accordbible`, open `http://localhost:5173`, and toggle Chrome/Safari DevTools mobile device emulation.
