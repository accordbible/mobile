# Getting Started

Welcome to **AccordBible Mobile**—an offline-first, desktop-grade Bible study workspace built for Android, iOS, and iPadOS.

---

## 1. Install the App

- **Android**: Install from [**Google Play Store**](https://play.google.com/store/apps/details?id=org.accordbible.mobile), or sideload the APK using the [Android Sideloading Guide](../SIDELOAD_ANDROID.md).
- **iOS / iPadOS**: Sideload the `.ipa` using Sideloadly, AltStore, or SideStore via the [iOS Sideloading Guide](../SIDELOAD_IOS.md), or build from Xcode.

---

## 2. First Launch & Library Setup

On your first launch, AccordBible checks whether core Bible study modules are already installed on your device:

1. **Ensure you have an internet connection** for the initial download (once downloaded, all reading, search, commentaries, maps, and notes work 100% offline).
2. **Wait for Library Setup (`LibrarySetup.vue`)**: When `check_library_on_launch` is enabled (the default), the app calls `PrepareLibrary()` and shows live download progress as core modules are fetched and unpacked into `<baseDir>/data/`.
3. **Storage Location**:
   - **Android (Play Store release)**: App-private internal storage (`files/accordbible`).
   - **Android (Debug builds)**: Uses `/storage/emulated/0/Documents/accordbible` if it already exists and permission is granted; otherwise app-private `files/accordbible`.
   - **iOS / iPadOS**: App `Documents/accordbible` (visible in the Apple **Files** app under **On My iPhone/iPad → AccordBible**).

> [!TIP]
> If you ever want to install additional translations, commentaries, lexicons, books, or Bible audio later, open **Settings → Data → Manage Modules** or **More Audio**. See [Library Setup & Manage Modules](../tools/tool_manage_modules.md).

---

## 3. Your First Study Session (3 Quick Steps)

1. **Pick a passage**: Open **Quick Search** (magnifying glass icon or `Cmd/Ctrl + F`) and type `John 3:16`, or use the book/chapter/verse selectors in the Bible Reader toolbar.
2. **Tap a word or open a tool**:
   - In an original-language edition (`AHGB`, `AHGB-Int`, `ARLXX`), tap any Hebrew or Greek word to open the **bottom-sheet tooltip** with Strong's definitions and morphology parsing.
   - Tap **Tools** (or **Split** on phone / look at the right pane on tablet) to read **Commentary**, **Cross-References**, **TSKe**, or **Notes** synced to the exact verse you're reading.
3. **Focus for distraction-free reading**: Tap the translucent **Focus Mode** floating button (bottom-right) to hide toolbars and immerse yourself in the text.

---

## 4. Going Fully Offline

Once your modules are downloaded:
- All **Bible translations**, **original-language texts**, **commentaries**, **lexicons**, **cross-references**, **maps**, **family trees**, **notes**, and **Study Hub** work with zero internet connection.
- Optional online-only features: downloading new modules/audio, **Google Drive Notes Sync**, and connecting to a remote AI/agent server.

---

## Developer Guide
- **First-launch UI**: [LibrarySetup.vue](../../../frontend/src/components/common/LibrarySetup.vue) and [LibraryDialog.vue](../../../frontend/src/components/common/LibraryDialog.vue)
- **Backend Setup Engine**: `PrepareLibrary()` in [go/app.go](../../../go/app.go), implemented in [go/internal/install/setup.go](../../../go/internal/install/setup.go)
- **Progress Events**: Streamed over WebSocket `/events` during download and extraction.
- **Storage Resolution**: See [Native Android & iOS Plugins](../development/native_plugins.md).
