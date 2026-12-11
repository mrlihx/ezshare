package assets

import "embed"

// FS 打包前端静态资源与托盘图标，编译进二进制，运行时不需要附带文件。
//
//go:embed web icons
var FS embed.FS

// MustRead 读取打包文件，缺失直接 panic（编译期就该发现的问题）。
func MustRead(name string) []byte {
	b, err := FS.ReadFile(name)
	if err != nil {
		panic("assets: 缺少文件 " + name)
	}
	return b
}
