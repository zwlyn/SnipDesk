package main

import (
	"strings"
)

const (
	trayCapture = 100 + iota
	trayDelay
	trayPin
	trayOpen
	trayHistory
	trayGroupMenu
	trayPrefs
	trayExit
	trayShowGroup
	trayHideGroup
	trayRecord
	trayGroupFirst = 150
)

type trayEntry struct {
	ID    int
	Label string
}

func trayShortcutLabel(name, binding string) string {
	if binding == "" || binding == "托盘菜单" {
		return name
	}
	return name + " (" + strings.SplitN(binding, " / ", 2)[0] + ")"
}
func trayItems(capture, pin string, delay int) []trayEntry {
	return []trayEntry{
		{trayCapture, trayShortcutLabel("截图", capture)},
		{trayPin, trayShortcutLabel("贴图", pin)},
		{trayRecord, "屏幕录制…"},
		{0, ""},
		{trayGroupMenu, "贴图分组"},
		{0, ""},
		{trayPrefs, "首选项…"},
		{0, ""},
		{trayExit, "退出 SnipDesk"},
	}
}
