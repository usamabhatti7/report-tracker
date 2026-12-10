# Backend setup (Supabase, free)

Do this once. About 10 minutes.

## 1. Create the project
1. Sign up at <https://supabase.com> and click **New project**.
2. Pick any name and region, set a database password (save it), wait ~2 minutes.

## 2. Create the tables
1. Open **SQL Editor → New query**.
2. Paste the whole of `supabase/setup.sql` from this repo and click **Run**.

## 3. Auth settings
- **Authentication → Providers → Email**: keep enabled. For a small team, turn **Confirm email** off so people can sign in right after sign-up (the free built-in email service is rate limited; for many users set up your own SMTP under Project Settings → Auth).
- **Authentication → URL Configuration**: set **Site URL** to your web address, e.g. `https://usamabhatti7.github.io/report-tracker/`, and add it (and your Netlify URL) under **Redirect URLs**. Password-reset emails link here.

## 4. Connect the app
1. **Project Settings → API**: copy the **Project URL** and the **anon / publishable** key.
2. Put them in `config.js`:
   ```js
   window.RT_CONFIG = { url: "https://xxxx.supabase.co", anonKey: "eyJ...", siteUrl: "https://usamabhatti7.github.io/report-tracker/" };
   ```
3. Run `python3 build_ui.py`, then commit and push. The Windows build (GitHub Actions) and the web version both pick it up.

> The anon/publishable key is meant to be public; the database rules (RLS) protect the data. **Never** put the `service_role` key anywhere in this repo.

## 5. Make yourself super admin
1. Open the app and **sign up** with your account first (e.g. username `usama`).
2. In the SQL Editor run (with your username):
   ```sql
   update public.profiles set role='super' where lower(username)=lower('usama');
   ```
3. Sign out and in again: a **Team** tab appears, with a **People** list where you can make others **Admin** (can see everyone's totals) or back to **User**. Everyone else stays a normal user and only sees their own entries.

Roles: **User** (own entries) → **Admin** (also sees the Team tab) → **Super admin** (also changes roles). Only one super admin is set by SQL; nobody can change it from the app.

The **Team** tab is the dashboard for admins and the super admin: filters, totals, a daily chart, and every entry of everyone, which admins can add, edit and delete. Only the **super admin** can also create users, rename them, send a password reset email, change roles or delete accounts. Click a name to open one person.

**Creating users:** in the Team tab click **+ Add user**, fill in username, email, a starting password and the role. It works best with **Confirm email** turned off in Supabase. Tell the person their password; they can change it in the Account tab.

**Upgrading an existing project:** run, in order, `supabase/upgrade-1.7.sql`, `supabase/upgrade-1.8.sql` and `supabase/upgrade-1.11.sql` in the SQL Editor (skip the ones you already ran).

## Notes
- Log in with **email or username** plus password; the username chosen at sign-up is what admins see. (Passwords: at least 8 characters.)
- The Windows app now needs internet.
