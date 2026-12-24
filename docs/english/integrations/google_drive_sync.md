# Google Drive Notes Sync — Setup & Troubleshooting (Mobile)

**AccordBible Mobile** stores your personal Markdown notes locally on your device — completely functional **without** any cloud setup:
- **Android**: `/storage/emulated/0/Documents/accordbible/agentic-workspace/notes/` (or app-private `files/accordbible/agentic-workspace/notes/`)
- **iOS / iPadOS**: **Files app → On My iPhone / iPad → AccordBible → notes/**

Google Drive sync is **optional** and uses **your own Google Cloud OAuth 2.0 credentials** to store notes privately in Drive's hidden **App Data folder** (`drive.appdata`).

---

## Direct Google Cloud Console Links

Make sure the **same Google Cloud project** is selected in the top dropdown on every page:

| Purpose | Direct URL |
| :--- | :--- |
| **Enable Google Drive API** | https://console.cloud.google.com/apis/library/drive.googleapis.com |
| **Google Auth Platform Overview** | https://console.cloud.google.com/auth/overview |
| **Branding (App Name & Email)** | https://console.cloud.google.com/auth/branding |
| **Audience (Testing / Test Users)** | https://console.cloud.google.com/auth/audience |
| **Data Access (Scopes)** | https://console.cloud.google.com/auth/scopes |
| **OAuth Clients (ID & Secret)** | https://console.cloud.google.com/auth/clients |
| **Manage Existing App Grants** | https://myaccount.google.com/permissions |

---

## Technical Values Used by AccordBible Mobile

- **OAuth Scope**: `https://www.googleapis.com/auth/drive.appdata`
- **Default Redirect URI**: `http://127.0.0.1:33355/auth`
- **Saved Token**: `<notes_dir>/.drive-token.json`
- **Sync State**: `<notes_dir>/.drive-sync.json`
- **Conflict Copies**: `<notes_dir>/conflicts/` (local-only, never synced)

---

## New Setup (Step-by-Step)

1. **Create a project** in [Google Cloud Console](https://console.cloud.google.com/) (e.g., `AccordBible Notes`).
2. **Enable Google Drive API** on that project: https://console.cloud.google.com/apis/library/drive.googleapis.com.
3. **Configure [Google Auth Platform](https://console.cloud.google.com/auth/overview)**:
   - **Branding**: App name, your support email, your developer contact email → Save.
   - **Audience**: Choose **External**. Leave in **Testing** and add your exact Google email under **Test users → + Add users**, **OR** click **Publish app** (*In production*) so refresh tokens don't expire every 7 days.
   - **Data Access**: Add scope `https://www.googleapis.com/auth/drive.appdata` → Update → Save.
4. **Create an OAuth client** under [Clients](https://console.cloud.google.com/auth/clients):
   - Recommended: **Desktop app** (accepts loopback redirects automatically).
   - Alternative: **Web application** with exact **Authorized redirect URI** `http://127.0.0.1:33355/auth` (`127.0.0.1`, plain `http://`, no trailing slash).
5. **Enter in AccordBible Mobile**: Open **Settings → Cloud Notes Sync**, paste your **Google client ID** and **Google client secret**, save, then tap the **Google Drive** cloud button in **Notes** or **Notepad**.

---

## Troubleshooting Blocked Sign-In & Existing Keys

| Error / Symptom | Cause | Fix |
| :--- | :--- | :--- |
| **`Error 403: access_denied`** — *"has not completed the Google verification process"* | App is in **Testing** mode and your email isn't in **Test users** | Go to [Audience](https://console.cloud.google.com/auth/audience) → **Test users → + Add users** (or publish to **In production**) |
| **`Error 400: redirect_uri_mismatch`** | **Web application** client missing exact `http://127.0.0.1:33355/auth` | Edit the client on [Clients](https://console.cloud.google.com/auth/clients) or switch to a **Desktop app** client |
| **"This app is blocked"** (no `Advanced` button) | Missing `drive.appdata` scope, Workspace org policy, or stale grant | Check [Data Access](https://console.cloud.google.com/auth/scopes), try a personal `@gmail.com` account, and remove broken grants at [Third-party apps](https://myaccount.google.com/permissions) |
| **`Error 401: invalid_client`** | Secret rotated/deleted or mismatched ID & secret | Verify/regenerate secret on [Clients](https://console.cloud.google.com/auth/clients) and re-save in Settings |
| **`Error 400: invalid_grant`** or stops after **7 days** | Testing-mode refresh tokens expire after 7 days | Delete `.drive-token.json` inside your `notes/` folder and reconnect; switch Audience to **In production** to prevent expiry |
| **`403 accessNotConfigured`** | Drive API not enabled on the project owning this Client ID | Open [Drive API Library](https://console.cloud.google.com/apis/library/drive.googleapis.com) with the matching project selected and click **Enable** |
| **Port `33355` busy** | Another local app is listening on port `33355` | Close it while signing in and retry |

---

## Replacing or Resetting an Existing Key

Your local Markdown notes are **never deleted** when replacing credentials.
1. *(Optional)* Export a `.zip` backup via **Export Notes Zip**.
2. Update your Client ID & Client Secret in **Settings → Cloud Notes Sync** and save.
3. Delete `.drive-token.json` from your `notes/` folder (and `.drive-sync.json` if switching to a **different Google Cloud project** or **Google account**).
4. Re-open AccordBible Mobile and tap the **Google Drive** cloud button to sign in fresh.
