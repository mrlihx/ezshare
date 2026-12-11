package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var errBadPath = errors.New("路径不合法")

type entry struct {
	Name      string `json:"name"`
	IsDir     bool   `json:"isDir"`
	Size      int64  `json:"size"`
	ModTime   int64  `json:"modTime"`
	Downloads int    `json:"downloads"`
}

// resolve 把客户端传来的相对路径钉死在共享目录内。
func (s *server) resolve(p string) (string, error) {
	root := s.currentRoot()
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimPrefix(p, "/")
	full := filepath.Join(root, filepath.FromSlash(p))
	clean := filepath.Clean(full)
	if clean != root && !strings.HasPrefix(clean, root+string(os.PathSeparator)) {
		return "", errBadPath
	}
	return clean, nil
}

// resolveExisting 在 resolve 之上再解一次软链，防止软链跳出共享目录。
func (s *server) resolveExisting(p string) (string, error) {
	full, err := s.resolve(p)
	if err != nil {
		return "", err
	}
	root := s.currentRoot()

	// 共享目录里的软链：指向目录内正常放行；指向外面必须是登记过的引用
	if info, lerr := os.Lstat(full); lerr == nil && info.Mode()&os.ModeSymlink != 0 {
		target, terr := os.Readlink(full)
		if terr != nil {
			return "", terr
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(full), target)
		}
		target = filepath.Clean(target)
		if target == root || strings.HasPrefix(target, root+string(os.PathSeparator)) {
			return target, nil
		}
		return "", errBadPath
	}

	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", os.ErrNotExist
		}
		return "", err
	}
	if real != root && !strings.HasPrefix(real, root+string(os.PathSeparator)) {
		return "", errBadPath
	}
	return real, nil
}

func (s *server) handleList(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	full, err := s.resolveExisting(rel)
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	st, err := os.Stat(full)
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	if !st.IsDir() {
		writeErr(w, 400, "不是目录")
		return
	}

	des, err := os.ReadDir(full)
	if err != nil {
		writeErr(w, 500, "读取目录失败: "+err.Error())
		return
	}

	items := make([]entry, 0, len(des))
	for _, de := range des {
		if de.Name() == ".DS_Store" || de.Name() == ".localized" {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		child := joinURLPath(cleanURLPath(rel), de.Name())
		dl := 0
		if !de.IsDir() {
			dl = s.store.downloadCount(child)
		}
		items = append(items, entry{
			Name:      de.Name(),
			IsDir:     de.IsDir(),
			Size:      info.Size(),
			ModTime:   info.ModTime().UnixMilli(),
			Downloads: dl,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	writeJSON(w, 200, map[string]any{
		"path":    cleanURLPath(rel),
		"parent":  parentOf(cleanURLPath(rel)),
		"entries": items,
	})
}

type pathReq struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func (s *server) handleMkdir(w http.ResponseWriter, r *http.Request) {
	var req pathReq
	if !readJSON(w, r, &req) {
		return
	}
	if err := checkName(req.Name); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	dir, err := s.resolveExisting(req.Path)
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	if err := os.Mkdir(filepath.Join(dir, req.Name), 0o755); err != nil {
		writeErr(w, 400, "创建失败: "+err.Error())
		return
	}
	s.hub.broadcast("files")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *server) handleRename(w http.ResponseWriter, r *http.Request) {
	var req pathReq
	if !readJSON(w, r, &req) {
		return
	}
	if err := checkName(req.Name); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	src, err := s.resolve(req.Path)
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	if _, err := os.Lstat(src); err != nil {
		writeErr(w, 404, msgFor(err))
		return
	}
	if src == s.currentRoot() {
		writeErr(w, 400, "不能重命名共享目录本身")
		return
	}
	dst := filepath.Join(filepath.Dir(src), req.Name)
	if _, err := os.Lstat(dst); err == nil {
		writeErr(w, 400, "同名文件已存在")
		return
	}
	if err := os.Rename(src, dst); err != nil {
		writeErr(w, 400, "重命名失败: "+err.Error())
		return
	}
	s.hub.broadcast("files")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req pathReq
	if !readJSON(w, r, &req) {
		return
	}
	full, err := s.resolve(req.Path)
	if err != nil {
		writeErr(w, 400, msgFor(err))
		return
	}
	if _, err := os.Lstat(full); err != nil {
		writeErr(w, 404, msgFor(err))
		return
	}
	if full == s.currentRoot() {
		writeErr(w, 400, "不能删除共享目录本身")
		return
	}
	// 故意不用 RemoveAll：只允许删空目录，避免一键删光。
	if err := os.Remove(full); err != nil {
		if errors.Is(err, os.ErrPermission) || strings.Contains(err.Error(), "not empty") {
			writeErr(w, 400, "目录非空，请先删除里面的内容")
			return
		}
		writeErr(w, 400, "删除失败: "+err.Error())
		return
	}
	s.hub.broadcast("files")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func checkName(name string) error {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return errors.New("名称不能为空")
	case name == "." || name == "..":
		return errors.New("名称不合法")
	case strings.ContainsAny(name, `/\`):
		return errors.New("名称不能包含斜杠")
	case len(name) > 255:
		return errors.New("名称过长")
	}
	return nil
}

// sanitizeName 只保留基名，挡掉路径拼接与不可见字符。
func sanitizeName(raw string) string {
	name := filepath.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || name == "/" {
		return ""
	}
	if len(name) > 200 {
		ext := filepath.Ext(name)
		name = name[:200-len(ext)] + ext
	}
	return name
}

func cleanURLPath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.Trim(p, "/")
	if p == "" {
		return "/"
	}
	return "/" + strings.TrimPrefix(filepath.ToSlash(filepath.Clean(p)), "/")
}

func joinURLPath(dir, name string) string {
	if dir == "/" || dir == "" {
		return "/" + name
	}
	return dir + "/" + name
}

func parentOf(p string) string {
	if p == "/" || p == "" {
		return "/"
	}
	parent := filepath.ToSlash(filepath.Dir(strings.TrimSuffix(p, "/")))
	if parent == "." {
		return "/"
	}
	return parent
}

func msgFor(err error) string {
	switch {
	case errors.Is(err, errBadPath):
		return "路径越过共享目录"
	case errors.Is(err, os.ErrNotExist):
		return "文件不存在"
	}
	return err.Error()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		writeErr(w, 400, "请求格式错误")
		return false
	}
	return true
}
