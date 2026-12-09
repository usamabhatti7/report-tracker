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

## 5. Make yourself admin
1. Open the app and **sign up** with your account first.
2. In the SQL Editor run (with your username):
   ```sql
   update public.profiles set role='admin' where lower(username)=lower('YOUR_USERNAME');
   ```
3. Sign out and in again: a **Team** tab appears. Admins can see everyone's totals but cannot delete other people's entries.

## Notes
- Sign-in uses **email + password**; the **username** chosen at sign-up is what the admin sees.
- The Windows app now needs internet.
