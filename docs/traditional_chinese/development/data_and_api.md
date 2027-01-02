# 資料存取、綁定與擴充

---

## SQLite 連線池與記憶體查詢（`internal/db/`）

- `internal/db/pool.go` 管理 `~/accordbible/data/` 與 `~/accordbible/data_custom/` 下 `.bible`、`.commentary`、`.lexicon`、`.book`、`.clause`、`morphology.sqlite`、`images.sqlite` 與 `vectors/*.db` 的並行讀取存取。
- `internal/db/tooltips.go` 提供 2 毫秒內的記憶體查詢，支援希伯來文／希臘文形態學與 `ABHL`／`ABGL`／Strong's 詞典（含 `wordstudy` 連結與 `ABHL`/`ABGL` 懸停詞典提示）。
- `internal/db/vectors.go` 在執行語義搜索時，對本地向量嵌入執行餘弦相似度排序。

---

## Wails 綁定（`app.go`）

`app.go`（以及 `app_update.go`、`journey_map.go`、`playlist.go`、`workspace_files.go`）中 `*App` 的每個匯出方法都會由 Wails 綁定至前端（`frontend/wailsjs/go/main/App`）。
> [!NOTE]
> `main.go` 呼叫了 `keepWailsMethods()`，確保 Go 連結器保留透過反射呼叫的 `App` 方法。

主要方法群組：
- **設定與資源**：`GetSettings`、`SaveSettings`、`GetResources`、`RescanResources`、`GetTranslations`
- **聖經與搜索**：`GetBibleChapterHTML`、`GetBibleChapterVerses`、`CompareVerse`、`SearchBible`、`SearchBibleAll`、`GetTooltipData`
- **研經工具**：`GetCommentary`、`GetCommentarySpan`、`GetMorphology`、`GetXrefs`、`GetTSKE`、`GetChapterIndexes`、`GetBookIndexes` 等
- **筆記與匯出**：`GetNote`、`SaveNote`、`GetNotepad`、`SaveNotepad`、`ConnectGoogleDrive`、`SyncNotesNow`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`、`SavePNG`
- **代理**：`GetAgentBackends`、`GetAgentCatalog`、`StreamWorkspacePrompt`、`RunAgentLookup`

---

## 查詢引擎（`internal/api/query_engine.go`）

三冒號查詢引擎同時驅動**快速搜索欄**與選用的**本地 HTTP API**（`/api/data`、`/api`）。它解析 `keyword:::options:::query` 字串，並分派至與 GUI 相同的 `internal/db` 與 `internal/parser` 函式。

---

## 新增研經工具步驟

1. **後端**：在 `internal/db/` 加入查詢函式，並在 `app.go` 暴露 `*App` 方法（視需要於 `internal/api/query_engine.go` 加入對應 `case`）。
2. **前端元件**：在 `frontend/src/components/tools/` 建立 Vue 元件（接收作用中標籤頁屬性，並在同步開啟時響應 `store.currentBook/Chapter/Verse`）。
3. **註冊工具**：將工具 ID 與標籤加入 `frontend/src/utils/toolMenu.ts`（`toolOptions`、`toolLabel`），並在 `App.vue` / `MultiTool.vue` 中接線。
4. **多語系翻譯**：在 `internal/i18n/translations_data.json` 加入英文、繁體中文（`tc`）與簡體中文（`sc`）字串。

---

## 動態語音目錄與自訂資料（`internal/install/`）

- **公開語音目錄（`audio_catalog.json`）**：託管於 `accordbible/data` 根目錄（`audio` 陣列包含 `{ label, module, repo, folder }`）。`RefreshPublicAudioCatalog` 會在執行期擷取並快取至 `data/.audio_catalog.json`（離線時回退至內建 `audioCatalog`），無需重新發佈應用程式即可增改公開語音倉庫。
- **私有 `data_custom` 與自訂語音（`custom_catalog.json`）**：託管於 `accordbible/data_custom`，透過選用的唯讀 GitHub Fine-grained PAT（`developer_data_token`，權限 `Contents: Read-only`）並經由 `install.WithToken(ctx, token)` 作用域傳遞存取權限。
  - `VerifyDeveloperDataToken`（`VerifyCustomAccess`）負責驗證倉庫讀取權限並進行 5 分鐘記憶體快取；跨網域重新導向時自動移除 `Authorization` 標頭。
  - `syncCustomData` 依據 `data_custom/.manifest.json` 執行含可用空間檢查的 SHA 增量同步，並將 `custom_catalog.json` 快取至 `data_custom/.custom_catalog.json`。
  - 下載的私有語音存放於 `data_custom/audio/bibles/<module>/<folder>`，僅在權杖驗證通過時合併進 `ListBibleAudio`、`ResolveBibleAudioLabel`、`EstimateBibleAudio` 與 `InstallBibleAudio`。

### 逐步建立 `data_custom` 專用 Fine-grained PAT（開發者指南）

只需建立**一個 Fine-grained Personal Access Token（PAT）**（優於 Classic PAT），即可同時唯讀存取 `accordbible/data_custom` 以及組織下所有獨立的私有語音倉庫：

1. 使用已加入 `accordbible` 組織（且具備私有倉庫唯讀權限）的 GitHub 帳號登入。
2. 前往 **Settings → Developer settings → Personal access tokens → Fine-grained tokens**（`https://github.com/settings/personal-access-tokens/new`），點擊 **Generate new token**。
3. 填寫 **Token name**（例如 `同心聖經 data_custom read-only`）並選擇 **Expiration**（有效期限）。
4. 在 **Resource owner** 中選擇組織 **`accordbible`**。
5. 在 **Repository access** 中選擇 **All repositories**（建議，讓同一權杖涵蓋 `data_custom` 與所有私有語音倉庫），或選擇 **Only select repositories** 並勾選 `data_custom` 及所需語音倉庫。
6. 展開 **Permissions → Repository permissions**，設定：
   - **Contents**：**Read-only**
   - **Metadata**：**Read-only** *（自動勾選）*
7. 點擊 **Generate token** 並複製產生的權杖（以 `github_pat_` 開頭）。
8. 在 同心聖經 中開啟 **設定 → 資料 → 開發者資料權杖**，貼上該權杖並移出輸入框（或儲存設定）。應用程式會自動驗證權限；通過後，**檢查資料更新**與**更多語音**將自動包含 `data_custom` 及私有語音倉庫。

> [!NOTE]
> 組織管理員需於 **Organization Settings → Personal access tokens → Settings** 中允許使用 Fine-grained PAT。將成員移出組織後，其權杖將立即失去後續下載權限。

- `internal/db/interlinear.go` 依 `int_interlinear_lang`／`int_translation_lang`（`en`、`tc`、`sc`、`off`）動態注入 `AHGB-Int.bible`、`ARLXX-Int.bible`、`ARLXX-Int-a.bible`（`Bible` 與 `Verses` 資料表）的 `{{I:<id>}}`（上層：`Interlinear*` → `Gloss*`）與 `{{T:<id>}}`（下層：`Translation*` → `-`）佔位符。

---

## 2.2 版資料庫結構變更與退役檔案

### 保留但有重大結構／格式變更
- **`morphology.sqlite`**：`LexicalEntry` 統一為單一**無尾隨逗號**的 `ABHL`/`ABGL` 編號（退役 `E*`/`L*` 編號），統一九個三語欄位（`Gloss`、`Interlinear`、`Translation`、`Gloss_TC`、`Interlinear_TC`、`Translation_TC`、`Gloss_SC`、`Interlinear_SC`、`Translation_SC`），並新增 `idx_lexical` 與 `idx_bcv` 索引。
- **`morphologyLXX.sqlite`**：`LexicalEntry` 統一為無逗號 `ABGL` 編號，`RefinedTranslation` 更名為 `Translation`、`InterlinearChinese` 更名為 `Interlinear_TC` 以對齊九個三語欄位，原文字詞研經僅統計 `Source = 'main'`。
- **`original/AHGB-Int.bible`、`original/ARLXX-Int.bible`、`original/ARLXX-Int-a.bible`**：`Bible` 與 `Verses` 資料表改為雙層動態佔位符（`{{I:<tagId>}}` 與 `{{T:<tagId>}}`），執行期依 `int_interlinear_lang`／`int_translation_lang` 動態注入並已完成 `VACUUM`。
- **`mapping_BHSA_LXX.sqlite`**：新增節層級 `verse_divergence` 索引（24,502 筆舊約對應）。
- **`lookup/english.sqlite`**：整合 WordNet（OEWN Plus）與 3,079 筆三語聖經人名／地名（`bible_names`、`bible_name_aliases`）。

### 更名並重建（`ABHL`／`ABGL` 詞形與書卷索引）
- `ConcordanceMorphology.lexicon` → **`lexicons/Forms.lexicon`**
- `ConcordanceMorphologyLXX.lexicon` → **`lexicons/FormsLXX.lexicon`**
- `ConcordanceBook.lexicon` → **`lexicons/Books.lexicon`**
- `ConcordanceBookLXX.lexicon` → **`lexicons/BooksLXX.lexicon`**

### 新增／整併資料庫
- **`lexicons/ABHL*.lexicon` 與 `lexicons/ABGL*.lexicon`**：主要三語希伯來文／希臘文詞典（英／繁／簡）。
- **`encyclopedia/ABE*.data` 與 `encyclopedia/abe_index.sqlite`**：統一百科全書、v7 地點／地圖／旅程、人物／關係圖、範圍索引與 60 篇精選主題。
- **`collections.sqlite`**：整併福音合參、平行經文、應許、104 處新約引舊約、273 份聖經清單與 5,722 處直接引語。
- **`infographics.sqlite`**、**`atlas.sqlite`**、**`chronology.sqlite`**、**`study_titles.sqlite`**、**`lookup/chinese.sqlite`**，以及核心下載 **`bibles/ABT-LXX.bible`**。

### 已退役舊檔（不再使用）
- `lexicons/Morphology.lexicon`、`lexicons/MorphologyLXX.lexicon`
- `lexicons/ConcordanceMorphology*.lexicon`、`lexicons/ConcordanceBook*.lexicon`
- `collections3.sqlite`
- `indexes2.sqlite`、`data/dictionary.data`、`data/encyclopedia.data`、`data/exlb3.data`、`data/biblePeople.data`
- `vectors/*.db`
