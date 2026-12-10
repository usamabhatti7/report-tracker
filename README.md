<p align="center">
  <img src="assets/banner.svg" alt="Report Tracker - track daily reports for A, B and C Range" width="100%">
</p>

<p align="center">
  <a href="https://usamabhatti7.github.io/report-tracker/"><img alt="Open the web app" src="https://img.shields.io/badge/web%20app-open%20now-4f46e5?style=for-the-badge&logo=googlechrome&logoColor=white"></a>
  <a href="../../releases/latest"><img alt="Download for Windows" src="https://img.shields.io/github/v/release/usamabhatti7/report-tracker?style=for-the-badge&label=download&logo=windows&logoColor=white&color=0078D6"></a>
  <img alt="Built with Go" src="https://img.shields.io/badge/built%20with-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white">
  <img alt="Made by UB Labs" src="https://img.shields.io/badge/made%20by-UB%20Labs-0f172a?style=for-the-badge">
</p>

<p align="center">
  <b>Log how many users or reports you finish each day, split by <span>A&nbsp;Range</span> (blue), <span>B&nbsp;Range</span> (green) and <span>C&nbsp;Range</span> (orange).</b><br>
  See today's total at a glance, browse the full history, fill it from Excel and export it back. Sign in on Windows or the web, with a team view for admins.
</p>

<p align="center">
  <img src="assets/demo.gif" alt="Report Tracker demo: adding entries, filtering history and switching to dark mode" width="720">
</p>

<p align="center"><img src="assets/divider.svg" alt="" width="100%"></p>

## ✨ Features

| | |
|---|---|
| 📅 **Today** | Today's total plus A / B / C counts, a live share bar, and a quick entry form (date, users tracked, range) |
| 🗓️ **DD-MM-YYYY** | Every date in the app and in Excel files is shown as day-month-year |
| 🗂️ **History** | All-time totals per range, every entry in a table, filter by range, delete entries |
| 📤 **Excel in & out** | **Save to Excel** exports `Date \| Users Tracked \| Range`; **Import Excel** (or CSV) fills your history from a file; **Template** gives you an empty sheet |
| 🌗 **Light & dark** | Switch themes any time, your choice is remembered |
| 🎬 **Smooth animations** | Counting numbers, floating **+N** on add, slide-out on delete (respects "reduce motion") |
| 🪟 **Windows app** | Proper installer + uninstaller, Start Menu / Desktop shortcuts, **auto-update** |
| 🌐 **Web app** | Same screen in any browser or phone, installable and works offline |
| 👥 **Accounts & roles** | Sign up / log in with **email or username** (Windows and web share one login). **User**, **Admin** and **Super admin** roles, see [Roles](#-roles) |
| 👤 **Account tab** | See your details, **change your password**, sign out |
| 🔒 **Private** | Row-level security in the database: users can never read each other's entries, and only the super admin can change anything of other people's. No tracking |

## 🖼️ Screenshots

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/today-dark.png">
    <img src="assets/today-light.png" alt="Today tab" width="46%">
  </picture>
  &nbsp;
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/history-dark.png">
    <img src="assets/history-light.png" alt="History tab" width="46%">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/mobile-dark.png">
    <img src="assets/mobile-light.png" alt="Phone layout" width="24%">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/login-dark.png">
    <img src="assets/login-light.png" alt="Login" width="30%">
  </picture>
  &nbsp;
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/team-dark.png">
    <img src="assets/team-light.png" alt="Admin Team tab" width="60%">
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/superadmin-dark.png">
    <img src="assets/superadmin-light.png" alt="Super admin viewing and editing one user" width="46%">
  </picture>
  &nbsp;
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/account-dark.png">
    <img src="assets/account-light.png" alt="Account tab with change password" width="46%">
  </picture>
</p>

<p align="center"><img src="assets/divider.svg" alt="" width="100%"></p>

## 👑 Roles

| Role | Can do |
|---|---|
| **User** | Menu: **Today, History, Account**. Add, view and delete their own entries; import / export Excel; change their own password |
| **Admin** | Menu: **Team, History, Account**. The **Team dashboard** with filters (period, custom dates, user, range), totals, a daily trend chart, a per-person table, and **every entry of everyone** with **add / edit / delete**; team Excel export; open any person |
| **Super admin** | Everything an admin can, plus account control: **create users**, rename them, send a password reset email, switch them between User and Admin, or delete the account |

Everyone who signs up starts as a **User**. The first super admin is set once with a line of SQL (see [SETUP-BACKEND.md](SETUP-BACKEND.md)); nobody can change that from the app.

## 📥 Excel and CSV

- **Save to Excel** (History tab) downloads `Tracking_User_Report.xlsx` with `Date | Users Tracked | Range`.
- **Template** downloads an empty sheet with those columns.
- **Import Excel** fills your history from an `.xlsx` or `.csv` file (a `.json` backup works too). Dates can be real Excel dates, `01-12-2026` (day first), `2026-12-01` or `5-Dec-2026`; *Users Tracked* can be `12` or `12 Users Tracked`; *Range* can be `A`, `B`, `C` or `A Range`.
- You see a summary before anything is saved, and rows already in your history (same date, range, count) are skipped, so importing the same file twice never doubles anything.

<p align="center"><img src="assets/divider.svg" alt="" width="100%"></p>

## 🔐 Accounts & shared database (one-time setup)

Logins and data live in a free [Supabase](https://supabase.com) project that you own. Follow **[SETUP-BACKEND.md](SETUP-BACKEND.md)** (about 10 minutes), then paste the project URL and public key into `config.js`.

## 🚀 Get it

### 🪟 Windows app
1. Download **`ReportTracker-Setup-v1.11.0.exe`** from the [latest release](../../releases/latest) and run it.
2. Follow the wizard. It installs for your user only (**no administrator rights**), adds shortcuts and registers in **Windows Settings → Apps**, so you can uninstall it like any other program.
3. The app checks for new versions on startup and offers a one-click **Update now**.

> `ReportTracker.exe` on the same page is the portable version, no install needed.
> Windows SmartScreen may warn about an unknown publisher (the app isn't code-signed): choose **More info → Run anyway**.

### 🌐 Web app
Open **<https://usamabhatti7.github.io/report-tracker/>** on desktop or phone.
- Log in with the same account as the Windows app; entries are stored in the shared database. **Import Excel**, **Template** and **Backup** are in the History tab, and old local entries can be uploaded once after login.
- Choose **Install as app** in Chrome or Edge to use it like a normal app, even offline.

### 📁 Where the Windows app saves things
| What | Location |
|---|---|
| Entries | In the shared database (needs internet). Older local `tracker_data.json` can be imported once after login |
| Excel export | Your browser's **Downloads** folder (`Tracking_User_Report.xlsx`) |

## 🛠️ For developers

<details>
<summary><b>Build, release and hosting</b></summary>

<br>

**Build** (needs [Go](https://go.dev/dl/) 1.21+, no other dependencies)
- Windows: double-click `build.bat`
- Linux / macOS: `./build.sh`

Both produce `ReportTracker.exe` and `ReportTracker-Setup-<version>.exe`. The version comes from the `VERSION` file.

**Release**: push a tag such as `v1.11.0`; GitHub Actions builds both executables and attaches them to a GitHub Release.

**Auto-update**: on startup the app asks GitHub for this repo's latest release and, if it is newer, offers to download and run its installer. Forking? Change `repoOwner` / `repoName` in `update.go`.

**Web version**: the files in `docs/` are generated, together with `index.html`, from `app.src.html` by `python3 build_ui.py`; edit `app.src.html`, never the generated files, and re-run it after changing it or `VERSION`.
- *GitHub Pages*: **Settings → Pages → Deploy from a branch → `main` / `/docs`**.
- *Netlify*: import the repo. `netlify.toml` already publishes `docs/`, and no build command is needed.

**Project layout**

| Path | Purpose |
|---|---|
| `main.go` | Small local server that hosts the screen in the Windows app |
| `update.go` | Update check against GitHub Releases + one-click update |
| `app.src.html` | The one source of the screen (Windows + web) |
| `config.js` | Supabase URL + public key |
| `supabase/setup.sql` | Database tables, roles and security rules (full, safe to re-run) |
| `supabase/upgrade-1.7.sql`, `upgrade-1.8.sql`, `upgrade-1.11.sql` | Upgrades for projects created with an older version |
| `installer/` | Setup wizard + uninstaller |
| `docs/`, `build_ui.py` | Web version and its generator |
| `netlify.toml` | Netlify settings |
| `assets/` | README banner, screenshots, demo |
| `VERSION`, `icon.ico`, `logo.svg` | Version number and branding |

</details>

## 📝 Changelog

- **v1.11.0**: Dates everywhere are **DD-MM-YYYY** (typed fields auto-format, calendar button, Excel cells too). Admins and the super admin get a full **Team dashboard** (period / user / range filters, custom dates, daily trend chart, per-person table, all-entries table with add / edit / delete) and a leaner menu: **Team, History, Account**.
- **v1.10.0**: History tab can be **filled from Excel / CSV** (new **Import Excel** and **Template** buttons; reads our own export and ordinary Excel dates, skips duplicates).
- **v1.9.0**: Super admin can create users (username, email, password, role) from the Team tab.
- **v1.8.1**: Account tab layout fix.
- **v1.8.0**: **Account** tab (details, change password, sign out); super admin can open any user to see their entries and add / edit / delete them, rename users, send a password reset, change roles and delete accounts.
- **v1.7.0**: Log in with username or email; **super admin** role that can promote/demote admins; admin role renamed in the UI.
- **v1.6.0**: Sign up / log in, shared Supabase database for Windows + web, admin **Team** tab with Excel export, one-time import of old local entries.
- **v1.5.0**: README redesign with animated banner, demo and screenshots.
- **v1.4.0**: `netlify.toml` so Netlify publishes the web version automatically.
- **v1.3.0**: Web version (GitHub Pages): browser storage, Excel export, backup / restore, installable and offline.
- **v1.2.0**: Update check on startup with one-click **Update now**; more animations; author name.
- **v1.1.0**: Fixed deleting and adding entries; errors now show in the window; safer saving.
- **v1.0.0**: First release: Today / History tabs, A / B / C totals, light / dark mode, Excel export, installer.

<p align="center"><img src="assets/divider.svg" alt="" width="100%"></p>

<p align="center">
  Made with ❤️ by <b>Usama Bhatti</b> &middot; <b>UB Labs</b> &middot; &copy; 2026
</p>
