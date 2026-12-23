# Native Android & iOS Plugins

Developer reference for the native Capacitor 7 bridge code that embeds the Go engine on Android and iOS / iPadOS.

---

## 1. JavaScript Contract (`AccordBibleCore`)

Defined in [frontend/src/bridge/wails.ts](../../../frontend/src/bridge/wails.ts):

```ts
export interface AccordBibleCorePlugin {
  startServer(): Promise<{ url: string; dataDir?: string }>
  getServerUrl(): Promise<{ url: string }>
  getPendingDeepLink(): Promise<{ url?: string }>
}

const AccordBibleCore = registerPlugin<AccordBibleCorePlugin>('AccordBibleCore')
```

---

## 2. Android Implementation

- **Files**:
  - `frontend/android/app/src/main/java/org/accordbible/mobile/MainActivity.java`
  - `frontend/android/app/src/main/java/org/accordbible/mobile/AccordBibleCorePlugin.java`
- **Registration**: `MainActivity.onCreate()` calls `registerPlugin(AccordBibleCorePlugin.class)` before `super.onCreate(savedInstanceState)`.

### Storage Directory Resolution (`resolveBaseDir()`)
1. Checks whether the app is a **debug** build (`ApplicationInfo.FLAG_DEBUGGABLE`).
2. **Debug builds only**:
   - Looks for `<ExternalStoragePublicDirectory>/Documents/accordbible`.
   - On Android 11+ (`SDK_INT >= R`), if the folder exists and `Environment.isExternalStorageManager()` is false, it opens `Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION` for the app.
   - If readable and writable, returns that shared folder so developers can drop test libraries in directly.
3. **Release builds (Google Play) & Fallback**:
   - Always creates and returns `getContext().getFilesDir()/accordbible` (app-private internal storage).

### Server Startup (`startServer`)
- Calls `Mobilecore.startServer(resolvedDataDir)` once and caches `serverUrl` in a static field so configuration changes (rotation, foldable unfold) reuse the running server instead of spawning a second instance.
- Resolves `{ url, dataDir }` back to the WebView.

### Deep Links (`handleOnNewIntent`)
- Intercepts `Intent`s with non-null `intent.getData()` and forwards the URL string directly to `Mobilecore.acceptDeepLink(...)`.

### Capacitor Configuration Notes
- `capacitor.config.ts` uses `androidScheme: 'http'` and `cleartext: true` so the WebView can call the loopback `http://127.0.0.1:<port>` server without mixed-content blocking.
- `StatusBar.overlaysWebView: false` prevents the Android status bar from overlapping the top toolbar.

---

## 3. iOS / iPadOS Implementation

- **Template Files** (copied into `frontend/ios/App/App/` after `npx cap add ios`):
  - `ios_template/AccordBibleCorePlugin.swift`
  - `ios_template/AccordBibleViewController.swift`
  - `ios_template/Info.plist.additions.xml`
  - `ios_template/Mobilecore.xcframework`

### `AccordBibleCorePlugin.swift`
- Conforms to `CAPPlugin, CAPBridgedPlugin` (`identifier = "AccordBibleCorePlugin"`, `jsName = "AccordBibleCore"`).
- `resolveBaseDir()` creates and returns `<AppDocuments>/accordbible` (`FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)`).
- `startServer` calls `MobilecoreStartServer(baseDir, &err)` once, caching `serverUrl` and `resolvedDataDir`.

### `AccordBibleViewController.swift`
- Subclasses `CAPBridgeViewController` to customize two critical behaviors:
  1. **`AccordBibleRouter`**: Maps SPA paths without file extensions to `/index.html` so deep client routes never 404 inside `WKWebView`.
  2. **`webViewConfiguration`**: Sets `allowsInlineMediaPlayback = true` and `mediaTypesRequiringUserActionForPlayback = []` so Bible audio, podcasts, and TTS play smoothly inline without opening a fullscreen video player or failing autoplay checks after a tap.
  3. **`capacitorDidLoad()`**: Registers `AccordBibleCorePlugin()` with the Capacitor bridge.

### `Info.plist.additions.xml`
Must be merged into `ios/App/App/Info.plist`:
- `UIFileSharingEnabled = true` and `LSSupportsOpeningDocumentsInPlace = true` — exposes `<AppDocuments>/accordbible` in the Apple **Files** app so users can inspect notes, exports, or copy custom modules.
- `NSAppTransportSecurity.NSAllowsLocalNetworking = true` — allows `http://127.0.0.1:<port>` loopback RPC and media streaming.
- `CFBundleURLTypes` — registers the `accordbible://` custom URL scheme (`org.accordbible.mobile`).
- `UIBackgroundModes: ["audio"]` — allows Bible audio and podcasts to continue playing when the screen is locked or the app is backgrounded.

---

## 4. Known Gaps / Maintenance Notes
- `getPendingDeepLink()` currently returns an empty object `{}` on both Android and iOS; cold-start deep links are queued in Go via `AcceptDeepLink` and pulled by the frontend calling `TakePendingDeepLink` over RPC instead.
- If Go packages under `go/` change, you must rebuild `accordbible.aar` (Android) or `Mobilecore.xcframework` (iOS) before building the native shell—otherwise the native app runs stale Go code.
