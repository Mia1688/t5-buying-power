package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

const addr = "127.0.0.1:18765"

//go:embed VERSION
var versionRaw string

var version = strings.TrimSpace(versionRaw)

var mu sync.Mutex

func dataPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "t5data.json"
	}
	return filepath.Join(filepath.Dir(exe), "t5data.json")
}

func main() {
	setupConsole()
	url := "http://" + addr + "/"

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// 程式已經在執行，直接開瀏覽器
		openBrowser(url)
		return
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		// 只接受本機頁面的請求
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+addr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		p := dataPath()
		switch r.Method {
		case http.MethodGet:
			b, err := os.ReadFile(p)
			if err != nil {
				b = []byte(`{}`)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
		case http.MethodPut:
			b, err := io.ReadAll(io.LimitReader(r.Body, 50<<20))
			if err != nil || !json.Valid(b) {
				http.Error(w, "bad data", http.StatusBadRequest)
				return
			}
			if old, err := os.ReadFile(p); err == nil && !bytes.Equal(old, b) {
				_ = os.WriteFile(p+".bak", old, 0644)
				dailyBackup(old)
			}
			tmp := p + ".tmp"
			if err := os.WriteFile(tmp, b, 0644); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			if err := os.Rename(tmp, p); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("T5 當日可買進金額 v" + version + " 已啟動")
	fmt.Println("網址：", url)
	fmt.Println("資料檔：", dataPath())
	fmt.Println("使用期間請保持這個視窗開著；關閉視窗即結束程式。")
	go func() { time.Sleep(300 * time.Millisecond); openBrowser(url) }()
	_ = http.Serve(ln, nil)
}

// 每天第一次存檔前，把前一份資料留在 t5-backups 資料夾（保留 60 天）
func dailyBackup(old []byte) {
	dir := filepath.Join(filepath.Dir(dataPath()), "t5-backups")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	f := filepath.Join(dir, "t5data-"+time.Now().Format("2006-01-02")+".json")
	if _, err := os.Stat(f); err == nil {
		return
	}
	_ = os.WriteFile(f, old, 0644)
	files, _ := filepath.Glob(filepath.Join(dir, "t5data-*.json"))
	sort.Strings(files)
	for len(files) > 60 {
		_ = os.Remove(files[0])
		files = files[1:]
	}
}
