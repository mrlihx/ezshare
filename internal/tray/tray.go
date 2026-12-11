package tray

import (
	"context"
	"log"
	"os"
	"runtime"
	"strings"

	"ezshare/internal/assets"
	"ezshare/internal/autostart"
	"ezshare/internal/open"

	"github.com/energye/systray"
)

// 两套图标：macOS 用模板图（纯黑 alpha，系统按深浅色自动反相），
// Windows 用彩色图。systray 会按平台各取一份。
var (
	trayTemplateIcon = assets.MustRead("icons/tray-template.png")
	trayRegularIcon  = assets.MustRead("icons/tray-regular.png")
	trayICO          = assets.MustRead("icons/tray.ico")
)

// Config 由调用方注入，托盘只负责界面动作。
type Config struct {
	URL  func() string // 当前访问地址，随端口/网卡变化
	Root func() string // 当前共享目录，运行时可被改
}

// Run 阻塞运行托盘事件循环，直到用户点退出或 Quit 被调用。
func Run(cfg Config) {
	tooltip := "ezshare · " + cfg.URL()

	systray.Run(func() {
		log.Printf("托盘已启用：菜单栏/通知区应能看到双向箭头图标；看不到就用 -tray=false 关闭")
		if runtime.GOOS == "windows" {
			// Windows 用多尺寸 ico，高 DPI 下不会糊
			systray.SetIcon(trayICO)
		} else {
			systray.SetTemplateIcon(trayTemplateIcon, trayRegularIcon)
		}
		systray.SetTooltip(tooltip)

		mOpen := systray.AddMenuItem("打开网页", "在浏览器里打开 ezshare")
		mCopy := systray.AddMenuItem("复制访问地址", "把地址拷贝到剪贴板")
		mDir := systray.AddMenuItem("打开共享目录", "在访达 / 资源管理器里打开")
		systray.AddSeparator()

		autoOn := autostart.Enabled()
		mAuto := systray.AddMenuItemCheckbox("开机自启动", "登录后自动启动 ezshare", autoOn)
		if !autostart.Supported() {
			mAuto.Disable()
		}
		systray.AddSeparator()
		mRoot := systray.AddMenuItem("目录："+cfg.Root(), "")
		mRoot.Disable()
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("退出", "停止服务并退出")

		// Windows 上双击图标直接开网页
		systray.SetOnDClick(func(systray.IMenu) { open.URL(cfg.URL()) })

		mOpen.Click(func() {
			if err := open.URL(cfg.URL()); err != nil {
				log.Printf("打开浏览器失败: %v", err)
			}
		})
		mCopy.Click(func() {
			if err := open.Clipboard(cfg.URL()); err != nil {
				log.Printf("复制地址失败: %v", err)
			}
		})
		mDir.Click(func() {
			if err := open.Path(cfg.Root()); err != nil {
				log.Printf("打开目录失败: %v", err)
			}
		})
		// 库不会把点击结果回写到 Go 侧，自己维护状态；失败就把勾选显示还原
		mAuto.Click(func() {
			if !autostart.Supported() {
				return
			}
			if autoOn {
				if err := autostart.Disable(); err != nil {
					log.Printf("关闭自启动失败: %v", err)
					mAuto.Check()
					return
				}
				autoOn = false
				mAuto.Uncheck()
			} else {
				exe, err := os.Executable()
				if err != nil {
					log.Printf("找不到自身路径: %v", err)
					mAuto.Uncheck()
					return
				}
				if err := autostart.Enable(exe, autostartArgs()); err != nil {
					log.Printf("开启自启动失败: %v", err)
					mAuto.Uncheck()
					return
				}
				autoOn = true
				mAuto.Check()
			}
		})

		mQuit.Click(func() { systray.Quit() })
	}, func() {})
}

// RunSafe 托盘起不来时（比如没有图形会话）退回命令行模式，不影响服务本身。
func RunSafe(ctx context.Context, cfg Config) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("托盘不可用: %v（改为命令行模式，Ctrl+C 退出）", r)
			<-ctx.Done()
		}
	}()
	Run(cfg)
}

// Quit 关闭托盘事件循环（供 Ctrl+C 等外部信号调用）。
func Quit() { systray.Quit() }

// autostartArgs 组装开机自启用的参数：沿用当前的端口/目录等设置，
// 但去掉 -open 与 -dev，登录时不该弹浏览器、也不该跑开发模式。
func autostartArgs() []string {
	var out []string
	src := os.Args[1:]
	for i := 0; i < len(src); i++ {
		lower := strings.ToLower(src[i])
		switch {
		case lower == "-open", lower == "--open",
			strings.HasPrefix(lower, "-open="), strings.HasPrefix(lower, "--open="),
			lower == "-dev", strings.HasPrefix(lower, "-dev="):
			continue
		}
		out = append(out, src[i])
	}
	return append(out, "-open=false")
}

/* ---------- 平台相关的小动作由 internal/open 提供 ---------- */
