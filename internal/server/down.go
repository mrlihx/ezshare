package server

import (
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// handleDownload 交给 ServeContent，自动获得 Range 断点续传、ETag 与 If-Modified-Since。
func (s *server) handleDownload(w http.ResponseWriter, r *http.Request) {
	full, err := s.resolveExisting(r.URL.Query().Get("path"))
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	st, err := os.Stat(full)
	if err != nil {
		writeErr(w, 404, msgFor(err))
		return
	}
	if st.IsDir() {
		writeErr(w, 400, "不支持直接下载目录，请打包后再传")
		return
	}

	f, err := os.Open(full)
	if err != nil {
		writeErr(w, 500, "打开文件失败: "+err.Error())
		return
	}
	defer f.Close()

	inline := r.URL.Query().Get("inline") == "1"
	w.Header().Set("Content-Disposition", contentDisposition(filepath.Base(full), inline))
	w.Header().Set("Content-Type", typeOf(full))
	w.Header().Set("X-Content-Type-Options", "nosniff")

	// 只有从头开始的请求才计一次，分片续传不重复累加
	rangeHeader := r.Header.Get("Range")
	preview := r.URL.Query().Get("inline") == "1"
	if !preview && (rangeHeader == "" || strings.HasPrefix(rangeHeader, "bytes=0-")) {
		go s.store.bumpDownload(cleanURLPath(r.URL.Query().Get("path")))
	}

	http.ServeContent(w, r, filepath.Base(full), st.ModTime(), f)
}

func typeOf(name string) string {
	if t := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); t != "" {
		return t
	}
	return "application/octet-stream"
}

// contentDisposition 同时给出 ASCII 回退名和 RFC 5987 的 UTF-8 名，中文文件名才能正确落地。
func contentDisposition(name string, inline bool) string {
	kind := "attachment"
	if inline {
		kind = "inline"
	}
	ascii := strings.Map(func(r rune) rune {
		if r < 32 || r > 126 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)

	escaped := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, kind, ascii, escaped)
}
