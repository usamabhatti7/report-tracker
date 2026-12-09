// Report Tracker backend settings (Supabase). See SETUP-BACKEND.md.
// The anon / publishable key is MEANT to be public: the database's row-level security decides who can see what.
// NEVER put the "service_role" / "secret" key here.
window.RT_CONFIG = {
  url: "",      // Project URL, e.g. "https://abcdefgh.supabase.co"
  anonKey: "",  // Project Settings -> API -> anon (or publishable) key
  siteUrl: "https://usamabhatti7.github.io/report-tracker/" // where password-reset links open (Windows app)
};
