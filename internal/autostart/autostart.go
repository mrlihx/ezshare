// Package autostart 管理「登录后自动启动」的系统登记。
// 三个平台各用自己的方式：macOS 写 LaunchAgent，Windows 写注册表 Run 项，
// Linux 写 XDG autostart 桌面文件。
package autostart

// constName 是注册表值名 / 桌面文件名，constLabel 是 LaunchAgent 的 Label。
const constName = "ezshare"
const constLabel = "com.ezshare.agent"
