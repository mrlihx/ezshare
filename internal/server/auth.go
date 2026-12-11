package server

import (
	"crypto/subtle"
	"html/template"
	"net/http"
	"strings"
)

const cookieName = "fs_auth"

func (s *server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pin := s.currentPin()
		if pin == "" {
			next.ServeHTTP(w, r)
			return
		}

		if t := r.URL.Query().Get("t"); t != "" {
			if !matchPin(pin, t) {
				s.deny(w, r, "口令错误")
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     cookieName,
				Value:    pin,
				Path:     "/",
				MaxAge:   30 * 24 * 3600,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			// 把口令从地址栏抹掉，避免截图/分享时泄露
			q := r.URL.Query()
			q.Del("t")
			r.URL.RawQuery = q.Encode()
			target := r.URL.RequestURI()
			if target == "" {
				target = "/"
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		if c, err := r.Cookie(cookieName); err == nil && matchPin(pin, c.Value) {
			next.ServeHTTP(w, r)
			return
		}

		s.deny(w, r, "")
	})
}

func matchPin(pin, v string) bool {
	return subtle.ConstantTimeCompare([]byte(v), []byte(pin)) == 1
}

func (s *server) deny(w http.ResponseWriter, r *http.Request, msg string) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, http.StatusUnauthorized, "需要访问口令，刷新页面重新输入")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = loginTmpl.Execute(w, map[string]string{
		"Action": r.URL.Path,
		"Error":  msg,
	})
}

var loginTmpl = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="zh-CN"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>需要口令 · 文件互传</title>
<style>
  :root{color-scheme:light dark}
  *{box-sizing:border-box}
  body{margin:0;min-height:100dvh;display:flex;align-items:center;justify-content:center;
       font:16px/1.5 -apple-system,BlinkMacSystemFont,"PingFang SC","Helvetica Neue",sans-serif;
       background:#f5f5f7;color:#1d1d1f;padding:24px}
  @media (prefers-color-scheme:dark){body{background:#111113;color:#f5f5f7}}
  form{width:100%;max-width:320px;text-align:center}
  h1{font-size:17px;font-weight:600;margin:0 0 4px}
  p{margin:0 0 24px;font-size:13px;opacity:.6}
  input{width:100%;padding:14px 16px;font-size:20px;letter-spacing:.3em;text-align:center;
        border-radius:12px;border:1px solid rgba(128,128,128,.35);background:transparent;color:inherit}
  input:focus{outline:none;border-color:#0a84ff}
  button{margin-top:12px;width:100%;padding:14px;font-size:15px;font-weight:500;border:0;
         border-radius:12px;background:#0a84ff;color:#fff}
  .err{margin-top:12px;font-size:13px;color:#e5484d;min-height:18px}
</style></head>
<body>
<form method="get" action="{{.Action}}">
  <h1>文件互传</h1>
  <p>输入电脑终端里显示的访问口令</p>
  <input name="t" inputmode="numeric" autocomplete="one-time-code" autofocus maxlength="12" placeholder="······">
  <button type="submit">进入</button>
  <div class="err">{{.Error}}</div>
</form>
</body></html>`))
