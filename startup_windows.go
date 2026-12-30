package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

var adv = syscall.NewLazyDLL("advapi32.dll")

func startupValue() (string, error) {
	var h syscall.Handle
	k, _ := syscall.UTF16PtrFromString(runKey)
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_QUERY_VALUE, &h); e != nil {
		if e == syscall.ERROR_FILE_NOT_FOUND {
			return "", nil
		}
		return "", e
	}
	defer syscall.RegCloseKey(h)
	n, _ := syscall.UTF16PtrFromString("SnipDesk")
	var sz, typ uint32
	e := syscall.RegQueryValueEx(h, n, nil, &typ, nil, &sz)
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if typ != 1 || sz > 65536 || sz < 2 {
		return "", fmt.Errorf("SnipDesk 开机启动项格式异常")
	}
	buf := make([]uint16, (sz+1)/2)
	if e = syscall.RegQueryValueEx(h, n, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &sz); e != nil {
		return "", e
	}
	return syscall.UTF16ToString(buf), nil
}
func setStartupValue(value string) error {
	var h syscall.Handle
	k, _ := syscall.UTF16PtrFromString(runKey)
	// Existing keys need only KEY_SET_VALUE; do not ask to create a key
	// unless Windows reports that the key is missing.
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_SET_VALUE, &h)
	if e == syscall.ERROR_FILE_NOT_FOUND {
		if value == "" {
			return nil
		}
		r, _, _ := p(adv, "RegCreateKeyExW").Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(k)), 0, 0, 0, syscall.KEY_SET_VALUE, 0, uintptr(unsafe.Pointer(&h)), 0)
		if r != 0 {
			return fmt.Errorf("创建 Run 注册表项：%w", syscall.Errno(r))
		}
	} else if e != nil {
		return fmt.Errorf("打开 Run 注册表项（KEY_SET_VALUE）：%w", e)
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString("SnipDesk")
	if value == "" {
		r, _, _ := p(adv, "RegDeleteValueW").Call(uintptr(h), uintptr(unsafe.Pointer(name)))
		if r != 0 && r != 2 {
			return fmt.Errorf("删除 SnipDesk 启动值：%w", syscall.Errno(r))
		}
	} else {
		v, e := syscall.UTF16FromString(value)
		if e != nil {
			return e
		}
		r, _, _ := p(adv, "RegSetValueExW").Call(uintptr(h), uintptr(unsafe.Pointer(name)), 0, 1, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
		if r != 0 {
			return fmt.Errorf("写入 SnipDesk 启动值：%w", syscall.Errno(r))
		}
	}
	actual, e := startupValue()
	if e != nil {
		return e
	}
	if actual != value {
		return fmt.Errorf("开机启动项写入后校验失败")
	}
	return nil
}
func startupCommand() (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	if _, e = os.Stat(exe); e != nil {
		return "", e
	}
	cmd := `"` + exe + `" --startup`
	if len(syscall.StringToUTF16(cmd))-1 > 260 {
		return "", fmt.Errorf("程序路径过长，请将 EXE 移到较短的固定目录")
	}
	return cmd, nil
}

// StartupApproved is an Explorer status hint, not an authorization mechanism.
// Never change it silently: the user's Windows startup-app choice is respected.
func startupApproval(key, name string) (bool, error) {
	var h syscall.Handle
	k, _ := syscall.UTF16PtrFromString(key)
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_QUERY_VALUE, &h); e != nil {
		if e == syscall.ERROR_FILE_NOT_FOUND {
			return false, nil
		}
		return false, e
	}
	defer syscall.RegCloseKey(h)
	n, _ := syscall.UTF16PtrFromString(name)
	var sz, typ uint32
	e := syscall.RegQueryValueEx(h, n, nil, &typ, nil, &sz)
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if typ != 3 || sz < 4 || sz > 4096 {
		return false, fmt.Errorf("Windows 启动状态格式未知")
	}
	b := make([]byte, sz)
	if e = syscall.RegQueryValueEx(h, n, nil, &typ, &b[0], &sz); e != nil {
		return false, e
	}
	return startupApprovalByte(b[0])
}
func startupDisabled() (bool, error) { return startupApproval(approvedKey, "SnipDesk") }

const approvedFolderKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\StartupFolder`

func startupStatus() (string, bool) {
	st, e := readStartupSnapshot()
	if e != nil {
		return "无法读取启动项：" + e.Error(), true
	}
	if !settings.StartWithWindows {
		if st.run != "" || st.link != nil {
			return "配置未启用，但仍有启动项；请应用设置清除", true
		}
		return "未启用开机启动", false
	}
	if st.run == "" && st.link == nil {
		return "启动项不存在，请点击修复", true
	}
	if st.run != "" && st.link != nil {
		return "存在重复启动项，请点击修复", true
	}
	exe, e := os.Executable()
	if e != nil {
		return "无法获取当前 EXE 路径", true
	}
	var actual, expected, kind string
	var disabled bool
	if st.link != nil {
		target, args, err := readStartupLink(st.path)
		if err != nil {
			return "启动快捷方式损坏，请点击修复", true
		}
		actual = target + "|" + args
		expected = exe + "|--startup"
		kind = "启动文件夹"
		disabled, e = startupApproval(approvedFolderKey, "SnipDesk.lnk")
	} else {
		actual = st.run
		expected, e = startupCommand()
		if e != nil {
			return "启动路径过长，请点击修复", true
		}
		kind = "注册表"
		disabled, e = startupDisabled()
	}
	msg, issue := describeStartup(true, actual, expected, disabled, e != nil)
	if !issue {
		msg = "已注册（" + kind + "）；登录后自动启动"
	}
	return msg, issue
}

// Only refresh an existing, opted-in entry. Never change system approval.
func migrateStartupPath() {
	if !settings.StartWithWindows || isStartupLaunch() {
		return
	}
	st, e := readStartupSnapshot()
	if e != nil {
		return
	}
	if st.link != nil && st.run == "" {
		exe, e := os.Executable()
		if e != nil {
			return
		}
		target, args, e := readStartupLink(st.path)
		if e == nil && (!strings.EqualFold(target, exe) || args != "--startup") {
			if e = writeStartupLink(st.path, exe); e != nil {
				startupTrace("升级启动路径失败: " + e.Error())
			}
		}
	} else if st.run != "" && st.link == nil {
		cmd, e := startupCommand()
		if e == nil && !sameStartupCommand(st.run, cmd) {
			if e = setStartupValue(cmd); e != nil {
				startupTrace("升级启动路径失败: " + e.Error())
			}
		}
	}
}

func startupTrace(message string) {
	if os.MkdirAll(dataDir(), 0700) != nil {
		return
	}
	path := filepath.Join(dataDir(), "startup.log")
	if fi, e := os.Stat(path); e == nil && fi.Size() > 128*1024 {
		_ = os.Remove(path)
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintln(f, time.Now().Format("2006-01-02 15:04:05"), message)
}
func isStartupLaunch() bool {
	for _, a := range os.Args[1:] {
		if a == "--startup" {
			return true
		}
	}
	return false
}
