package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"ezshare/internal/assets"
	"ezshare/internal/open"
	"ezshare/internal/tray"

	qrcode "github.com/skip2/go-qrcode"
)

// Version 会被打印到终端和 /api/info，可由 Makefile 用 -ldflags -X 覆盖。
var Version = "1.0.0"

// Config 是启动参数，由 main 解析命令行后传入。
type Config struct {
	Dir         string // 初始共享目录
	Port        int    // 监听端口
	Pin         string // 可选访问口令，空表示免口令
	PinExplicit bool   // 命令行是否显式指定了 -pin
	Dev         bool   // 开发模式：前端直接读磁盘
	Tray        bool   // 是否显示托盘图标
	Open        bool   // 启动后是否自动打开浏览器
	DirExplicit bool   // 命令行是否显式指定了 -dir
}

type server struct {
	rootMu sync.RWMutex
	root   string
	pinMu  sync.RWMutex
	pin    string
	port   int
	dev    bool
	store  *store
	hub    *hub
}

func (s *server) currentRoot() string {
	s.rootMu.RLock()
	defer s.rootMu.RUnlock()
	return s.root
}

func (s *server) currentPin() string {
	s.pinMu.RLock()
	defer s.pinMu.RUnlock()
	return s.pin
}

func (s *server) setPin(pin string) {
	s.pinMu.Lock()
	s.pin = pin
	s.pinMu.Unlock()
}

func (s *server) setRoot(dir string) {
	s.rootMu.Lock()
	s.root = dir
	s.rootMu.Unlock()
}

// Run 启动 HTTP 服务与托盘，阻塞直到退出信号或托盘菜单里的「退出」。
func Run(cfg Config) error {
	out := outputWriter()

	st := openStore()

	// 设置里改过的目录优先；命令行显式指定 -dir 时以命令行为准
	target := cfg.Dir
	if !cfg.DirExplicit && st.getRoot() != "" {
		target = st.getRoot()
	}

	root, err := prepareRoot(target)
	if err != nil {
		return fmt.Errorf("共享目录不可用: %w", err)
	}
	st.setRoot(root)

	pin := cfg.Pin
	if !cfg.PinExplicit {
		pin = st.getPin()
	}
	if pin != "" && cfg.PinExplicit {
		st.setPin(pin)
	}

	s := &server{root: root, port: cfg.Port, dev: cfg.Dev, pin: pin, store: st, hub: newHub()}

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		// 已经在跑（常见于重复双击 .app）：直接把页面打开就退出，不报错
		if alreadyRunning(cfg.Port) {
			fmt.Fprintf(out, "ezshare 已在端口 %d 上运行，直接打开页面。\n", cfg.Port)
			go openBrowser(fmt.Sprintf("http://127.0.0.1:%d/", cfg.Port))
			return nil
		}
		return fmt.Errorf("端口 %d 被占用，换一个：-port %d\n%w", cfg.Port, cfg.Port+1, err)
	}
	s.port = ln.Addr().(*net.TCPAddr).Port

	mime.AddExtensionType(".webmanifest", "application/manifest+json")

	srv := &http.Server{
		Handler:           s.auth(s.routes()),
		ReadHeaderTimeout: 10 * time.Second,
	}

	printBanner(out, s)

	if cfg.Open {
		go openBrowser(fmt.Sprintf("http://127.0.0.1:%d/", s.port))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("服务异常退出: %v", err)
			stop()
		}
	}()

	if cfg.Tray {
		// Ctrl+C 也要能退出托盘
		go func() {
			<-ctx.Done()
			tray.Quit()
		}()
		tray.RunSafe(ctx, tray.Config{URL: s.localURL, Root: s.currentRoot})
	} else {
		<-ctx.Done()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	fmt.Fprintln(out, "\n已停止服务。")
	return nil
}

func prepareRoot(dir string) (string, error) {
	if strings.HasPrefix(dir, "~") {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	// 解锁 macOS 的 TCC 保护目录（桌面/文档/下载）在启动时就要落地真实路径
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return real, nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/list", s.handleList)
	mux.HandleFunc("GET /api/download", s.handleDownload)
	mux.HandleFunc("POST /api/upload", s.handleUpload)
	mux.HandleFunc("POST /api/mkdir", s.handleMkdir)
	mux.HandleFunc("POST /api/rename", s.handleRename)
	mux.HandleFunc("POST /api/delete", s.handleDelete)
	mux.HandleFunc("GET /api/notes", s.handleNotesList)
	mux.HandleFunc("POST /api/notes", s.handleNotesAdd)
	mux.HandleFunc("POST /api/notes/update", s.handleNotesUpdate)
	mux.HandleFunc("POST /api/notes/delete", s.handleNotesDelete)
	mux.HandleFunc("GET /api/info", s.handleInfo)
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("POST /api/settings", s.handleSetSettings)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/qr", s.handleQR)

	if s.dev {
		mux.Handle("GET /", http.FileServer(http.Dir(devWebDir())))
	} else {
		sub, err := fs.Sub(assets.FS, "web")
		if err != nil {
			log.Fatalf("静态资源缺失: %v", err)
		}
		mux.Handle("GET /", http.FileServer(http.FS(sub)))
	}
	return mux
}

func (s *server) handleInfo(w http.ResponseWriter, r *http.Request) {
	urls := []string{}
	for _, ip := range lanIPs() {
		urls = append(urls, fmt.Sprintf("http://%s:%d", ip, s.port))
	}
	writeJSON(w, 200, map[string]any{
		"root":    s.currentRoot(),
		"local":   isLocalRequest(r),
		"client":  r.RemoteAddr,
		"version": Version,
		"auth":    s.currentPin() != "",
		"url":     firstOr(urls, ""),
		"urls":    urls,
	})
}

func (s *server) handleQR(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("text")
	if target == "" {
		ip := firstOr(lanIPs(), "127.0.0.1")
		target = fmt.Sprintf("http://%s:%d/", ip, s.port)
		if pin := s.currentPin(); pin != "" {
			target += "?t=" + pin
		}
	}
	png, err := qrcode.Encode(target, qrcode.Medium, 512)
	if err != nil {
		writeErr(w, 500, "二维码生成失败")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func printBanner(w io.Writer, s *server) {
	ips := lanIPs()
	lan := firstOr(ips, "127.0.0.1")
	lanURL := fmt.Sprintf("http://%s:%d/", lan, s.port)
	pin := s.currentPin()
	if pin != "" {
		lanURL += "?t=" + pin
	}

	fmt.Fprintf(w, "\n  ezshare %s\n", Version)
	fmt.Fprintf(w, "  共享目录  %s\n", s.root)
	fmt.Fprintf(w, "  本机访问  http://127.0.0.1:%d/\n", s.port)
	fmt.Fprintf(w, "  手机访问  %s\n", lanURL)
	if pin != "" {
		fmt.Fprintf(w, "  访问口令  %s\n", pin)
	} else {
		fmt.Fprintf(w, "  访问口令  未启用，局域网内直接访问\n")
	}
	fmt.Fprintf(w, "\n  手机连接同一 Wi-Fi，扫码打开：\n\n")

	if q, err := qrcode.New(lanURL, qrcode.Low); err == nil {
		fmt.Fprintln(w, q.ToSmallString(false))
	}
	fmt.Println("  按 Ctrl+C 停止。")
}

// handleIndex 返回首页，并把 __V__ 替换成当前版本号。
// 这样 /app.js?v=xxx 里的 query 会随版本变化，浏览器不会拿旧缓存继续跑。
func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	var raw []byte
	var err error
	if s.dev {
		raw, err = os.ReadFile(filepath.Join(devWebDir(), "index.html"))
	} else {
		raw, err = assets.FS.ReadFile("web/index.html")
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, strings.ReplaceAll(string(raw), "__V__", Version))
}

// noCache 让浏览器每次回来问一句（有 ETag，未变就 304），
// 避免手机一直用旧版 app.js 把已经隐藏的按钮又显示出来。
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		next.ServeHTTP(w, r)
	})
}

// isLocalRequest 判断请求是否来自运行服务的这台电脑：
// 回环地址，或请求的源 IP 就是本机某张网卡的地址。手机等外部设备访问时为 false。
func isLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	for _, addr := range lanIPs() {
		if addr == host {
			return true
		}
	}
	return false
}

func lanIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() || ipNet.IP.To4() == nil {
				continue
			}
			ip := ipNet.IP.To4()
			if ip.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ip.String())
		}
	}
	return out
}

func firstOr(list []string, fallback string) string {
	if len(list) > 0 {
		return list[0]
	}
	return fallback
}

// outputWriter 在 .app 里没有终端，把输出落到 ~/Library/Logs/ezshare.log，
// 双击启动后出问题还能翻了看。
func outputWriter() io.Writer {
	exe, err := os.Executable()
	if err != nil || !strings.Contains(exe, ".app/Contents/MacOS") {
		return os.Stdout
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return os.Stdout
	}
	dir := filepath.Join(home, "Library", "Logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return os.Stdout
	}
	f, err := os.OpenFile(filepath.Join(dir, "ezshare.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return os.Stdout
	}
	log.SetOutput(f)
	return f
}

// alreadyRunning 探测端口上跑的是不是自己的实例。
func alreadyRunning(port int) bool {
	c := http.Client{Timeout: 800 * time.Millisecond}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/info", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var info map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return false
	}
	_, ok := info["root"]
	return ok
}

func (s *server) localURL() string {
	ip := firstOr(lanIPs(), "127.0.0.1")
	return fmt.Sprintf("http://%s:%d/", ip, s.port)
}

func openBrowser(url string) {
	if err := open.URL(url); err != nil {
		log.Printf("自动打开浏览器失败: %v（手动访问 %s）", err, url)
	}
}

// devWebDir 是 -dev 模式下读取前端的目录（相对项目根，便于 go run 时热改样式）
func devWebDir() string {
	return filepath.Join("internal", "assets", "web")
}
