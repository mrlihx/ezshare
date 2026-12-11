# ezshare

局域网内电脑和手机互传文件、贴一段文本。单文件运行，扫码即用，不经过云端。

## 功能

**文件**

- 浏览目录，面包屑跳转
- 上传多选、桌面拖拽、手机拍照，实时进度，重名自动加 `(1)`
- 下载支持断点续传，显示被下载次数
- 图片点击全屏预览，不计下载次数
- 新建文件夹、重命名、删除

**文本**

- 多条文本存服务端，各端可见、可编辑、可一键复制
- 默认显示三行，超出时「更多」跟在末行文字后

**通用**

- 多端实时同步，SSE 推送，不用刷新
- 共享目录随时更换，不必重启
- 二维码直达，地址可复制
- 启动后自动打开浏览器
- 系统托盘：打开网页 / 复制地址 / 打开共享目录 / 开机自启动 / 退出

## 安装

**下载**：Releases 里取对应平台的包。

- macOS：`ezshare-1.0.0-macos-arm64.dmg`（Apple Silicon）或 `ezshare-1.0.0-macos-amd64.dmg`（Intel），打开后把图标拖进「应用程序」
- Windows：`ezshare-windows-amd64.exe`，双击驻留通知区
- Linux：`ezshare-linux-amd64` / `ezshare-linux-arm64`，加执行权限后运行

**源码**：

```bash
go build -o ezshare ./cmd/ezshare
./ezshare
```

首次启动会弹防火墙，允许即可。

## 用法

```bash
./ezshare                      # 共享 ~/EzShare，端口 3580
./ezshare -dir ~/Pictures      # 换目录
./ezshare -port 3581 -pin 1234 # 换端口、加口令
```

启动后终端打印地址和二维码，手机连同一 Wi-Fi 扫码打开，默认免口令。

| 参数 | 默认 | 说明 |
|---|---|---|
| `-dir` | `~/EzShare` | 共享目录，不存在会自动创建 |
| `-port` | `3580` | 监听端口 |
| `-pin` | 空 | 访问口令，一般不用传，在网页「设置」里改 |
| `-tray` | 开 | 托盘图标，`-tray=false` 关闭 |
| `-open` | 开 | 启动后打开浏览器，`-open=false` 关闭 |

## 设置

页面右上角齿轮打开「设置」——只在运行服务的那台电脑上显示，手机访问看不到（接口同样拒绝），两项都即时生效并记住：

- **文件存放位置**：换成电脑上任意已有目录，列表回到根目录，原文件不动
- **访问口令**：明文输入，填了就要求输入，留空即免口令。改完当前浏览器自动保持登录，其他设备需要重新输入

## 数据位置

| 内容 | macOS | Windows | Linux |
|---|---|---|---|
| 文件 | `~/EzShare` | `%USERPROFILE%\EzShare` | `~/EzShare` |
| 下载次数、文本、当前目录 | `~/Library/Application Support/ezshare/state.json` | `%APPDATA%\ezshare\state.json` | `~/.config/ezshare/state.json` |

`state.json` 里还存着访问口令（明文）和当前目录。删掉即清空统计、文本与口令，不影响文件。文本上限 200 条、单条 256KB。

## 托盘与自启

菜单勾选「开机自启动」即时生效：macOS 写 LaunchAgent，Windows 写注册表 Run 项，Linux 写 `~/.config/autostart`。自启时不弹浏览器。

## 常见问题

**手机打不开**：确认同一 Wi-Fi；放行防火墙；关掉手机「私有 Wi-Fi 地址」；公司网络常开 AP 隔离。

**macOS 提示无法验证开发者**：右键选「打开」，或 `xattr -dr com.apple.quarantine /Applications/ezshare.app`。

**macOS App 没窗口**：正常。纯菜单栏应用，日志在 `~/Library/Logs/ezshare.log`。

**端口被占用**：`-port 3581`。
