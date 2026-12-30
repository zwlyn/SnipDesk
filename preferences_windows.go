package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var prefH, prefFont uintptr
var prefTitleFont, prefSmallFont, prefStrongFont, prefWhiteBrush uintptr
var prefBuilding bool
var prefCreateHidden bool
var prefShownPage = -1
var prefCachedPages [6][]uintptr
var prefShellReady bool
var prefStatusText string
var prefApplyState = -1
var prefAboutKeys uintptr
var prefGroupStatus uintptr
var prefStartupStatus uintptr
var prefStartupIssue bool
var prefStartupStatusProvider = startupStatus
var prefOldButtonProc = map[uintptr]uintptr{}
var prefButtonCallback = syscall.NewCallback(prefButtonProc)

var prefHover uintptr
var prefStatus uintptr
var prefLabels = map[uintptr]uintptr{}
var prefDraft Settings
var prefPage, recording = 0, -1
var prefChildren []uintptr
var prefControls = map[int]uintptr{}
var prefScale = 100
var prefProcCB = syscall.NewCallback(prefProc)
var registeredKeys = map[int]Hotkey{}
var prefTabs = []string{"常规", "截图", "贴图", "控制", "输出", "关于"}

const (
	prefOK                = 1001
	prefCancel            = 1002
	prefReset             = 1003
	prefDir               = 1004
	prefOutDir            = 1005
	prefApply             = 1006
	prefTab               = 1100
	prefRecord            = 1200
	prefClear             = 1300
	prefBackup            = 1400
	prefRestore           = 1401
	prefUnlock            = 1402
	prefClosePins         = 1403
	prefRetryKeys         = 1404
	prefHelp              = 1405
	prefGroupPick         = 1406
	prefOpenImage         = 1407
	prefHistory           = 1408
	prefDelayCapture      = 1409
	prefRepairStartup     = 1410
	prefWindowsStartup    = 1411
	prefStartupDiagnostic = 1412
)

func hotFailures(s Settings, failed []int) string {
	var names []string
	for _, n := range failed {
		names = append(names, hotNames[n]+" ("+hotLabel(s.keys()[n])+")")
	}
	return strings.Join(names, "、")
}
func registerKeys(s Settings, strict bool) error {
	failed, blocking := reconcileHotkeys(registeredKeys, s, settings, strict,
		func(id int, h Hotkey) bool { return call(registerHot, mainH, i(id), i(h.Mod|0x4000), i(h.Key)) != 0 },
		func(id int) { call(unregisterHot, mainH, i(id)) })
	updateHotLabels()
	if len(failed) > 0 && (!strict || blocking) {
		return fmt.Errorf("无法注册：%s。可能被系统或其他程序占用。", hotFailures(s, failed))
	}
	return nil
}
func hotConflict(n int) bool {
	h := settings.keys()[n]
	return mainH != 0 && recording < 0 && h.Key != 0 && prefDraft.keys()[n] == h && registeredKeys[n+1] != h
}
func prefHotLabel(n int) string {
	t := hotLabel(prefDraft.keys()[n])
	if hotConflict(n) {
		t += "（未注册）"
	}
	return t
}
func trayHotTip() string {
	t := "SnipDesk | " + hotCapture
	if len(missingHotkeys(settings, registeredKeys)) > 0 {
		t += " | 快捷键未注册，请查看首选项"
	}
	return t
}
func unregisterKeys() {
	for id := range registeredKeys {
		call(unregisterHot, mainH, i(id))
		delete(registeredKeys, id)
	}
}
func updateHotLabels() {
	labels := func(ids ...int) string {
		var names []string
		for _, id := range ids {
			if h, ok := registeredKeys[id]; ok {
				names = append(names, hotLabel(h))
			}
		}
		if len(names) == 0 {
			return "托盘菜单"
		}
		return strings.Join(names, " / ")
	}
	hotCapture = labels(1, 3)
	hotPin = labels(2, 4)
	if ni.H != 0 {
		ni.Tip = [128]uint16{}
		copy(ni.Tip[:], syscall.StringToUTF16(trayHotTip()))
		call(shellNotify, 1, uintptr(unsafe.Pointer(&ni)))
	}
}
func restoreKeys() error           { return registerKeys(settings, false) }
func commitPrefs(s Settings) error { return commitPrefsMode(s, false) }
func commitPrefsMode(s Settings, repair bool) error {
	if e := validateKeys(s); e != nil {
		return e
	}
	if s.SaveDir != "" && !filepath.IsAbs(s.SaveDir) {
		return fmt.Errorf("保存目录必须是绝对路径")
	}
	changeStartup := startupChangeRequested(s, settings, repair, prefStartupIssue)
	var oldStartup startupSnapshot
	if changeStartup {
		var e error
		oldStartup, e = readStartupSnapshot()
		if e != nil {
			return e
		}
	}
	if (s.AutoSave || s.SaveDir != "") && (s.SaveDir != settings.SaveDir || s.AutoSave != settings.AutoSave) {
		if e := validateOutputDirectory(s); e != nil {
			return e
		}
	}
	keysChanged := s.keys() != settings.keys()
	oldKeys := make(map[int]Hotkey, len(registeredKeys))
	for id, key := range registeredKeys {
		oldKeys[id] = key
	}
	rollbackKeys := func() error {
		if !keysChanged {
			return nil
		}
		failed := restoreActiveHotkeys(registeredKeys, oldKeys,
			func(id int, h Hotkey) bool { return call(registerHot, mainH, i(id), i(h.Mod|0x4000), i(h.Key)) != 0 },
			func(id int) { call(unregisterHot, mainH, i(id)) })
		updateHotLabels()
		if len(failed) != 0 {
			return fmt.Errorf("无法重新注册：%s", hotFailures(settings, failed))
		}
		return nil
	}
	if keysChanged {
		if e := registerKeys(s, true); e != nil {
			return preferenceFailure(e, "恢复旧快捷键", rollbackKeys(), "", nil)
		}
	}
	rollbackStartup := func() error {
		if !changeStartup {
			return nil
		}
		return restoreStartupSnapshot(oldStartup)
	}
	if changeStartup {
		if e := applyStartupSnapshot(oldStartup, s.StartWithWindows, repair); e != nil {
			startupTrace("注册失败: " + e.Error())
			return preferenceFailure(fmt.Errorf("开机启动设置失败：%w\n如出现拒绝访问，请点击启动诊断，核查系统权限或终端安全策略。", e), "恢复旧快捷键", rollbackKeys(), "恢复旧启动项", rollbackStartup())
		}
	}
	if e := persistSettings(s); e != nil {
		return preferenceFailure(fmt.Errorf("配置保存失败：%w", e), "恢复旧快捷键", rollbackKeys(), "恢复开机启动", rollbackStartup())
	}
	if changeStartup {
		startupTrace(fmt.Sprintf("开机启动设置已保存: %t，修复: %t", s.StartWithWindows, repair))
	}
	settings = s
	pickerRGB = s.PickerRGB
	updateHotLabels()
	strokeWidth = s.DefaultWidth
	detectElements = s.DetectControls
	textSize = s.DefaultTextSize
	if !s.History {
		clearShots()
	}

	return nil
}
func prefPx(n int) int { return (n*prefScale + 50) / 100 }
func pc(cls, title string, id, x, y, w, h int, style uintptr) uintptr {
	windowStyle := uintptr(0x50000000) | style
	if prefCreateHidden {
		windowStyle &^= 0x10000000
	}
	hw := call(createWindow, 0, str(cls), str(title), windowStyle, i(prefPx(x)), i(prefPx(y)), i(prefPx(w)), i(prefPx(h)), prefH, i(id), inst, 0)
	if hw != 0 {
		call(sendMessage, hw, 0x30, prefFont, 0)
		prefChildren = append(prefChildren, hw)
		if id != 0 {
			prefControls[id] = hw
		}
	}
	return hw
}
func styledLabel(t string, x, y, w, h int, ft, c uintptr) uintptr {
	hw := pc("STATIC", t, 0, x, y, w, h, 0x80) // SS_NOPREFIX, paths and shortcuts are literal
	if hw != 0 {
		call(sendMessage, hw, 0x30, ft, 0)
		prefLabels[hw] = c
	}
	return hw
}
func label(t string, x, y, w, h int) { styledLabel(t, x, y, w, h, prefFont, prefInk) }
func hint(t string, x, y, w, h int)  { styledLabel(t, x, y, w, h, prefSmallFont, prefMuted) }
func heading(t string, x, y, w int)  { styledLabel(t, x, y, w, 24, prefStrongFont, prefInk) }
func btn(t string, id, x, y, w, h int) {
	hw := pc("BUTTON", t, id, x, y, w, h, 0x1000b)
	if hw != 0 {
		if old := call(setWndLong, hw, i(-4), prefButtonCallback); old != 0 {
			prefOldButtonProc[hw] = old
		}
	}
} // BS_OWNERDRAW | WS_TABSTOP
func check(t string, id, y int, v bool) {
	h := pc("BUTTON", t, id, 196, y, 536, 27, 0x10003)
	if v {
		call(sendMessage, h, 0xf1, 1, 0)
	}
}
func combo(id, x, y, w int, items []string, sel int) {
	h := pc("COMBOBOX", "", id, x, y, w, 250, 0x10003|0x200000)
	for _, t := range items {
		call(sendMessage, h, 0x143, 0, str(t))
	}
	call(sendMessage, h, 0x153, i(-1), i(prefPx(24))) // CB_SETITEMHEIGHT, selection field
	call(sendMessage, h, 0x153, 0, i(prefPx(26)))
	call(sendMessage, h, 0x14e, i(sel), 0)
}
func edit(id, x, y, w int, t string) {
	h := pc("EDIT", t, id, x, y, w, 32, 0x10000|0x800000|0x80)
	call(sendMessage, h, 0xd3, 3, i(prefPx(8)|(prefPx(8)<<16))) // EM_SETMARGINS
}
func chk(id int) bool      { return call(sendMessage, prefControls[id], 0xf0, 0, 0) == 1 }
func selection(id int) int { return int(int32(call(sendMessage, prefControls[id], 0x147, 0, 0))) }
func ctlText(id int) string {
	h := prefControls[id]
	n := min(32767, int(call(getTextLength, h)))
	buf := make([]uint16, n+1)
	call(getText, h, uintptr(unsafe.Pointer(&buf[0])), i(n+1))
	return syscall.UTF16ToString(buf)
}
func setCtl(id int, t string) {
	if h := prefControls[id]; h != 0 {
		if prefButtonText(h) != t {
			call(p(u, "SetWindowTextW"), h, str(t))
			call(invalidate, h, 0, 0)
		}
	}
}

var widths = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "12", "15", "20", "25", "30"}
var sizes = []string{"8", "10", "12", "14", "16", "18", "20", "22", "24", "26", "28", "32", "36", "40", "48", "56", "64", "72", "80", "96"}
var opacity = []string{"10", "20", "30", "40", "50", "60", "70", "80", "90", "100"}
var delays = []string{"1", "2", "3", "4", "5", "10", "15", "20", "30", "60"}

func withVal(a []string, v int) ([]string, int) {
	s := strconv.Itoa(v)
	for j, t := range a {
		if t == s {
			return a, j
		}
	}
	return append(append([]string{}, a...), s), len(a)
}
func numCombo(id, x, y, w int, a []string, v int) { b, j := withVal(a, v); combo(id, x, y, w, b, j) }
func comboNum(id int, old int) int {
	h := prefControls[id]
	n := selection(id)
	if n < 0 {
		return old
	}
	l := int(call(sendMessage, h, 0x149, i(n), 0))
	if l < 0 || l > 50 {
		return old
	}
	b := make([]uint16, l+1)
	call(sendMessage, h, 0x148, i(n), uintptr(unsafe.Pointer(&b[0])))
	v, e := strconv.Atoi(syscall.UTF16ToString(b))
	if e != nil {
		return old
	}
	return v
}
func readPage() {
	switch prefPage {
	case 0:
		prefDraft.TrayClick = chk(10)
		prefDraft.StartWithWindows = chk(11)
	case 1:
		prefDraft.AutoDetect = chk(20)
		prefDraft.Loupe = chk(21)
		prefDraft.History = chk(22)
		sc := []int{0, 100, 125, 150, 175, 200}
		if n := selection(23); n >= 0 && n < len(sc) {
			prefDraft.ToolbarScale = sc[n]
		}
		prefDraft.DefaultWidth = comboNum(24, prefDraft.DefaultWidth)
		prefDraft.DefaultTextSize = comboNum(25, prefDraft.DefaultTextSize)
		prefDraft.DelaySeconds = comboNum(26, prefDraft.DelaySeconds)
		prefDraft.DetectControls = chk(27)
		prefDraft.MaskOpacity = comboNum(28, prefDraft.MaskOpacity)
		prefDraft.PickerRGB = chk(29)
		prefDraft.PickerHints = chk(32)
	case 2:
		prefDraft.Backup = chk(30)
		prefDraft.PinOpacity = comboNum(31, prefDraft.PinOpacity)
	case 4:
		prefDraft.AutoSave = chk(40)
		prefDraft.SaveDir = strings.TrimSpace(ctlText(41))
		if n := selection(42); n >= 0 && n <= 2 {
			prefDraft.SaveFormat = n
		}
	}
}
func clearPrefChildren() {
	for _, h := range prefChildren {
		call(destroyWindow, h)
	}
	prefChildren = nil
	prefControls = map[int]uintptr{}
	prefLabels = map[uintptr]uintptr{}
	prefStatus = 0
	prefHover = 0
	prefCachedPages = [6][]uintptr{}
	prefShellReady = false
	prefShownPage = -1
	prefStatusText = ""
	prefApplyState = -1
	prefAboutKeys = 0
	prefGroupStatus = 0
	prefStartupStatus = 0
}
func buildPref() {
	prefBuilding = true
	defer func() { prefBuilding = false; updatePrefStatus() }()
	if !prefShellReady {
		for n, t := range prefTabs {
			btn(t, prefTab+n, 12, 83+n*43, 140, 37)
		}
		btn("恢复默认", prefReset, 196, 520, 112, 36)
		btn("确定", prefOK, 458, 520, 86, 36)
		btn("取消", prefCancel, 552, 520, 86, 36)
		btn("应用", prefApply, 646, 520, 86, 36)
		prefStatus = styledLabel("", 196, 566, 536, 19, prefSmallFont, prefMuted)
		prefShellReady = true
	}
	if prefCachedPages[prefPage] == nil {
		start := len(prefChildren)
		prefCreateHidden = true
		createPrefPage()
		prefCreateHidden = false
		prefCachedPages[prefPage] = append([]uintptr(nil), prefChildren[start:]...)
	}
	if prefShownPage != prefPage {
		old := prefShownPage
		if old >= 0 {
			if f := call(p(u, "GetFocus")); f != 0 {
				for _, h := range prefCachedPages[old] {
					if h == f || call(p(u, "IsChild"), h, f) != 0 {
						call(setFocus, prefControls[prefTab+prefPage])
						break
					}
				}
			}
		}
		var hide []uintptr
		if old >= 0 {
			hide = prefCachedPages[old]
		}
		switchPrefWindows(hide, prefCachedPages[prefPage])
		prefShownPage = prefPage
		prefHover = 0
		if old >= 0 {
			call(invalidate, prefControls[prefTab+old], 0, 0)
		}
		call(invalidate, prefControls[prefTab+prefPage], 0, 0)
		r := pr(165, 0, 595, 503)
		call(invalidate, prefH, uintptr(unsafe.Pointer(&r)), 0)
	}
	if prefPage == 3 {
		for n := range hotNames {
			setCtl(prefRecord+n, prefHotLabel(n))
		}
	}
	if prefPage == 5 && prefAboutKeys != 0 {
		call(p(u, "SetWindowTextW"), prefAboutKeys, str("截图："+hotLabel(prefDraft.keys()[0])+"    贴图："+hotLabel(prefDraft.keys()[1])))
	}
	if prefPage == 2 {
		refreshPrefPinStatus()
	}
	if prefPage == 0 {
		refreshStartupStatus()
	}
}
func switchPrefWindows(hide, show []uintptr) {
	batch := call(p(u, "BeginDeferWindowPos"), i(len(hide)+len(show)))
	if batch != 0 {
		for _, group := range []struct {
			windows []uintptr
			flag    uintptr
		}{{hide, 0x80}, {show, 0x40}} {
			for _, h := range group.windows {
				batch = call(p(u, "DeferWindowPos"), batch, h, 0, 0, 0, 0, 0, 0x217|group.flag)
				if batch == 0 {
					break
				}
			}
			if batch == 0 {
				break
			}
		}
		if batch != 0 && call(p(u, "EndDeferWindowPos"), batch) != 0 {
			return
		}
	}
	for _, h := range hide {
		call(showWindow, h, 0)
	}
	for _, h := range show {
		call(showWindow, h, 4)
	}
}
func createPrefPage() {
	titles := []string{"常规", "截图与标注", "贴图", "快捷键", "图片输出", "关于 SnipDesk"}
	descriptions := []string{"管理应用启动、托盘行为与本地配置。", "调整截图识别、标注工具和显示效果。", "设置新建贴图的显示与备份行为。", "点击快捷键框，直接按下想要绑定的组合键。", "自定义截图保存方式和默认文件格式。", "轻量、离线的 Windows 截图与贴图工具。"}
	styledLabel(titles[prefPage], 196, 22, 550, 36, prefTitleFont, prefInk)
	hint(descriptions[prefPage], 196, 65, 550, 26)
	switch prefPage {
	case 0:
		heading("启动与托盘", 196, 109, 530)
		check("随 Windows 登录自动启动（当前用户）", 11, 144, prefDraft.StartWithWindows)
		check("单击系统托盘图标开始截图", 10, 175, prefDraft.TrayClick)
		prefStartupStatus = styledLabel("", 196, 207, 536, 34, prefSmallFont, prefMuted)
		btn("修复启动项", prefRepairStartup, 196, 246, 146, 32)
		btn("Windows 启动设置", prefWindowsStartup, 358, 246, 190, 32)
		btn("启动诊断", prefStartupDiagnostic, 562, 246, 166, 32)
		heading("本地配置", 196, 291, 530)
		hint("配置文件存储位置", 196, 319, 530, 22)
		label(dataDir(), 196, 344, 536, 34)
		btn("打开配置目录", prefDir, 196, 380, 146, 32)
		heading("其他操作", 196, 420, 530)
		btn("打开图片", prefOpenImage, 196, 457, 146, 34)
		btn("截图历史", prefHistory, 358, 457, 146, 34)
		btn("延迟截图", prefDelayCapture, 520, 457, 146, 34)

	case 1:
		heading("截图行为", 196, 105, 536)
		check("自动识别窗口", 20, 133, prefDraft.AutoDetect)
		check("自动识别传统控件", 27, 162, prefDraft.DetectControls)
		check("无标注工具时自动取色（Alt 手动唤出）", 21, 191, prefDraft.Loupe)
		check("保留本次运行截图历史", 22, 220, prefDraft.History)
		heading("显示与标注", 196, 250, 536)
		j := 0
		for n, v := range []int{0, 100, 125, 150, 175, 200} {
			if prefDraft.ToolbarScale == v {
				j = n
			}
		}
		label("工具栏缩放", 196, 274, 260, 25)
		combo(23, 496, 274, 236, []string{"自动（跟随屏幕）", "100%", "125%", "150%", "175%", "200%"}, j)
		label("默认标注线宽（px）", 196, 310, 260, 25)
		numCombo(24, 496, 310, 236, widths, prefDraft.DefaultWidth)
		label("默认文字字号（px）", 196, 346, 260, 25)
		numCombo(25, 496, 346, 236, sizes, prefDraft.DefaultTextSize)
		label("延迟截图（秒）", 196, 382, 260, 25)
		numCombo(26, 496, 382, 236, delays, prefDraft.DelaySeconds)
		label("选区外遮罩不透明度（%）", 196, 418, 290, 25)
		numCombo(28, 496, 418, 236, []string{"0", "10", "20", "30", "40", "50", "54", "60", "70", "80", "90"}, prefDraft.MaskOpacity)
		check("取色默认使用 RGB 格式", 29, 448, prefDraft.PickerRGB)
		check("放大镜显示操作提示", 32, 475, prefDraft.PickerHints)
	case 2:
		heading("显示", 196, 109, 536)
		label("新建贴图不透明度（%）", 196, 151, 290, 26)
		numCombo(31, 496, 145, 236, opacity, prefDraft.PinOpacity)
		heading("备份与恢复", 196, 221, 536)
		check("退出时备份贴图，启动时恢复", 30, 258, prefDraft.Backup)
		btn("备份贴图", prefBackup, 196, 296, 150, 33)
		btn("恢复贴图", prefRestore, 358, 296, 150, 33)
		heading("贴图管理", 196, 351, 536)
		prefGroupStatus = styledLabel("", 196, 382, 536, 24, prefSmallFont, prefMuted)
		btn("切换分组", prefGroupPick, 196, 413, 150, 33)
		btn("解除鼠标穿透", prefUnlock, 358, 413, 164, 33)
		btn("关闭所有贴图", prefClosePins, 534, 413, 198, 33)
		hint("备份与恢复仅影响本机贴图文件。", 196, 455, 536, 23)
		if pinRestoreWarning != "" {
			hint("自动恢复不完整，已暂停自动覆盖原备份。", 196, 477, 536, 24)
		}
	case 3:
		heading("操作", 196, 107, 244)
		styledLabel("快捷键", 456, 107, 190, 24, prefStrongFont, prefMuted)
		for n, t := range hotNames {
			y := 139 + n*43
			label(t, 196, y+8, 258, 26)
			btn(prefHotLabel(n), prefRecord+n, 456, y, 200, 34)
			btn("清除", prefClear+n, 666, y, 66, 34)
		}
		hint("Esc 取消 · Backspace 清除 · F12 系统保留", 196, 459, 375, 30)
		btn("重试注册", prefRetryKeys, 600, 454, 132, 34)
	case 4:
		heading("保存行为", 196, 109, 536)
		check("完成截图时自动保存图片", 40, 145, prefDraft.AutoSave)
		label("保存格式", 196, 191, 200, 26)
		combo(42, 496, 185, 236, []string{"PNG（无损）", "JPEG（质量 95）", "BMP"}, prefDraft.SaveFormat)
		heading("保存位置", 196, 254, 536)
		hint("快速保存与自动保存目录（留空使用默认目录）", 196, 290, 536, 24)
		edit(41, 196, 320, 422, prefDraft.SaveDir)
		btn("打开目录", prefOutDir, 628, 320, 104, 32)
		hint("默认：用户图片目录 / SnipDesk", 196, 365, 536, 25)
		hint("Ctrl+S 手动保存时仍可选择其他格式。", 196, 405, 536, 35)
	case 5:
		styledLabel("SnipDesk 46.0", 196, 119, 536, 42, prefTitleFont, prefInk)
		label("Windows 截图与贴图工具", 196, 169, 536, 26)
		hint("原生 Win32 · 绿色免安装 · 本地运行", 196, 203, 536, 28)
		heading("快捷操作", 196, 265, 536)
		prefAboutKeys = styledLabel("", 196, 304, 536, 30, prefFont, prefInk)
		hint("参考 Snipaste 的操作方式独立实现。截图与配置保存在本机，不上传数据。", 196, 348, 536, 65)
		btn("使用说明", prefHelp, 196, 426, 146, 34)
	}
}

func updatePrefStatus() {
	if prefBuilding || prefH == 0 {
		return
	}
	readPage()
	dirty := prefDraft != settings
	status := "设置已保存"
	if dirty {
		status = "有未应用的更改"
	}
	if !dirty && mainH != 0 && len(missingHotkeys(settings, registeredKeys)) > 0 {
		status = "部分快捷键未注册，可在控制页修改或清除"
	}
	if !dirty && prefStartupIssue {
		status = "开机启动需要检查，请查看常规页"
	}
	if recording >= 0 {
		status = "正在录制快捷键，按 Esc 取消"
	}
	if prefStatus != 0 && status != prefStatusText {
		prefStatusText = status
		call(p(u, "SetWindowTextW"), prefStatus, str(status))
	}
	if h := prefControls[prefApply]; h != 0 {
		var enabled uintptr
		if (dirty || prefStartupIssue) && recording < 0 {
			enabled = 1
		}
		if prefApplyState != int(enabled) {
			prefApplyState = int(enabled)
			call(p(u, "EnableWindow"), h, enabled)
		}
	}
}
func prefAlert(t string) { call(messageBox, prefH, str(t), str("首选项"), 0x30) }
func endRecording() {
	if recording < 0 {
		return
	}
	recording = -1
	_ = restoreKeys()
	for j := range hotNames {
		setCtl(prefRecord+j, prefHotLabel(j))
	}
	updatePrefStatus()
}
func recordMessage(m MSG) bool {
	if prefH == 0 || recording < 0 {
		return false
	}
	if m.Message != WM_KEYDOWN && m.Message != 0x104 && !(m.Message == 0x101 && m.W == 44) {
		return false
	}
	if m.H != prefH && call(p(u, "IsChild"), prefH, m.H) == 0 {
		return false
	}
	key := int(m.W)
	switch key {
	case 16, 17, 18, 91, 92, 160, 161, 162, 163, 164, 165:
		return true
	case 27:
		endRecording()
		return true
	case 8:
		prefDraft.setHot(recording, Hotkey{})
		endRecording()
		return true
	}
	mod := 0
	for _, v := range []struct{ key, bit int }{{17, 2}, {18, 1}, {16, 4}, {91, 8}, {92, 8}} {
		if call(getKeyState, i(v.key))&0x8000 != 0 {
			mod |= v.bit
		}
	}
	h := Hotkey{key, mod}
	if !validHot(h) {
		setCtl(prefRecord+recording, "无效，请重新按键")
		return true
	}
	prefDraft.setHot(recording, h)
	endRecording()
	return true
}
func prefProc(h, m, w, l uintptr) uintptr {
	switch m {
	case WM_COMMAND:
		if prefBuilding {
			return 0
		}
		if hi(w) != 0 { // edit changes / combo selections
			if hi(w) == 0x300 || hi(w) == 1 {
				updatePrefStatus()
			}
			return 0
		}
		id := lo(w)
		if recording >= 0 {
			endRecording()
		}
		switch {
		case id >= prefTab && id < prefTab+len(prefTabs):
			if prefPage != id-prefTab {
				readPage()
				prefPage = id - prefTab
				buildPref()
			}
		case id >= prefRecord && id < prefRecord+hotCount:
			recording = id - prefRecord
			unregisterKeys()
			setCtl(id, "请按快捷键（Esc 取消）")
			call(setFocus, prefControls[id])
		case id >= prefClear && id < prefClear+hotCount:
			n := id - prefClear
			prefDraft.setHot(n, Hotkey{})
			setCtl(prefRecord+n, "未设置")
		case id == prefOK || id == prefApply:
			readPage()
			if prefDraft == settings && !prefStartupIssue {
				if id == prefOK {
					call(destroyWindow, h)
				}
				return 0
			}
			if e := commitPrefs(prefDraft); e != nil {
				prefAlert(e.Error())
			} else if id == prefOK {
				call(destroyWindow, h)
			} else {
				prefDraft = settings
				refreshStartupStatus()
				buildPref()
			}
		case id == prefCancel:
			call(destroyWindow, h)
		case id == prefReset:
			if call(messageBox, h, str("恢复所有设置为默认值？点击确定后才会生效。"), str("首选项"), 0x24) == 6 {
				prefDraft = defaults()
				prefBuilding = true
				clearPrefChildren()
				buildPref()
			}
		case id == prefRepairStartup:
			readPage()
			prefDraft.StartWithWindows = true
			call(sendMessage, prefControls[11], 0xf1, 1, 0)
			s := settings
			s.StartWithWindows = true
			if e := commitPrefsMode(s, true); e != nil {
				prefDraft.StartWithWindows = settings.StartWithWindows
				call(sendMessage, prefControls[11], 0xf1, func() uintptr {
					if settings.StartWithWindows {
						return 1
					}
					return 0
				}(), 0)
				prefAlert(e.Error())
			} else {
				status, issue := startupStatus()
				if issue {
					prefAlert(status)
				} else {
					prefAlert(status + "。请注销并重新登录 Windows 验证。")
				}
			}
			refreshStartupStatus()
		case id == prefStartupDiagnostic:
			path, e := saveStartupDiagnostic()
			if e != nil {
				prefAlert("诊断报告保存失败：" + e.Error())
			} else if call(p(sh, "ShellExecuteW"), h, str("open"), str(path), 0, 0, 1) <= 32 {
				prefAlert("诊断报告已保存：" + path)
			}
		case id == prefWindowsStartup:
			if call(p(sh, "ShellExecuteW"), h, str("open"), str("ms-settings:startupapps"), 0, 0, 1) <= 32 {
				prefAlert("请打开 Windows 设置 → 应用 → 启动，启用 SnipDesk。")
			}
		case id == prefBackup:
			if len(pins) == 0 {
				prefAlert("当前没有贴图，未覆盖原备份。")
			} else if call(messageBox, h, str("备份当前全部贴图？这将替换已有备份。"), str("贴图备份"), 0x24) == 6 {
				if e := backupPins(); e != nil {
					prefAlert(e.Error())
				} else {
					prefAlert("贴图备份完成。")
				}
			}
		case id == prefRestore:
			if len(pins) > 0 {
				prefAlert("请先关闭现有贴图，再恢复备份。")
			} else {
				if e := restorePins(); e != nil {
					if !os.IsNotExist(e) {
						pinRestoreWarning = e.Error() + "；已暂停自动覆盖备份。"
					}
					prefAlert(e.Error())
				} else {
					prefAlert(fmt.Sprintf("贴图恢复完成，共 %d 张。", len(pins)))
				}
				refreshPrefPinStatus()
			}
		case id == prefUnlock:
			for hw, pin := range pins {
				clickThrough(hw, pin, false)
			}
		case id == prefClosePins:
			if len(pins) > 0 && call(messageBox, h, str("关闭所有贴图？未备份的贴图将丢失。"), str("贴图管理"), 0x24) == 6 {
				for hw := range pins {
					call(destroyWindow, hw)
				}
				refreshPrefPinStatus()
			}
		case id == prefGroupPick:
			groupMenuFor(h)
			refreshPrefPinStatus()
		case id == prefRetryKeys:
			_ = registerKeys(settings, false)
			for n := range hotNames {
				setCtl(prefRecord+n, prefHotLabel(n))
			}
		case id == prefOpenImage || id == prefHistory || id == prefDelayCapture:
			readPage()
			if prefDraft != settings {
				if call(messageBox, h, str("有未应用的设置，是否保存并继续？"), str("首选项"), 0x24) != 6 {
					return 0
				}
				if e := commitPrefs(prefDraft); e != nil {
					prefAlert(e.Error())
					return 0
				}
			}
			call(destroyWindow, h)
			switch id {
			case prefOpenImage:
				openImageFile()
			case prefHistory:
				historyMenu()
			case prefDelayCapture:
				call(setTimer, mainH, 11, i(settings.DelaySeconds*1000), 0)
			}
			return 0
		case id == prefHelp:
			call(messageBox, h, str(snipHelp), str("使用说明"), 0x40)
		case id == prefDir:
			if e := os.MkdirAll(dataDir(), 0700); e != nil {
				prefAlert(e.Error())
			} else {
				if call(p(sh, "ShellExecuteW"), h, str("open"), str(dataDir()), 0, 0, 1) <= 32 {
					prefAlert("无法打开配置目录")
				}
			}
		case id == prefOutDir:
			d := strings.TrimSpace(ctlText(41))
			if d == "" {
				home, _ := os.UserHomeDir()
				d = filepath.Join(home, "Pictures", "SnipDesk")
			}
			if !filepath.IsAbs(d) {
				prefAlert("请输入绝对路径")
			} else if e := os.MkdirAll(d, 0700); e != nil {
				prefAlert(e.Error())
			} else {
				if call(p(sh, "ShellExecuteW"), h, str("open"), str(d), 0, 0, 1) <= 32 {
					prefAlert("无法打开保存目录")
				}
			}
		}
		updatePrefStatus()
		return 0
	case 0x1c, 6:
		if w&0xffff != 0 && prefPage == 0 {
			refreshStartupStatus()
			updatePrefStatus()
		}
		if w&0xffff == 0 && recording >= 0 {
			endRecording()
		}
	case WM_CLOSE:
		call(destroyWindow, h)
		return 0
	case WM_DESTROY:
		if recording >= 0 {
			endRecording()
		}
		prefBuilding = true
		clearPrefChildren()
		prefH = 0
		freePrefTheme()
		prefBuilding = false
		return 0
	case 0x2b: // WM_DRAWITEM
		if l != 0 && drawPrefButton((*prefDrawItem)(unsafe.Pointer(l))) {
			return 1
		}
	case 0x138, 0x135, 0x133, 0x134: // static, button, edit, listbox colors
		c := prefInk
		if v, ok := prefLabels[l]; ok {
			c = v
		}
		call(setTextColor, w, c)
		call(p(g, "SetBkColor"), w, prefWhite)
		return prefWhiteBrush
	case WM_ERASEBKGND:
		return 1 // paint once in WM_PAINT
	case WM_PAINT:
		var ps Paint
		dc := call(beginPaint, h, uintptr(unsafe.Pointer(&ps)))
		paintPrefBuffered(h, dc)
		call(endPaint, h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x02e0: // WM_DPICHANGED
		if !prefBuilding && h == prefH {
			if recording >= 0 {
				endRecording()
			}
			readPage()
			work := prefWorkArea(h)
			var suggested Rect
			if l != 0 {
				suggested = *(*Rect)(unsafe.Pointer(l))
				work = prefWorkAreaRect(suggested)
			}
			prefScale = fitPrefScale(lo(w), work)
			prefBuilding = true
			clearPrefChildren()
			freePrefTheme()
			initPrefTheme()
			ww, hh := prefWindowSize()
			x, y := centerPref(work, ww, hh)
			if l != 0 {
				x = clamp(int(suggested.L), int(work.L), max(int(work.L), int(work.R)-ww))
				y = clamp(int(suggested.T), int(work.T), max(int(work.T), int(work.B)-hh))
			}
			call(setWindowPos, h, 0, i(x), i(y), i(ww), i(hh), 0x14)
			buildPref()
		}
		return 0
	}
	return call(defWindow, h, m, w, l)
}
func preferences() {
	if prefH != 0 {
		call(showWindow, prefH, 5)
		call(setForeground, prefH)
		return
	}
	if overlay != 0 || saving || longShot != nil {
		return
	}
	prefDraft = settings
	prefStartupIssue = false
	prefPage = 0
	recording = -1
	work := prefWorkArea(0)
	dpi := 96
	if f := p(u, "GetDpiForSystem"); f.Find() == nil {
		dpi = int(call(f))
	}
	prefScale = fitPrefScale(dpi, work)
	initPrefTheme()
	ww, hh := prefWindowSize()
	x, y := centerPref(work, ww, hh)
	prefH = call(createWindow, 0, str("SnipDeskPreferences"), str("SnipDesk · 首选项"), 0x02ca0000, i(x), i(y), i(ww), i(hh), 0, 0, inst, 0) // WS_CLIPCHILDREN

	if prefH == 0 {
		freePrefTheme()
		alert("无法打开首选项")
		return
	}
	buildPref()
	call(showWindow, prefH, 5)
	call(setForeground, prefH)
}
func togglePins() {
	for _, p := range pins {
		if p.Group == currentGroup && !p.Hidden {
			hideGroup()
			return
		}
	}
	showGroup()
}
func toggleThrough() {
	on := false
	for _, p := range pins {
		if p.Group == currentGroup && !p.Through {
			on = true
			break
		}
	}
	for h, p := range pins {
		if p.Group == currentGroup {
			clickThrough(h, p, on)
		}
	}
}

func refreshStartupStatus() {
	if prefStartupStatus == 0 {
		return
	}
	t, b := prefStartupStatusProvider()
	prefStartupIssue = b
	call(p(u, "SetWindowTextW"), prefStartupStatus, str(t))
}

func refreshPrefPinStatus() {
	if prefGroupStatus != 0 {
		t := fmt.Sprintf("当前第 %d 组 · 共 %d 张贴图", currentGroup, len(pins))
		if pinRestoreWarning != "" {
			t += " · 备份异常"
		}
		call(p(u, "SetWindowTextW"), prefGroupStatus, str(t))
	}
}

// Hover updates only on actual pointer entry/exit, not a repeating UI timer.
func prefButtonProc(h, m, w, l uintptr) uintptr {
	old := prefOldButtonProc[h]
	if old == 0 {
		return call(defWindow, h, m, w, l)
	}
	switch m {
	case WM_MOUSEMOVE:
		if prefHover != h {
			prev := prefHover
			prefHover = h
			if prev != 0 {
				call(invalidate, prev, 0, 0)
			}
			call(invalidate, h, 0, 0)
			t := struct {
				Size, Flags uint32
				H           uintptr
				Hover       uint32
			}{Flags: 2, H: h}
			t.Size = uint32(unsafe.Sizeof(t))
			call(p(u, "TrackMouseEvent"), uintptr(unsafe.Pointer(&t)))
		}
	case 0x02a3, 0x18: // WM_MOUSELEAVE, WM_SHOWWINDOW
		if prefHover == h && (m == 0x02a3 || w == 0) {
			prefHover = 0
			call(invalidate, h, 0, 0)
		}
	case 0x82: // WM_NCDESTROY
		delete(prefOldButtonProc, h)
		if prefHover == h {
			prefHover = 0
		}
	}
	return call(callWndProc, old, h, m, w, l)
}
