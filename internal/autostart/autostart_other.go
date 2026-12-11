//go:build !darwin && !windows && !linux

package autostart

import "errors"

// Supported 报告当前平台是否支持自动启动。
func Supported() bool { return false }

func Enabled() bool { return false }

func Enable(string, []string) error { return errors.New("当前系统不支持自动启动") }

func Disable() error { return nil }
