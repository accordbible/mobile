# Languages, Fonts & Appearance

AccordBible Mobile is built from the ground up for **English**, **Traditional Chinese (繁體中文)**, and **Simplified Chinese (简体中文)**—with bundled biblical **Hebrew** and **Greek** fonts for crisp offline rendering on every Android and iOS device.

---

## Step-by-Step User Guide

1. **Change UI Language**:
   - Open **Settings → Appearance → Language** and choose **English**, **繁體中文**, or **简体中文**.
   - Book names, menus, tool labels, and Documentation links switch automatically.
2. **Customize Colors & Dark Mode**:
   - Toggle **Settings → Toggle Features → Dark Mode**.
   - Pick custom **Primary**, **Secondary**, and **Negative** theme colors under **Settings → Appearance**.
3. **Pronunciation Accents**:
   - Set **English Accent** (`American` / `British`) and **Chinese Accent** (`Mandarin` / `Cantonese`) for offline word lookup TTS.
4. **Interlinear Readability**:
   - Enable **Settings → Toggle Features → Larger Interlinear** if superscript glosses feel too small on a phone screen.

---

## Bundled Offline Typography

No internet font downloads are required—original-language fonts are packaged directly inside the app:

| Font File | Script |
| :--- | :--- |
| `KoineGreek.ttf` | Polytonic biblical Greek (`OGNT`, `ARLXX`, lexicons, morphology) |
| `sileot.ttf` / `sileotsr.ttf` | Biblical Hebrew & Aramaic with niqqud & cantillation (`BHS5`, `AHGB*`) |
| `nunito-v16-latin-regular.woff2` | Clean Latin UI typography |

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Translations Bundle** | `go/internal/i18n/translations_data.json` & `translations.go` (`eng`, `tc`, `sc`) |
| **Frontend Lookup Helper** | `store.t(key)` in [appStore.ts](../../../frontend/src/stores/appStore.ts) |
| **Fonts Directory** | `frontend/src/assets/fonts/` |
| **Scripture Styles** | `frontend/src/assets/css/bible.css` |
| **Book Name Matching** | `bookHaystack()` / `bookMatches()` in [bibleOptions.ts](../../../frontend/src/utils/bibleOptions.ts) indexes abbreviations & full names across all 3 languages. |
