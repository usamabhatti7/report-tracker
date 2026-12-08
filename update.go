package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Where releases are published. The app asks GitHub for the latest release on startup.
const (
	repoOwner = "usamabhatti7"
	repoName  = "report-tracker"
)

type UpdateInfo struct {
	Current      string `json:"current"`
	Latest       string `json:"latest"`
	Available    bool   `json:"available"`
	HasInstaller bool   `json:"hasInstaller"`
	NotesURL     string `json:"url"`
	Error        string `json:"error"`
	Checked      bool   `json:"checked"`

	assetURL string
}

var (
	updMu   sync.Mutex
	updLast UpdateInfo
	updAt   time.Time
)

func releaseAPI() string {
	if u := os.Getenv("RT_UPDATE_URL"); u != "" { // testing only
		return u
	}
	return fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", repoOwner, repoName)
}

// newer reports whether version a (like "v1.10.0") is higher than b.
func newer(a, b string) bool {
	pa, pb := strings.Split(strings.TrimPrefix(a, "v"), "."), strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// checkUpdate asks GitHub for the latest release. Results are cached for 6 hours unless force is set.
func checkUpdate(force bool) UpdateInfo {
	updMu.Lock()
	defer updMu.Unlock()
	if !force && updLast.Checked && time.Since(updAt) < 6*time.Hour && updLast.Error == "" {
		return updLast
	}
	info := UpdateInfo{Current: Version}
	c := http.Client{Timeout: 8 * time.Second}
	req, _ := http.NewRequest("GET", releaseAPI(), nil)
	req.Header.Set("User-Agent", "ReportTracker/"+Version)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := c.Do(req)
	if err != nil {
		info.Error = "Could not reach GitHub (are you online?)"
		updLast, updAt = info, time.Now()
		return info
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 404: // nothing published yet = nothing newer
		info.Checked, info.Latest = true, Version
	case resp.StatusCode != 200:
		info.Error = fmt.Sprintf("GitHub answered %d", resp.StatusCode)
	default:
		var rel struct {
			Tag    string `json:"tag_name"`
			URL    string `json:"html_url"`
			Assets []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		if json.NewDecoder(resp.Body).Decode(&rel) != nil || rel.Tag == "" {
			info.Error = "Unexpected answer from GitHub"
			break
		}
		info.Checked, info.Latest, info.NotesURL = true, rel.Tag, rel.URL
		info.Available = newer(rel.Tag, Version)
		for _, a := range rel.Assets {
			if strings.HasPrefix(a.Name, "ReportTracker-Setup-") && strings.HasSuffix(a.Name, ".exe") {
				info.HasInstaller, info.assetURL = true, a.URL
			}
		}
	}
	updLast, updAt = info, time.Now()
	return info
}

// installUpdate downloads the setup program of the latest release and starts it.
func installUpdate() (UpdateInfo, error) {
	info := checkUpdate(false)
	if !info.Available {
		return info, fmt.Errorf("You already have the latest version")
	}
	if !info.HasInstaller {
		return info, fmt.Errorf("This release has no installer attached - open the download page instead")
	}
	// Only ever download from this project's own GitHub releases.
	if os.Getenv("RT_UPDATE_URL") == "" &&
		!strings.HasPrefix(info.assetURL, fmt.Sprintf("https://github.com/%s/%s/releases/download/", repoOwner, repoName)) {
		return info, fmt.Errorf("Refusing to download from an unexpected address")
	}
	c := http.Client{Timeout: 3 * time.Minute}
	resp, err := c.Get(info.assetURL)
	if err != nil {
		return info, fmt.Errorf("Download failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return info, fmt.Errorf("Download failed (HTTP %d)", resp.StatusCode)
	}
	dst := filepath.Join(os.TempDir(), "ReportTracker-Setup-"+info.Latest+".exe")
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return info, err
	}
	n, err := io.Copy(f, resp.Body)
	f.Close()
	if err != nil || n < 1<<20 && os.Getenv("RT_UPDATE_URL") == "" {
		os.Remove(dst)
		return info, fmt.Errorf("Download incomplete, please try again")
	}
	args := []string{"--update"}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "Uninstall.exe")); err == nil { // installed copy: update in place
			args = append(args, "--dir", dir)
		}
	}
	if err := exec.Command(dst, args...).Start(); err != nil {
		return info, fmt.Errorf("Could not start the installer: %v", err)
	}
	return info, nil
}
