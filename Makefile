APP     := ezshare
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X ezshare/internal/server.Version=$(VERSION)
GUILDFLAGS := $(LDFLAGS) -H windowsgui

.PHONY: all build run fmt vet icon winres clean darwin macapp macapp-universal windows windows-gui linux

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(APP) ./cmd/ezshare

run: build
	./$(APP)

fmt:
	gofmt -w .

vet:
	go vet ./...

# 重新生成托盘图标（改了设计就重跑一次）
icon:
	go run tools/genicons.go

# 把 ico 嵌进 Windows 可执行文件（资源文件已提交，换图标后才需要重跑）
winres:
	go run github.com/akavel/rsrc@v0.10.2 -ico internal/assets/icons/tray.ico -o cmd/ezshare/rsrc_windows_amd64.syso -arch amd64
	go run github.com/akavel/rsrc@v0.10.2 -ico internal/assets/icons/tray.ico -o cmd/ezshare/rsrc_windows_arm64.syso -arch arm64

# 交叉编译，产物都在 dist/
# 注意：macOS 托盘基于 Cocoa（cgo），交叉编译到另一种架构会禁用 cgo 而失败。
# 所以 darwin 只编当前架构；给 Intel Mac 出包要在 Intel 机器上执行同样的命令。
darwin:
	mkdir -p dist && go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-macos-$(shell go env GOARCH) ./cmd/ezshare

# macOS 双击运行：打包成 dist/ezshare.app（无终端窗口，托盘常驻）
# 当前架构
macapp: build
	mkdir -p dist
	VERSION="$(VERSION)" ./packaging/macapp.sh $(APP)

# 通用版本：同时含 Apple Silicon 与 Intel，一份包两种芯片都能跑
# Intel 那份靠 clang 的 -arch x86_64 交叉编译（cgo 需要），再用 lipo 合并
macapp-universal:
	mkdir -p dist
	go build -ldflags "$(LDFLAGS)" -o dist/ezshare-arm64 ./cmd/ezshare
	CGO_ENABLED=1 GOARCH=amd64 CC="clang -arch x86_64" go build -ldflags "$(LDFLAGS)" -o dist/ezshare-amd64 ./cmd/ezshare
	lipo -create dist/ezshare-arm64 dist/ezshare-amd64 -output dist/ezshare-universal
	VERSION="$(VERSION)" ./packaging/macapp.sh dist/ezshare-universal
	lipo -archs dist/$(APP).app/Contents/MacOS/$(APP)
	rm -f dist/ezshare-arm64 dist/ezshare-amd64 dist/ezshare-universal

windows:
	mkdir -p dist && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(APP).exe ./cmd/ezshare

# 无控制台窗口版本，双击直接驻留托盘
windows-gui:
	mkdir -p dist && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(GUILDFLAGS)" -o dist/$(APP)-gui.exe ./cmd/ezshare

linux:
	mkdir -p dist && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-linux-amd64 ./cmd/ezshare

clean:
	rm -rf dist $(APP) $(APP).exe
