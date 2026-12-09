// Report Tracker (c) 2026 UB Labs - created by Usama Bhatti.
// A tiny Windows app to log how many users/reports are done
// per day for A, B and C Range. Standard library only (no dependencies).
//
// It runs a local web server on 127.0.0.1 and opens the UI in an Edge/Chrome
// app window. Data is stored in tracker_data.json next to the executable and
// can be exported to Excel (Date | Users Tracked | Range).
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

//go:embed index.html
var indexHTML []byte

//go:embed logo.svg
var logoSVG []byte

//go:embed config.js
var configJS []byte

// Version of the app (shown in the UI).
var Version = "v1.10.0" // overridden at build time via -ldflags "-X main.Version=..."

// Entry is one row, same as one row of the Excel sheet.
type Entry struct {
	ID    int64  `json:"id"`
	Date  string `json:"date"`  // YYYY-MM-DD
	Range string `json:"range"` // "A", "B" or "C"
	Count int    `json:"count"` // users tracked / reports done
}

const basePort = 8765 // first port to try; later ones are used if an old/other instance holds it

var (
	mu       sync.Mutex
	entries  []Entry
	dataPath string
	xlsxPath string
	lastPing = time.Now()
	byeAt    time.Time
	pinged   bool
)

func today() string { return time.Now().Format("2006-01-02") }

// load reads the data file. A damaged file is backed up (never overwritten silently).
// IDs must stay small: the browser (JavaScript) cannot represent integers above 2^53.
func load() {
	b, err := os.ReadFile(dataPath)
	if err != nil {
		return
	}
	if err := json.Unmarshal(b, &entries); err != nil {
		os.WriteFile(dataPath+".damaged-"+time.Now().Format("20060102-150405"), b, 0644)
		entries = nil
		return
	}
	seen := map[int64]bool{}
	fix := false
	for _, e := range entries {
		if e.ID <= 0 || e.ID > 1<<50 || seen[e.ID] {
			fix = true
		}
		seen[e.ID] = true
	}
	if fix { // v1.0 used nanosecond timestamps as IDs -> renumber
		for i := range entries {
			entries[i].ID = int64(i + 1)
		}
		save()
	}
}

func nextID() int64 {
	var m int64
	for _, e := range entries {
		if e.ID > m {
			m = e.ID
		}
	}
	return m + 1
}

// save writes atomically (temp file + rename) and reports failures.
func save() error {
	b, err := json.MarshalIndent(entries, "", " ")
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(dataPath), 0755)
	tmp := dataPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, dataPath)
}

func sortedEntries() []Entry {
	c := append([]Entry{}, entries...)
	sort.SliceStable(c, func(i, j int) bool {
		if c[i].Date != c[j].Date {
			return c[i].Date < c[j].Date
		}
		return c[i].ID < c[j].ID
	})
	return c
}

func state() map[string]any {
	counts := map[string]int{"A": 0, "B": 0, "C": 0} // today
	totals := map[string]int{"A": 0, "B": 0, "C": 0} // all time
	for _, e := range entries {
		totals[e.Range] += e.Count
		if e.Date == today() {
			counts[e.Range] += e.Count
		}
	}
	h := sortedEntries()
	for i, j := 0, len(h)-1; i < j; i, j = i+1, j-1 {
		h[i], h[j] = h[j], h[i] // newest first
	}
	if h == nil {
		h = []Entry{}
	}
	return map[string]any{"today": today(), "counts": counts, "totals": totals, "history": h, "version": Version}
}

// ---------- minimal .xlsx writer (no external library) ----------

func esc(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func buildXLSX() ([]byte, error) {
	var sh bytes.Buffer
	sh.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols><col min="1" max="1" width="12" customWidth="1"/><col min="2" max="2" width="20" customWidth="1"/><col min="3" max="3" width="12" customWidth="1"/></cols><sheetData>`)
	sh.WriteString(`<row r="1"><c r="A1" t="inlineStr" s="1"><is><t>Date</t></is></c><c r="B1" t="inlineStr" s="1"><is><t>Users Tracked</t></is></c><c r="C1" t="inlineStr" s="1"><is><t>Range</t></is></c></row>`)
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	for i, e := range sortedEntries() {
		r := i + 2
		t, _ := time.Parse("2006-01-02", e.Date)
		serial := int(t.Sub(base).Hours() / 24)
		fmt.Fprintf(&sh, `<row r="%d"><c r="A%d" s="2"><v>%d</v></c><c r="B%d" t="inlineStr"><is><t>%s</t></is></c><c r="C%d" t="inlineStr"><is><t>%s Range</t></is></c></row>`,
			r, r, serial, r, esc(fmt.Sprintf("%02d Users Tracked", e.Count)), r, esc(e.Range))
	}
	sh.WriteString(`</sheetData></worksheet>`)

	files := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`,
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`,
		"xl/styles.xml":              `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="14"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/><xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml":   sh.String(),
	}
	order := []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml"}

	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, n := range order {
		w, err := z.Create(n)
		if err != nil {
			return nil, err
		}
		w.Write([]byte(files[n]))
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// ---------- window ----------

func openUI(url string) {
	if runtime.GOOS == "windows" {
		for _, p := range []string{
			os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("ProgramFiles(x86)") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("LocalAppData") + `\Google\Chrome\Application\chrome.exe`,
		} {
			if _, err := os.Stat(p); err == nil {
				if exec.Command(p, "--app="+url, "--window-size=900,760").Start() == nil {
					return
				}
			}
		}
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return
	}
	exec.Command("xdg-open", url).Start()
}

// runningSameVersion reports whether a Report Tracker of this exact version answers on addr.
func runningSameVersion(addr string) bool {
	c := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := c.Get("http://" + addr + "/api/version")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var v struct {
		Version string `json:"version"`
		App     string `json:"app"`
	}
	json.NewDecoder(resp.Body).Decode(&v)
	return v.App == "report-tracker" && v.Version == Version
}

func main() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	// Data lives in the user profile so it survives updates/uninstall of the app:
	//   %AppData%\UB Labs\Report Tracker\tracker_data.json
	// Excel exports go to Documents\Report Tracker\.
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = dir
	}
	dataDir := filepath.Join(cfg, "UB Labs", "Report Tracker")
	os.MkdirAll(dataDir, 0755)
	dataPath = filepath.Join(dataDir, "tracker_data.json")
	docs := dir
	if home, err := os.UserHomeDir(); err == nil {
		docs = filepath.Join(home, "Documents", "Report Tracker")
	}
	xlsxPath = filepath.Join(docs, "Tracking_User_Report.xlsx")
	// Pick up data saved next to the exe by earlier portable builds.
	if _, err := os.Stat(dataPath); err != nil {
		if old, err := os.ReadFile(filepath.Join(dir, "tracker_data.json")); err == nil {
			os.WriteFile(dataPath, old, 0644)
		}
	}

	// Single instance: if this same version is already running, just show its window.
	// If the port is held by something else (e.g. a stale older version), use the next port.
	var ln net.Listener
	var url string
	for port := basePort; port < basePort+10; port++ {
		a := fmt.Sprintf("127.0.0.1:%d", port)
		l, err := net.Listen("tcp", a)
		if err == nil {
			ln, url = l, "http://"+a
			break
		}
		if runningSameVersion(a) {
			openUI("http://" + a)
			return
		}
	}
	if ln == nil {
		return
	}
	load()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})

	http.HandleFunc("/logo.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write(logoSVG)
	})

	// Online-database settings (url + public key); see config.js / SETUP-BACKEND.md.
	http.HandleFunc("/config.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(configJS)
	})

	// The window pings this while it is open so the app can quit when the window closes.
	http.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastPing, pinged = time.Now(), true
		mu.Unlock()
		w.Write([]byte("{}"))
	})

	http.HandleFunc("/api/version", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"app": "report-tracker", "version": Version})
	})

	// The page sends this when its window closes (see index.html). A reload pings again right away.
	http.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		byeAt = time.Now()
		mu.Unlock()
	})

	http.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(checkUpdate(r.URL.Query().Get("force") == "1"))
	})
	http.HandleFunc("/api/update-install", func(w http.ResponseWriter, r *http.Request) {
		info, err := installUpdate()
		if err != nil {
			_ = info
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"ok": "1"})
		// The setup program replaces our exe, so step aside once the reply is out.
		go func() { time.Sleep(1500 * time.Millisecond); os.Exit(0) }()
	})

	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		lastPing, pinged = time.Now(), true
		json.NewEncoder(w).Encode(state())
	})

	// Add a row: {"date":"2026-12-05","range":"A","count":12}
	http.HandleFunc("/api/add", func(w http.ResponseWriter, r *http.Request) {
		var req Entry
		json.NewDecoder(r.Body).Decode(&req)
		if _, err := time.Parse("2006-01-02", req.Date); err != nil {
			http.Error(w, "Invalid date", 400)
			return
		}
		if req.Range != "A" && req.Range != "B" && req.Range != "C" {
			http.Error(w, "Pick A, B or C range", 400)
			return
		}
		if req.Count < 1 || req.Count > 100000 {
			http.Error(w, "Enter a number of users (1 or more)", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		req.ID = nextID()
		entries = append(entries, req)
		if err := save(); err != nil {
			entries = entries[:len(entries)-1]
			http.Error(w, "Could not save your data: "+err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(state())
	})

	// Delete a row: {"id":123}
	http.HandleFunc("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		defer mu.Unlock()
		var kept []Entry
		found := false
		for _, e := range entries {
			if e.ID == req.ID {
				found = true
				continue
			}
			kept = append(kept, e)
		}
		if !found {
			http.Error(w, "That entry no longer exists", 404)
			return
		}
		old := entries
		entries = kept
		if err := save(); err != nil {
			entries = old
			http.Error(w, "Could not save your data: "+err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(state())
	})

	http.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		b, err := buildXLSX()
		if err == nil {
			os.MkdirAll(filepath.Dir(xlsxPath), 0755)
			err = os.WriteFile(xlsxPath, b, 0644)
		}
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "Could not save (is the Excel file open?): " + err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"path": xlsxPath})
	})

	// Quit when the window closes. A hidden/minimized window may throttle its timers,
	// so only a clear "bye" (window closed) ends the app quickly; otherwise wait 10 minutes.
	go func() {
		for range time.Tick(2 * time.Second) {
			mu.Lock()
			closed := !byeAt.IsZero() && time.Since(byeAt) > 8*time.Second && lastPing.Before(byeAt)
			idle := pinged && time.Since(lastPing) > 10*time.Minute
			mu.Unlock()
			if closed || idle {
				os.Exit(0)
			}
		}
	}()
	go func() { time.Sleep(300 * time.Millisecond); openUI(url) }()
	http.Serve(ln, nil)
}
