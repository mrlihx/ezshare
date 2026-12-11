//go:build linux

package autostart

import (
	"os"
	"path/filepath"
	"strings"
)

// Supported 报告当前平台是否支持自动启动。
func Supported() bool { return true }

func desktopPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "autostart", constName+".desktop")
}

// Enabled 以桌面启动项是否存在为准。
func Enabled() bool {
	p := desktopPath()
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

// Enable 写 XDG autostart 条目。
func Enable(exe string, args []string) error {
	p := desktopPath()
	if p == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	execLine := `"` + exe + `"`
	if len(args) > 0 {
		execLine += " " + strings.Join(args, " ")
	}

	content := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=ezshare",
		"Comment=局域网文件互传",
		"Exec=" + execLine,
		"Terminal=false",
		"X-GNOME-Autostart-enabled=true",
		"",
	}, "\n")

	return os.WriteFile(p, []byte(content), 0o644)
}

// Disable 删除桌面启动项。
func Disable() error {
	p := desktopPath()
	if p == "" {
		return nil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
