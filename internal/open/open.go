package open

import (
	"os/exec"
	"runtime"
	"strings"
)

// URL 用系统默认浏览器打开链接。
func URL(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

// Path 用系统文件管理器打开目录。
func Path(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", path).Start()
	case "windows":
		return exec.Command("explorer", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

// Clipboard 把文本写入系统剪贴板。
func Clipboard(text string) error {
	switch runtime.GOOS {
	case "darwin":
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	case "windows":
		// clip 对中文不友好，走 PowerShell 的 Set-Clipboard
		safe := strings.ReplaceAll(text, "'", "''")
		return exec.Command("powershell", "-NoProfile", "-Command", "Set-Clipboard -Value '"+safe+"'").Run()
	default:
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
}
