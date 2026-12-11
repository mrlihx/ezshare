// ezshare：局域网内电脑与手机互传文件的小工具。
//
// 用法：
//
//	ezshare                     # 默认共享 ~/EzShare，端口 3580，免口令
//	ezshare -dir ~/Pictures     # 换共享目录
//	ezshare -port 8081 -pin 1234
//	ezshare -tray=false         # 不显示托盘图标
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"ezshare/internal/server"
)

func main() {
	home, _ := os.UserHomeDir()
	defDir := filepath.Join(home, "EzShare")

	dir := flag.String("dir", defDir, "共享目录")
	port := flag.Int("port", 3580, "监听端口")
	pin := flag.String("pin", "", "访问口令，留空则免口令（也可在网页设置里改）")
	dev := flag.Bool("dev", false, "开发模式：前端直接读磁盘文件，改完刷新即生效")
	tray := flag.Bool("tray", true, "显示系统托盘图标")
	open := flag.Bool("open", true, "启动后自动在浏览器打开页面")
	flag.Parse()

	dirSet, pinSet := false, false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "dir":
			dirSet = true
		case "pin":
			pinSet = true
		}
	})

	if err := server.Run(server.Config{
		Dir:         *dir,
		Port:        *port,
		Pin:         *pin,
		Dev:         *dev,
		Tray:        *tray,
		Open:        *open,
		DirExplicit: dirSet,
		PinExplicit: pinSet,
	}); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
