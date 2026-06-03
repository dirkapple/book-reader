package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

var (
	port    = flag.Int("port", 7891, "listen port")
	dirFlag = flag.String("dir", "", "working dir; default = executable dir")
	rootDir string
)

func main() {
	flag.Parse()

	if *dirFlag != "" {
		rootDir = *dirFlag
	} else {
		exe, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		rootDir = filepath.Dir(exe)
	}
	booksDir := filepath.Join(rootDir, "books")
	_ = os.MkdirAll(booksDir, 0o755)

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"ok":      true,
			"rootDir": rootDir,
			"version": "1",
		})
	})

	mux.HandleFunc("/api/list", func(w http.ResponseWriter, r *http.Request) {
		entries, err := os.ReadDir(booksDir)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		var files []map[string]any
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if !strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
				continue
			}
			info, _ := e.Info()
			files = append(files, map[string]any{
				"name": e.Name(),
				"size": info.Size(),
			})
		}
		sort.Slice(files, func(i, j int) bool {
			return files[i]["name"].(string) < files[j]["name"].(string)
		})
		writeJSON(w, map[string]any{"books": files, "dirName": filepath.Base(booksDir)})
	})

	mux.HandleFunc("/api/file/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/api/file/")
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			writeErr(w, 400, "bad name")
			return
		}
		path := filepath.Join(booksDir, name)
		raw, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				writeErr(w, 404, "not found")
				return
			}
			writeErr(w, 500, err.Error())
			return
		}
		text, encoding, suspicious := decodeText(raw)
		writeJSON(w, map[string]any{
			"text":       text,
			"encoding":   encoding,
			"suspicious": suspicious,
		})
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(rootDir, "reader.json")
		switch r.Method {
		case http.MethodGet:
			b, err := os.ReadFile(path)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{}`))
					return
				}
				writeErr(w, 500, err.Error())
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(b)
		case http.MethodPost, http.MethodPut:
			data, err := io.ReadAll(r.Body)
			if err != nil {
				writeErr(w, 400, err.Error())
				return
			}
			// 验证是合法 JSON
			var v any
			if err := json.Unmarshal(data, &v); err != nil {
				writeErr(w, 400, "invalid JSON: "+err.Error())
				return
			}
			tmp := path + ".tmp"
			if err := os.WriteFile(tmp, data, 0o644); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			if err := os.Rename(tmp, path); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			writeJSON(w, map[string]any{"ok": true})
		default:
			writeErr(w, 405, "method not allowed")
		}
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true})
		go func() {
			time.Sleep(200 * time.Millisecond)
			os.Exit(0)
		}()
	})

	// 静态文件：reader.html 直接 serve
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/reader.html"
		}
		full := filepath.Join(rootDir, filepath.Clean(path))
		if !strings.HasPrefix(full, rootDir) {
			http.Error(w, "forbidden", 403)
			return
		}
		http.ServeFile(w, r, full)
	})

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("port %d already in use; another instance running?\n", *port)
	}
	log.Printf("reader-server listening at http://%s/  rootDir=%s\n", addr, rootDir)
	log.Printf("open http://%s/  to read.\n", addr)
	_ = srv.Serve(ln)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

// decodeText: try UTF-8 first, fall back to GBK if too many replacement chars.
func decodeText(raw []byte) (string, string, bool) {
	// 先按 UTF-8 解码（带替换字符）
	s := strings.ToValidUTF8(string(raw), "�")
	utf8Replace := strings.Count(s, "�")
	utf8Chars := utf8RuneCount(s)
	if utf8Chars > 0 && float64(utf8Replace)/float64(utf8Chars) < 0.01 {
		return s, "utf-8", false
	}
	// 回退 GBK
	dec := simplifiedchinese.GBK.NewDecoder()
	out, _, err := transform.Bytes(dec, raw)
	if err != nil {
		return s, "utf-8", true
	}
	gbkText := string(out)
	gbkReplace := strings.Count(gbkText, "�")
	gbkChars := utf8RuneCount(gbkText)
	if gbkChars > 0 && float64(gbkReplace)/float64(gbkChars) < 0.01 {
		return gbkText, "gbk", false
	}
	return gbkText, "gbk", true
}

func utf8RuneCount(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
