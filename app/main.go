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
		// 已經有一個在執行：同版本就直接開瀏覽器；不同版本就請舊的關掉，由新版接手
		ln = takeOver(url)
		if ln == nil {
			return
		}
	}

	http.HandleFunc("/api/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(version))
	})
	http.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		// 只接受本機新版程式的請求（瀏覽器網頁無法送出這個標頭）
		if r.Method != http.MethodPost || r.Header.Get("X-T5-Quit") != "1" || r.Header.Get("Origin") != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Write([]byte("bye"))
		go func() {
			mu.Lock() // 等正在寫入的資料寫完
			fmt.Println("新版已啟動，這個視窗會自動關閉")
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}()
	})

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

func takeOver(url string) net.Listener {
	c := &http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(url + "api/version")
	running := ""
	if err == nil {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 200 {
			running = strings.TrimSpace(string(b))
		}
	}
	if running == version {
		openBrowser(url)
		return nil
	}
	if running == "" {
		fmt.Println("偵測到舊版程式還在執行，請先關掉舊的黑色視窗，再重新打開這個程式。")
		fmt.Println("（這個視窗 15 秒後自動關閉）")
		time.Sleep(15 * time.Second)
		return nil
	}
	fmt.Println("正在關閉舊版 v" + running + "，改用 v" + version + " …")
	req, _ := http.NewRequest(http.MethodPost, url+"api/quit", nil)
	req.Header.Set("X-T5-Quit", "1")
	if r, err := c.Do(req); err == nil {
		r.Body.Close()
	}
	for i := 0; i < 30; i++ {
		time.Sleep(200 * time.Millisecond)
		if ln, err := net.Listen("tcp", addr); err == nil {
			return ln
		}
	}
	fmt.Println("舊版沒有關閉，請手動關掉舊的黑色視窗後再打開。")
	time.Sleep(10 * time.Second)
	return nil
}
