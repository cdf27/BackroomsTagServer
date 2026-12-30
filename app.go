package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	linkText = ""
	tun      *exec.Cmd
	lastPing = time.Now()
)

func say(s string) { mu.Lock(); linkText = s; mu.Unlock() }

// ссылку видит только хозяин
func linkH(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Host, "localhost") {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	lastPing = time.Now()
	w.Write([]byte(linkText))
}

// открывает окно игры без адресной строки; закрыли окно - выходим
func window(url string) {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			p := filepath.Join(root, rel)
			if _, err := os.Stat(p); root == "" || err != nil {
				continue
			}
			dir, _ := os.UserCacheDir()
			c := exec.Command(p, "--app="+url, "--user-data-dir="+filepath.Join(dir, "BackroomsTag"), "--start-maximized", "--no-first-run")
			if c.Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// Edge может сразу вернуть управление, поэтому смотрим не на процесс,
// а на сигналы из окна: нет их 3 минуты - выходим
func watch() {
	for range time.Tick(10 * time.Second) {
		mu.Lock()
		idle, t := time.Since(lastPing), tun
		mu.Unlock()
		if idle > 3*time.Minute {
			if t != nil && t.Process != nil {
				t.Process.Kill()
			}
			os.Exit(0)
		}
	}
}
