//go:build darwin

package autostart

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Supported 报告当前平台是否支持自动启动。
func Supported() bool { return true }

func plistPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "LaunchAgents", constLabel+".plist")
}

// Enabled 以 plist 是否存在为准。
func Enabled() bool {
	p := plistPath()
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

// Enable 写一个只在 Aqua 会话加载的 LaunchAgent，保证开机后有菜单栏可挂图标。
func Enable(exe string, args []string) error {
	p := plistPath()
	if p == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("  <key>Label</key><string>" + constLabel + "</string>\n")
	b.WriteString("  <key>ProgramArguments</key>\n  <array>\n")
	b.WriteString("    <string>" + xmlEscape(exe) + "</string>\n")
	for _, a := range args {
		b.WriteString("    <string>" + xmlEscape(a) + "</string>\n")
	}
	b.WriteString("  </array>\n")
	b.WriteString("  <key>RunAtLoad</key><true/>\n")
	b.WriteString("  <key>LimitLoadToSessionType</key><string>Aqua</string>\n")
	b.WriteString("</dict>\n</plist>\n")

	return os.WriteFile(p, []byte(b.String()), 0o644)
}

// Disable 让 launchd 忘掉这个任务，再删 plist 文件。
func Disable() error {
	// bootout 失败（本来就没加载）不影响删除
	_ = exec.Command("launchctl", "bootout", "gui/"+strconv.Itoa(os.Getuid()), constLabel).Run()

	p := plistPath()
	if p == "" {
		return nil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}
