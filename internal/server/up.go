package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type savedFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// handleUpload 逐 part 流式落盘，大文件不占内存。
func (s *server) handleUpload(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveExisting(r.URL.Query().Get("path"))
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		writeErr(w, 400, "目标不是目录")
		return
	}

	mr, err := r.MultipartReader()
	if err != nil {
		writeErr(w, 400, "不是 multipart 请求")
		return
	}

	// 已存在的名字要避开，重名自动加 (n)
	used := map[string]bool{}
	if des, derr := os.ReadDir(dir); derr == nil {
		for _, de := range des {
			used[de.Name()] = true
		}
	}
	saved := make([]savedFile, 0, 4)
	buf := make([]byte, 1<<20)

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeErr(w, 400, "读取上传流失败: "+err.Error())
			return
		}
		name := sanitizeName(part.FileName())
		if name == "" {
			_ = part.Close()
			continue
		}

		dst, f, err := createUnique(dir, name, used)
		if err != nil {
			_ = part.Close()
			writeErr(w, 500, "创建文件失败: "+err.Error())
			return
		}
		n, copyErr := io.CopyBuffer(f, part, buf)
		closeErr := f.Close()
		_ = part.Close()

		if copyErr != nil || closeErr != nil {
			_ = os.Remove(dst)
			writeErr(w, 500, "写入失败: "+firstErr(copyErr, closeErr).Error())
			return
		}
		// 空文件也保留；0 字节多半是用户误触，但宁可留下也不丢数据
		saved = append(saved, savedFile{Name: filepath.Base(dst), Size: n})
	}

	s.hub.broadcast("files")
	writeJSON(w, 200, map[string]any{"files": saved})
}

func createUnique(dir, name string, used map[string]bool) (string, *os.File, error) {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 0; i < 500; i++ {
		candidate := name
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", stem, i, ext)
		}
		if used[candidate] {
			continue
		}
		full := filepath.Join(dir, candidate)
		f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			used[candidate] = true
			return full, f, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", nil, err
		}
	}
	return "", nil, errors.New("同名文件过多")
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return errors.New("未知错误")
}
