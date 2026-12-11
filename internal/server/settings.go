package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// 设置只对“运行服务的这台电脑”开放：改目录、改口令都会影响整台机器的共享内容，
// 手机端不应有权限。这里是 API 层的硬限制，前端隐藏按钮只是配合。
func (s *server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	if !isLocalRequest(r) {
		writeErr(w, http.StatusForbidden, "只能在运行服务的那台电脑上修改设置")
		return
	}
	writeJSON(w, 200, map[string]any{
		"root": s.currentRoot(),
		"port": s.port,
		"pin":  s.currentPin(),
	})
}

// handleSetSettings 运行时改共享目录与访问口令，都立即生效并写进 state.json。
func (s *server) handleSetSettings(w http.ResponseWriter, r *http.Request) {
	if !isLocalRequest(r) {
		writeErr(w, http.StatusForbidden, "只能在运行服务的那台电脑上修改设置")
		return
	}

	var req struct {
		Root string  `json:"root"`
		Pin  *string `json:"pin"` // 指针：区分“没传”和“传了空串（取消口令）”
	}
	if !readJSON(w, r, &req) {
		return
	}

	if req.Pin != nil {
		pin := strings.TrimSpace(*req.Pin)
		if len(pin) > 128 {
			writeErr(w, 400, "口令最长 128 个字符")
			return
		}
		s.setPin(pin)
		s.store.setPin(pin)
		// 当前这次请求已经通过校验，顺手把本机浏览器的会话重新签一下
		if pin == "" {
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
		} else {
			http.SetCookie(w, &http.Cookie{
				Name:     cookieName,
				Value:    pin,
				Path:     "/",
				MaxAge:   30 * 24 * 3600,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
		}
	}

	dir := strings.TrimSpace(req.Root)
	if dir == "" {
		writeErr(w, 400, "目录不能为空")
		return
	}
	if strings.HasPrefix(dir, "~") {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		writeErr(w, 400, "路径不合法")
		return
	}

	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		writeErr(w, 400, "目录不存在，请先在电脑上创建")
		return
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		writeErr(w, 400, "无法解析该目录")
		return
	}
	if _, err := os.ReadDir(real); err != nil {
		writeErr(w, 400, "没有读取权限: "+err.Error())
		return
	}

	s.setRoot(real)
	s.store.setRoot(real)
	s.hub.broadcast("files")

	writeJSON(w, 200, map[string]any{"root": real, "pin": s.currentPin()})
}
