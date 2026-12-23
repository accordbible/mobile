# Original-Language Tooltips & English / Chinese Dictionary Lookup

Tap any word in **AccordBible Mobile** to inspect its meaning, grammar, morphology, or pronunciation without leaving the chapter.

---

## 1. Original-Language & Morphology Tooltips (`TooltipPopup.vue`)

### Step-by-Step User Guide
1. Open an original-language edition (`AHGB`, `AHGB-Int`, `ARLXX`, etc.) or any tagged Bible with Strong's links.
2. **Tap a word or morphology tag** (or hover with a mouse/stylus when **Settings → Hover Tooltip** is enabled):
   - **On Phones (`< 768px`)**: Opens a smooth **bottom sheet** labeled **Lexicon**, **Morphology**, or **Bible Note** with a close (`×`) button.
   - **On Tablets / Desktop (`>= 768px`)**: Displays an anchored floating popover positioned cleanly inside the viewport.
3. **Play pronunciation audio** directly inside the tooltip:
   - On iOS, audio sources are automatically resolved via `resolveAudioSrc()` so inline playback works seamlessly.
   - Use the attached **Playback Speed** control (`audioRate.ts`) to slow down tricky Hebrew/Greek words (`0.5×`–`2.0×`).
4. **Follow cross-links** inside the tooltip to open the full Lexicon, Word Study, or Morphology tool.

---

## 2. English & Chinese Word Lookup (`EnglishLookupPopup.vue`)

### Step-by-Step User Guide
1. **Select any English or Chinese word** inside the Bible reader or a study tool (or press **`Cmd/Ctrl + E`** on a keyboard).
2. Tap **`abc` (Lookup)** on the floating **Selection Action Bar**.
3. The popup displays:
   - Offline **WordNet English** definitions, parts of speech, synonyms, and examples (or **Chinese dictionary** entries when looking up CJK text).
   - **Pronunciation button**: Speaks the word offline using your preferred **English Accent** or **Chinese Accent** configured in **Settings → Appearance**.

---

## Developer Guide

| Feature | Frontend Files | Backend Files & RPCs |
| :--- | :--- | :--- |
| **Tooltips** | [TooltipPopup.vue](../../../frontend/src/components/common/TooltipPopup.vue), [useTooltip.ts](../../../frontend/src/composables/useTooltip.ts) | `GetTooltipData(word)`, `GetBibleWordNote(bible, path)`, `GetParsingDescription(bible, code)` in `go/internal/db/tooltips.go` (in-memory sub-2ms lookups) |
| **English / Chinese Lookup** | [EnglishLookupPopup.vue](../../../frontend/src/components/common/EnglishLookupPopup.vue), [useEnglishLookup.ts](../../../frontend/src/composables/useEnglishLookup.ts) | `LookupEnglishWord(word)` (`go/internal/db/wordnet.go`), `LookupChineseWord(word)` (`go/internal/db/chinese_dict.go`), `LookupOriginalWord(word)` (`go/internal/db/original_lookup.go`) |
| **Pronunciation & Speed** | [audioRate.ts](../../../frontend/src/composables/audioRate.ts), [audioPlayback.ts](../../../frontend/src/composables/audioPlayback.ts), [tts.ts](../../../frontend/src/utils/tts.ts) | `SpeakEnglish(text, accent)`, `SpeakChinese(text, accent)`, `SpeakOriginal(text, lang)` in `go/internal/tts/` |
| **Hover Toggle** | `store.settings.hover_tooltip` | `config.UserSettings.HoverTooltip` |
| **iOS Audio Note** | `TooltipPopup.vue` explicitly removes `<source>` tags and calls `audio.load()` after `resolveAudioSrc()` on `Capacitor.getPlatform() === 'ios'` to prevent WebKit playback stalls. | |
