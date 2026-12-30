package main

import (
	"fmt"
	"strings"
)

func sameStartupCommand(a, b string) bool { return strings.EqualFold(a, b) }
func describeStartup(wanted bool, actual, expected string, disabled, unknown bool) (string, bool) {
	if actual == "" {
		if wanted {
			return "启动项不存在，请点击修复", true
		}
		return "未启用开机启动", false
	}
	if !wanted {
		return "配置未启用，但 Windows 仍有启动项；请应用设置以清除", true
	}
	if !sameStartupCommand(actual, expected) {
		return "启动项指向旧版本或旧路径，请点击修复", true
	}
	if unknown {
		return "已注册，无法确认 Windows 启用状态", true
	}
	if disabled {
		return "已注册，但 Windows 禁用了启动项，请在系统设置中启用", true
	}
	return "已注册当前 EXE（登录 Windows 后启动）", false
}

// Explorer approval values observed for Run and StartupFolder. Unknown values
// must not be interpreted as permission to migrate an entry.
func startupApprovalByte(b byte) (bool, error) {
	switch b {
	case 2, 6:
		return false, nil
	case 3, 7:
		return true, nil
	default:
		return false, fmt.Errorf("未知 Windows 启动状态 0x%02X", b)
	}
}

// New registrations use StartupFolder. Existing Run entries stay in place
// unless the user explicitly repairs them. Never switch a disabled entry.
func chooseStartupFolder(hasRun, hasLink, repair, runDisabled, folderDisabled bool) bool {
	if hasRun && runDisabled {
		return false
	}
	if hasLink {
		return true
	}
	if hasRun {
		return repair && !folderDisabled
	}
	return true
}

// A failed folder registration may fall back to the documented current-user
// Run key only when no startup link remains and its approval permits it.
// Never bypass a disabled or unknown approval, or create duplicate entries.
func registerStartupFallback(folder, run func() error, mayFallback func() bool, trace func(error)) error {
	if e := folder(); e != nil {
		if !mayFallback() {
			return fmt.Errorf("启动文件夹注册失败：%w", e)
		}
		trace(e)
		if re := run(); re != nil {
			return fmt.Errorf("启动文件夹注册失败：%v；注册表注册失败：%w", e, re)
		}
	}
	return nil
}

func startupFallbackAllowed(hasLink, runDisabled bool, runApprovalErr error) bool {
	return !hasLink && !runDisabled && runApprovalErr == nil
}

// Only an explicit startup change or an explicit repair can touch startup.
// A pre-existing startup issue must not block unrelated preference edits.
func startupChangeRequested(next, old Settings, repair, issue bool) bool {
	return repair || next.StartWithWindows != old.StartWithWindows
}
