#!/usr/bin/env python3
"""Generates the two front-ends from ONE source file, app.src.html:

  index.html       -> embedded in the Windows app (adds the update check + local heartbeat)
  docs/index.html  -> the web app for GitHub Pages / Netlify (adds install-as-app + offline shell)

Blocks marked <!--[desktop]-->...<!--[/desktop]--> or /*[desktop]*/...//*[/desktop]*/ (and [web]) belong to one platform only.
Run:  python3 build_ui.py     (after editing app.src.html, config.js or VERSION), then commit the generated files.
Standard library only.
"""
import pathlib, re, shutil

root = pathlib.Path(__file__).parent
ver = (root / "VERSION").read_text().strip()
src = (root / "app.src.html").read_text(encoding="utf-8").replace("%VERSION%", ver)


def render(platform):
    other = "web" if platform == "desktop" else "desktop"
    out = re.sub(r"<!--\[%s\]-->.*?<!--\[/%s\]-->" % (other, other), "", src, flags=re.S)
    out = re.sub(r"/\*\[%s\]\*/.*?/\*\[/%s\]\*/" % (other, other), "", out, flags=re.S)
    out = re.sub(r"<!--\[/?%s\]-->|/\*\[/?%s\]\*/" % (platform, platform), "", out)
    assert "[desktop]" not in out and "[web]" not in out
    return out


(root / "index.html").write_text(render("desktop"), encoding="utf-8")

docs = root / "docs"
docs.mkdir(exist_ok=True)
(docs / "index.html").write_text(render("web"), encoding="utf-8")
shutil.copyfile(root / "config.js", docs / "config.js")
shutil.copyfile(root / "logo.svg", docs / "logo.svg")
(docs / ".nojekyll").write_text("")
(docs / "manifest.webmanifest").write_text('''{
 "name": "Report Tracker",
 "short_name": "Report Tracker",
 "description": "Track how many users/reports are done each day for A, B and C Range.",
 "start_url": "./",
 "scope": "./",
 "display": "standalone",
 "background_color": "#0e131b",
 "theme_color": "#4f46e5",
 "icons": [
  {"src": "icon-192.png", "sizes": "192x192", "type": "image/png"},
  {"src": "icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any"}
 ]
}
''')
(docs / "sw.js").write_text('''// Report Tracker service worker: keeps the app shell available offline.
// It only handles this site's own files - never the online database/login requests.
const C = "rt-%s";
self.addEventListener("install", e => {
  e.waitUntil(caches.open(C).then(c => c.addAll(["./", "index.html", "config.js", "logo.svg", "manifest.webmanifest", "icon-192.png", "icon-512.png"])).then(() => self.skipWaiting()));
});
self.addEventListener("activate", e => {
  e.waitUntil(caches.keys().then(k => Promise.all(k.filter(x => x !== C).map(x => caches.delete(x)))).then(() => clients.claim()));
});
self.addEventListener("fetch", e => {
  if (e.request.method !== "GET") return;
  if (new URL(e.request.url).origin !== self.location.origin) return; // never cache the database/login
  e.respondWith(fetch(e.request).then(r => {
    const copy = r.clone();
    caches.open(C).then(c => c.put(e.request, copy));
    return r;
  }).catch(() => caches.match(e.request).then(m => m || caches.match("index.html"))));
});
''' % ver)
print("UI build ok:", ver)
