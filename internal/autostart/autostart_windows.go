//go:build windows

package autostart

import (
	"fmt"
	"os/exec"
	"strings"
)

const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

// Supported 报告当前平台是否支持自动启动。
func Supported() bool { return true }

// Enabled 用 reg query 的退出码判断是否存在这一项。
func Enabled() bool {
	return exec.Command("reg", "query", runKey, "/v", constName).Run() == nil
}

// Enable 写入当前用户的 Run 键，登录后自动起程序。
func Enable(exe string, args []string) error {
	cmdline := `"` + exe + `"`
	if len(args) > 0 {
		cmdline += " " + strings.Join(args, " ")
	}
	out, err := exec.Command("reg", "add", runKey, "/v", constName, "/t", "REG_SZ", "/d", cmdline, "/f").CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg add 失败: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Disable 删除 Run 键里的这一项。
func Disable() error {
	if err := exec.Command("reg", "delete", runKey, "/v", constName, "/f").Run(); err != nil {
		if !Enabled() {
			return nil // 本来就没有
		}
		return err
	}
	return nil
}
