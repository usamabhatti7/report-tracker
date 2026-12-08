#!/usr/bin/env python3
"""Builds the web version (docs/) from the desktop app's index.html.

The web app is the same screen; only the storage layer differs: instead of the
local Go server, entries live in the browser (localStorage) and Excel/JSON files
are produced in the browser. Run `python3 build_web.py` after changing index.html
or VERSION, then commit docs/.  Standard library only.
"""
import pathlib, re

root = pathlib.Path(__file__).parent
ver = (root / "VERSION").read_text().strip()
h = (root / "index.html").read_text(encoding="utf-8")


def swap(old, new, count=1):
    global h
    assert old in h, "pattern not found: " + old[:60]
    h = h.replace(old, new, count)


def cut(start, end):
    """remove text from `start` up to and including `end`"""
    global h
    a = h.index(start)
    b = h.index(end, a) + len(end)
    h = h[:a] + h[b:]


# ---- head: relative URLs (GitHub Pages serves under /report-tracker/) + PWA ----
swap('href="/logo.svg">', 'href="logo.svg">\n<link rel="manifest" href="manifest.webmanifest"><meta name="theme-color" content="#4f46e5"><link rel="apple-touch-icon" href="icon-192.png">')
swap('src="/logo.svg"', 'src="logo.svg"')

# ---- no desktop update banner / update logic / quit beacon in the web app ----
cut('<div id="upd">', '</div>\n')  # the desktop update banner (the line ends right after it)
cut('/* ---- updates ---- */', "setTimeout(()=>checkUpd(false),1500);\n")
swap("addEventListener('pagehide',()=>navigator.sendBeacon('/api/bye'));\n", "")

# ---- footer ----
a = h.index("<footer>")
b = h.index("</footer>") + len("</footer>")
h = h[:a] + ('<footer>Report Tracker <span id="ver2"></span> &middot; &copy; 2026 UB Labs &middot; Created by Usama Bhatti'
             '<div style="margin-top:6px"><button class="linkbtn" id="installBtn" style="display:none">Install as app</button> '
             '<a class="linkbtn" style="text-decoration:none" href="https://github.com/usamabhatti7/report-tracker/releases/latest" target="_blank" rel="noopener">Get the Windows app</a></div></footer>') + h[b:]

# ---- history bar: backup / restore next to Excel ----
swap('<button class="primary" id="exp">Save to Excel</button></div>',
     '<div class="btns2"><button id="rs" title="Load a backup file (.json)">Restore</button><button id="bk" title="Download a backup of all entries">Backup</button><button class="primary" id="exp">Save to Excel</button></div></div>\n<input type="file" id="file" accept=".json,application/json" style="display:none">')
swap('<div class="msg" id="msg"></div>',
     '<div class="msg" id="msg"></div>\n<div class="msg">Your entries are saved in this browser on this device. Use <b>Backup</b> to keep a copy or move them to another device (<b>Restore</b>). The Windows app\'s <code>tracker_data.json</code> can be restored here too.</div>')
swap('.msg{margin-top', '.btns2{display:flex;gap:8px;flex-wrap:wrap}\n.msg{margin-top')

# ---- storage layer replaces the server API ----
a = h.index("async function api(p,body){")
b = h.index("const row=")
store = r'''const VERSION='%VERSION%',KEY='reportTracker.entries';
const load=()=>{try{const a=JSON.parse(localStorage.getItem(KEY));return Array.isArray(a)?a:[]}catch(e){return []}};
const persist=a=>{try{localStorage.setItem(KEY,JSON.stringify(a))}catch(e){throw new Error('Could not save: this browser is blocking or has full storage.')}};
const todayStr0=()=>{const d=new Date();return d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0')};
function stateNow(){
  const E=load(),t=todayStr0(),counts={A:0,B:0,C:0},totals={A:0,B:0,C:0};
  E.forEach(e=>{totals[e.range]+=e.count;if(e.date===t)counts[e.range]+=e.count});
  const history=E.slice().sort((x,y)=>x.date<y.date?1:x.date>y.date?-1:y.id-x.id);
  return {today:t,counts,totals,history,version:VERSION};
}
async function api(p,body){
  const E=load();
  if(p==='/api/state')return stateNow();
  if(p==='/api/add'){
    if(!/^\d{4}-\d{2}-\d{2}$/.test(body.date)||isNaN(Date.parse(body.date)))throw new Error('Invalid date');
    if(!['A','B','C'].includes(body.range))throw new Error('Pick A, B or C range');
    if(!Number.isInteger(body.count)||body.count<1||body.count>100000)throw new Error('Enter a number of users (1 or more)');
    E.push({id:E.reduce((m,e)=>Math.max(m,e.id),0)+1,date:body.date,range:body.range,count:body.count});
    persist(E);return stateNow();
  }
  if(p==='/api/delete'){
    const k=E.filter(e=>e.id!==body.id);
    if(k.length===E.length)throw new Error('That entry no longer exists');
    persist(k);return stateNow();
  }
  throw new Error('Unknown action');
}
addEventListener('storage',e=>{if(e.key===KEY)poll()});

/* ---- Excel export (same columns as the desktop app), built in the browser ---- */
function crc32(b){let t=crc32.t;if(!t){t=crc32.t=[];for(let n=0;n<256;n++){let c=n;for(let k=0;k<8;k++)c=c&1?0xEDB88320^(c>>>1):c>>>1;t[n]=c>>>0}}
  let r=-1;for(let i=0;i<b.length;i++)r=t[(r^b[i])&255]^(r>>>8);return(r^-1)>>>0}
function zipStore(files){
  const enc=new TextEncoder(),parts=[],cen=[];let off=0;
  const u16=v=>[v&255,(v>>8)&255],u32=v=>[v&255,(v>>8)&255,(v>>16)&255,(v>>>24)&255];
  for(const [name,txt] of files){
    const nb=enc.encode(name),d=enc.encode(txt),crc=crc32(d);
    const lh=new Uint8Array([0x50,0x4b,3,4,...u16(20),...u16(0x0800),...u16(0),...u16(0),...u16(0x21),...u32(crc),...u32(d.length),...u32(d.length),...u16(nb.length),...u16(0)]);
    parts.push(lh,nb,d);
    cen.push(new Uint8Array([0x50,0x4b,1,2,...u16(20),...u16(20),...u16(0x0800),...u16(0),...u16(0),...u16(0x21),...u32(crc),...u32(d.length),...u32(d.length),...u16(nb.length),...u16(0),...u16(0),...u16(0),...u16(0),...u32(0),...u32(off)]),nb);
    off+=lh.length+nb.length+d.length;
  }
  const size=cen.reduce((a,x)=>a+x.length,0);
  const end=new Uint8Array([0x50,0x4b,5,6,0,0,0,0,...u16(files.length),...u16(files.length),...u32(size),...u32(off),0,0]);
  return new Blob([...parts,...cen,end],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'});
}
function buildXlsx(){
  const X=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  const rows=load().slice().sort((a,b)=>a.date<b.date?-1:a.date>b.date?1:a.id-b.id);
  let sh='<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols><col min="1" max="1" width="12" customWidth="1"/><col min="2" max="2" width="20" customWidth="1"/><col min="3" max="3" width="12" customWidth="1"/></cols><sheetData>'+
   '<row r="1"><c r="A1" t="inlineStr" s="1"><is><t>Date</t></is></c><c r="B1" t="inlineStr" s="1"><is><t>Users Tracked</t></is></c><c r="C1" t="inlineStr" s="1"><is><t>Range</t></is></c></row>';
  rows.forEach((e,i)=>{const r=i+2,[y,m,d]=e.date.split('-').map(Number),serial=Math.round((Date.UTC(y,m-1,d)-Date.UTC(1899,11,30))/864e5);
    sh+=`<row r="${r}"><c r="A${r}" s="2"><v>${serial}</v></c><c r="B${r}" t="inlineStr"><is><t>${X(String(e.count).padStart(2,'0')+' Users Tracked')}</t></is></c><c r="C${r}" t="inlineStr"><is><t>${X(e.range)} Range</t></is></c></row>`});
  sh+='</sheetData></worksheet>';
  const H='<?xml version="1.0" encoding="UTF-8" standalone="yes"?>';
  return zipStore([
   ['[Content_Types].xml',H+'<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>'],
   ['_rels/.rels',H+'<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>'],
   ['xl/workbook.xml',H+'<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>'],
   ['xl/_rels/workbook.xml.rels',H+'<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>'],
   ['xl/styles.xml',H+'<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="14"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/><xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs></styleSheet>'],
   ['xl/worksheets/sheet1.xml',sh]]);
}
function download(blob,name){const a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;document.body.appendChild(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(a.href),4000)}

'''.replace('%VERSION%', ver)
h = h[:a] + store + h[b:]

# ---- buttons: export / backup / restore ----
a = h.index("$('exp').onclick=")
b = h.index("\n", a)
h = h[:a] + r'''$('exp').onclick=()=>{try{download(buildXlsx(),'Tracking_User_Report.xlsx');$('msg').textContent='Excel file downloaded: Tracking_User_Report.xlsx'}catch(e){banner(e.message)}};
$('bk').onclick=()=>{download(new Blob([JSON.stringify({app:'report-tracker',version:VERSION,exported:new Date().toISOString(),entries:load()},null,1)],{type:'application/json'}),'report-tracker-backup-'+todayStr0()+'.json');$('msg').textContent='Backup downloaded.'};
$('rs').onclick=()=>$('file').click();
$('file').onchange=async()=>{
  const f=$('file').files[0];$('file').value='';if(!f)return;
  try{
    let j;try{j=JSON.parse(await f.text())}catch(_){throw new Error('this is not a Report Tracker backup (.json) file')}
    const arr=Array.isArray(j)?j:j.entries;
    if(!Array.isArray(arr))throw new Error('this is not a Report Tracker backup');
    const ok=arr.filter(e=>e&&/^\d{4}-\d{2}-\d{2}$/.test(e.date)&&['A','B','C'].includes(e.range)&&Number.isInteger(e.count)&&e.count>0);
    if(!ok.length&&arr.length)throw new Error('no valid entries found');
    if(!confirm('Restore '+ok.length+' entries? This replaces the '+load().length+' entries currently saved in this browser.'))return;
    persist(ok.map((e,i)=>({id:i+1,date:e.date,range:e.range,count:e.count})));
    last='';draw(stateNow());$('msg').textContent='Restored '+ok.length+' entries.';
  }catch(e){$('msg').textContent='Could not restore: '+e.message}
};''' + h[b:]

# ---- poll cadence: local reads are cheap; no "cannot reach app" case ----
swap("const poll=async()=>{try{draw(await api('/api/state'));banner('')}catch(e){banner(e.message)}};",
     "const poll=async()=>{try{draw(await api('/api/state'))}catch(e){banner(e.message)}};")
swap("poll();setInterval(poll,3000);ink();",
     """poll();setInterval(poll,3000);ink();
/* ---- installable web app (works offline) ---- */
if('serviceWorker' in navigator&&location.protocol.startsWith('http'))addEventListener('load',()=>navigator.serviceWorker.register('sw.js').catch(()=>{}));
let ip=null;addEventListener('beforeinstallprompt',e=>{e.preventDefault();ip=e;$('installBtn').style.display=''});
$('installBtn').onclick=async()=>{if(!ip)return;ip.prompt();await ip.userChoice;ip=null;$('installBtn').style.display='none'};""")

out = root / "docs"
out.mkdir(exist_ok=True)
(out / "index.html").write_text(h, encoding="utf-8")
(out / "logo.svg").write_text((root / "logo.svg").read_text())
(out / ".nojekyll").write_text("")
(out / "manifest.webmanifest").write_text('''{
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
(out / "sw.js").write_text('''// Report Tracker service worker: network first, falls back to the cache when offline.
const C = "rt-%s";
self.addEventListener("install", e => {
  e.waitUntil(caches.open(C).then(c => c.addAll(["./", "index.html", "logo.svg", "manifest.webmanifest", "icon-192.png", "icon-512.png"])).then(() => self.skipWaiting()));
});
self.addEventListener("activate", e => {
  e.waitUntil(caches.keys().then(k => Promise.all(k.filter(x => x !== C).map(x => caches.delete(x)))).then(() => clients.claim()));
});
self.addEventListener("fetch", e => {
  if (e.request.method !== "GET") return;
  e.respondWith(fetch(e.request).then(r => {
    const copy = r.clone();
    caches.open(C).then(c => c.put(e.request, copy));
    return r;
  }).catch(() => caches.match(e.request).then(m => m || caches.match("index.html"))));
});
''' % ver)
print("web build ok:", ver, len(h), "bytes")
