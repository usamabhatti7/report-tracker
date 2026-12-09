// Report Tracker Setup - (c) 2026 UB Labs, created by Usama Bhatti.
//
// A small installer/uninstaller for Report Tracker. It embeds ReportTracker.exe,
// shows a setup wizard (same local-web-UI approach as the app itself) and:
//   - copies the app to a per-user folder (no admin rights needed)
//   - creates Start Menu / Desktop shortcuts
//   - registers an entry in Windows Settings > Apps so it can be uninstalled
//
// Running the installed Uninstall.exe (or `Setup.exe --uninstall`) removes it again.
// Standard library only.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed payload/ReportTracker.exe
var appExe []byte

//go:embed payload/logo.svg
var logoSVG []byte

//go:embed payload/icon.ico
var iconICO []byte

//go:embed ui.html
var uiHTML []byte

var version = "v1.10.0" // overridden at build time via -ldflags "-X main.version=..."

const (
	appName   = "Report Tracker"
	company   = "UB Labs"
	author    = "Usama Bhatti"
	regKey    = `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\ReportTracker`
	exeName   = "ReportTracker.exe"
	uninstall = "Uninstall.exe"
)

var (
	mu         sync.Mutex
	lastPing   = time.Now()
	pinged     bool
	uninstMode bool
	updateMode bool
	argDir     string
)

func isWin() bool { return runtime.GOOS == "windows" }

func run(name string, args ...string) error {
	c := exec.Command(name, args...)
	hide(c)
	return c.Run()
}

func defaultDir() string {
	if argDir != "" {
		return argDir
	}
	if d := os.Getenv("RT_INSTALL_DIR"); d != "" { // used for testing
		return d
	}
	if la := os.Getenv("LocalAppData"); la != "" {
		return filepath.Join(la, "Programs", company, appName)
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "ReportTracker-test")
}

func dataDir() string {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cfg, company, appName)
}

func killApp() {
	if isWin() {
		run("taskkill", "/IM", exeName, "/F")
		time.Sleep(600 * time.Millisecond)
	}
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// ---------- install ----------

func install(dir string, desktop, startMenu bool) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("please enter a full folder path, e.g. C:\\Users\\you\\Apps\\Report Tracker")
	}
	dir = filepath.Clean(dir)
	killApp()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create folder: %v", err)
	}
	var err error
	for i := 0; i < 5; i++ { // retry in case the old exe is still closing
		if err = os.WriteFile(filepath.Join(dir, exeName), appExe, 0755); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		return fmt.Errorf("cannot write app files (is Report Tracker still running?): %v", err)
	}
	os.WriteFile(filepath.Join(dir, "icon.ico"), iconICO, 0644)

	self, _ := os.Executable()
	target := filepath.Join(dir, uninstall)
	if !strings.EqualFold(self, target) {
		if err := copyFile(self, target); err != nil {
			return fmt.Errorf("cannot write uninstaller: %v", err)
		}
	}

	if isWin() {
		exe := filepath.Join(dir, exeName)
		ico := filepath.Join(dir, "icon.ico")
		var ps strings.Builder
		ps.WriteString(`$w=New-Object -ComObject WScript.Shell;`)
		mk := func(folderExpr, lnk string) {
			fmt.Fprintf(&ps, `$f=%s;New-Item -ItemType Directory -Force -Path $f|Out-Null;$s=$w.CreateShortcut((Join-Path $f %s));$s.TargetPath=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;$s.Description=%s;$s.Save();`,
				folderExpr, psQuote(lnk), psQuote(exe), psQuote(dir), psQuote(ico), psQuote(appName+" by "+company))
		}
		if startMenu {
			mk(`(Join-Path ([Environment]::GetFolderPath('Programs')) `+psQuote(company)+`)`, appName+".lnk")
		}
		if desktop {
			mk(`[Environment]::GetFolderPath('Desktop')`, appName+".lnk")
		}
		if startMenu || desktop {
			if err := run("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", ps.String()); err != nil {
				return fmt.Errorf("could not create shortcuts: %v", err)
			}
		}
		reg := func(args ...string) { run("reg", append([]string{"add", regKey, "/f"}, args...)...) }
		reg("/v", "DisplayName", "/d", appName)
		reg("/v", "DisplayVersion", "/d", strings.TrimPrefix(version, "v"))
		reg("/v", "Publisher", "/d", company)
		reg("/v", "InstallLocation", "/d", dir)
		reg("/v", "DisplayIcon", "/d", filepath.Join(dir, "icon.ico"))
		reg("/v", "UninstallString", "/d", `"`+target+`" --uninstall`)
		reg("/v", "NoModify", "/t", "REG_DWORD", "/d", "1")
		reg("/v", "NoRepair", "/t", "REG_DWORD", "/d", "1")
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// ---------- uninstall ----------

func doUninstall(removeData bool) error {
	self, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(self), uninstall) {
		return fmt.Errorf("run Uninstall.exe from the installed folder")
	}
	dir := filepath.Dir(self)
	killApp()
	if isWin() {
		ps := `$p=[Environment]::GetFolderPath('Programs');$d=[Environment]::GetFolderPath('Desktop');` +
			`Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $d ` + psQuote(appName+".lnk") + `);` +
			`$g=Join-Path $p ` + psQuote(company) + `;Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $g ` + psQuote(appName+".lnk") + `);` +
			`if((Test-Path $g) -and -not (Get-ChildItem $g)){Remove-Item -Force $g}`
		run("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", ps)
		run("reg", "delete", regKey, "/f")
	}
	if removeData {
		if d := dataDir(); d != "" {
			os.RemoveAll(d)
			os.Remove(filepath.Dir(d))
		}
	}
	// remove everything we installed except this running Uninstall.exe
	for _, n := range []string{exeName, "icon.ico"} {
		os.Remove(filepath.Join(dir, n))
	}
	// Uninstall.exe is in use, so delete the folder just after this process exits.
	if isWin() {
		c := exec.Command("cmd", "/c", fmt.Sprintf(`ping 127.0.0.1 -n 3 >nul & del /f /q "%s" & rmdir "%s" & rmdir "%s"`, self, dir, filepath.Dir(dir)))
		hide(c)
		c.Start()
	} else {
		os.Remove(self)
		os.Remove(dir)
	}
	return nil
}

// ---------- window ----------

func openUI(url string) {
	if isWin() {
		for _, p := range []string{
			os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("ProgramFiles(x86)") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("LocalAppData") + `\Google\Chrome\Application\chrome.exe`,
		} {
			if _, err := os.Stat(p); err == nil {
				// separate profile so the setup window never reuses a normal browser window
				prof := filepath.Join(os.TempDir(), "ub-labs-setup-profile")
				if exec.Command(p, "--app="+url, "--window-size=660,560", "--user-data-dir="+prof, "--no-first-run").Start() == nil {
					return
				}
			}
		}
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return
	}
	if os.Getenv("RT_NO_BROWSER") == "" {
		exec.Command("xdg-open", url).Start()
	}
}

func main() {
	for n := 1; n < len(os.Args); n++ {
		switch os.Args[n] {
		case "--uninstall":
			uninstMode = true
		case "--update":
			updateMode = true
		case "--dir":
			if n+1 < len(os.Args) {
				argDir = os.Args[n+1]
				n++
			}
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	url := "http://" + ln.Addr().String()
	if p := os.Getenv("RT_PORT_FILE"); p != "" { // used for testing
		os.WriteFile(p, []byte(url), 0644)
	}

	reply := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	fail := func(w http.ResponseWriter, err error) { reply(w, map[string]string{"error": err.Error()}) }

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	http.HandleFunc("/logo.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write(logoSVG)
	})
	http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastPing, pinged = time.Now(), true
		mu.Unlock()
		_, existing := os.Stat(filepath.Join(defaultDir(), exeName))
		reply(w, map[string]any{"version": version, "app": appName, "company": company, "author": author,
			"uninstall": uninstMode, "update": updateMode, "dir": defaultDir(), "existing": existing == nil, "windows": isWin()})
	})
	http.HandleFunc("/api/install", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir       string `json:"dir"`
			Desktop   bool   `json:"desktop"`
			StartMenu bool   `json:"startMenu"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := install(strings.TrimSpace(req.Dir), req.Desktop, req.StartMenu); err != nil {
			fail(w, err)
			return
		}
		reply(w, map[string]string{"ok": "1"})
	})
	http.HandleFunc("/api/uninstall", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RemoveData bool `json:"removeData"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := doUninstall(req.RemoveData); err != nil {
			fail(w, err)
			return
		}
		reply(w, map[string]string{"ok": "1"})
	})
	http.HandleFunc("/api/launch", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir string `json:"dir"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		exe := filepath.Join(filepath.Clean(req.Dir), exeName)
		if _, err := os.Stat(exe); err == nil {
			c := exec.Command(exe)
			c.Dir = filepath.Dir(exe)
			c.Start()
		}
		reply(w, map[string]string{"ok": "1"})
	})
	http.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]string{"ok": "1"})
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})

	// quit if the window is closed
	go func() {
		for range time.Tick(2 * time.Second) {
			mu.Lock()
			gone := pinged && time.Since(lastPing) > 15*time.Second
			mu.Unlock()
			if gone {
				os.Exit(0)
			}
		}
	}()
	go func() { time.Sleep(300 * time.Millisecond); openUI(url) }()
	http.Serve(ln, nil)
}
