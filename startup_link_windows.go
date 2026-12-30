package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// CSIDL_STARTUP | CSIDL_FLAG_DONT_VERIFY resolves the current-user folder
// without attempting to create it during read-only status checks.
func startupLinkPath() (string, error) {
	var buf [260]uint16
	r, _, _ := p(sh, "SHGetFolderPathW").Call(0, 0x4007, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if e := mfHR(r, "读取 Windows 启动文件夹"); e != nil {
		return "", e
	}
	dir := syscall.UTF16ToString(buf[:])
	if dir == "" {
		return "", fmt.Errorf("Windows 启动文件夹为空")
	}
	return filepath.Join(dir, "SnipDesk.lnk"), nil
}

var shellLinkCLSID = mfGuid(0x00021401, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46)
var shellLinkIID = mfGuid(0x000214f9, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46)
var persistFileIID = mfGuid(0x0000010b, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46)

// IShellLinkW / IPersistFile are native Windows components, not external deps.
func withShellLink(fn func(uintptr, uintptr) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := mfOle.NewProc("CoInitializeEx").Call(0, 2)
	if int32(r) >= 0 {
		defer mfOle.NewProc("CoUninitialize").Call()
	} else if uint32(r) != 0x80010106 {
		return mfHR(r, "初始化 Shell Link COM")
	}
	var link, persist uintptr
	r, _, _ = mfOle.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&shellLinkCLSID)), 0, 1, uintptr(unsafe.Pointer(&shellLinkIID)), uintptr(unsafe.Pointer(&link)))
	if e := mfHR(r, "创建 Shell Link"); e != nil {
		return e
	}
	if link == 0 {
		return fmt.Errorf("Shell Link 空对象")
	}
	defer mfRelease(link)
	if e := mfCOM(link, 0, uintptr(unsafe.Pointer(&persistFileIID)), uintptr(unsafe.Pointer(&persist))); e != nil {
		return e
	}
	if persist == 0 {
		return fmt.Errorf("IPersistFile 空对象")
	}
	defer mfRelease(persist)
	return fn(link, persist)
}
func readStartupLink(path string) (string, string, error) {
	var target, args [32768]uint16
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return "", "", e
	}
	e = withShellLink(func(link, persist uintptr) error {
		if e := mfCOM(persist, 5, uintptr(unsafe.Pointer(name)), 0); e != nil {
			return e
		}
		if e := mfCOM(link, 3, uintptr(unsafe.Pointer(&target[0])), uintptr(len(target)), 0, 4); e != nil {
			return e
		}
		return mfCOM(link, 10, uintptr(unsafe.Pointer(&args[0])), uintptr(len(args)))
	})
	runtime.KeepAlive(name)
	return syscall.UTF16ToString(target[:]), syscall.UTF16ToString(args[:]), e
}
func writeStartupLink(path, exe string) error {
	// Create a sibling .lnk, verify its contents, then replace the old entry.
	f, e := os.CreateTemp(filepath.Dir(path), ".snipdesk-*.lnk")
	if e != nil {
		return fmt.Errorf("创建启动目录临时快捷方式：%w", e)
	}
	tmp := f.Name()
	if e = f.Close(); e != nil {
		_ = os.Remove(tmp)
		return e
	}
	defer os.Remove(tmp)
	if e = os.Remove(tmp); e != nil {
		return e
	}
	e = withShellLink(func(link, persist uintptr) error {
		for _, a := range []struct {
			idx   int
			value string
		}{{20, exe}, {9, filepath.Dir(exe)}, {11, "--startup"}, {7, "SnipDesk"}} {
			ptr, e := syscall.UTF16PtrFromString(a.value)
			if e != nil {
				return e
			}
			e = mfCOM(link, a.idx, uintptr(unsafe.Pointer(ptr)))
			runtime.KeepAlive(ptr)
			if e != nil {
				return e
			}
		}
		name, e := syscall.UTF16PtrFromString(tmp)
		if e != nil {
			return e
		}
		e = mfCOM(persist, 6, uintptr(unsafe.Pointer(name)), 1)
		runtime.KeepAlive(name)
		return e
	})
	if e != nil {
		return e
	}
	t, a, e := readStartupLink(tmp)
	if e != nil {
		return e
	}
	if !strings.EqualFold(t, exe) || a != "--startup" {
		return fmt.Errorf("启动快捷方式校验失败: %s %s", t, a)
	}
	if e := os.Rename(tmp, path); e != nil {
		return fmt.Errorf("替换启动快捷方式：%w", e)
	}
	return nil
}

type startupSnapshot struct {
	run, path string
	link      []byte
}

func readStartupSnapshot() (startupSnapshot, error) {
	var s startupSnapshot
	var e error
	s.run, e = startupValue()
	if e != nil {
		return s, e
	}
	s.path, e = startupLinkPath()
	if e != nil {
		return s, e
	}
	f, e := os.Open(s.path)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	defer f.Close()
	s.link, e = io.ReadAll(io.LimitReader(f, 65537))
	if e != nil {
		return s, e
	}
	if len(s.link) > 65536 {
		return s, fmt.Errorf("启动快捷方式文件过大")
	}
	if s.link == nil {
		s.link = []byte{}
	}
	return s, nil
}
func removeStartupLink(path string) error {
	e := os.Remove(path)
	if os.IsNotExist(e) {
		return nil
	}
	return e
}
func restoreStartupSnapshot(s startupSnapshot) error {
	// Only restore resources actually changed. A read-only folder is not
	// a reason to rewrite an unchanged startup shortcut during rollback.
	now, e := readStartupSnapshot()
	if e != nil {
		return fmt.Errorf("无法确认启动项现状：%w", e)
	}
	var le, re error
	if (now.link == nil) != (s.link == nil) || !bytes.Equal(now.link, s.link) {
		if s.link == nil {
			le = removeStartupLink(s.path)
		} else {
			le = writeCompleteFile(s.path, func(w io.Writer) error { _, e := w.Write(s.link); return e })
		}
	}
	if now.run != s.run {
		re = setStartupValue(s.run)
	}
	return preferenceFailure(nil, "恢复快捷方式", le, "恢复注册表", re)
}
func applyStartupSnapshot(s startupSnapshot, wanted, repair bool) error {
	if !wanted {
		if s.run != "" {
			if e := setStartupValue(""); e != nil {
				return e
			}
		}
		if s.link != nil {
			return removeStartupLink(s.path)
		}
		return nil
	}
	rd, re := startupDisabled()
	fd, fe := startupApproval(approvedFolderKey, "SnipDesk.lnk")
	// Respect the user's Windows startup-app settings, including existing
	// disabled approvals. Never silently switch away from a disabled entry.
	if (s.run != "" && rd) || (s.link != nil && fd) || (s.run == "" && s.link == nil && (rd || fd)) {
		return fmt.Errorf("Windows 已禁用 SnipDesk 启动项，请先在 Windows 启动设置中启用")
	}
	if s.run != "" && re != nil {
		return re
	}
	if s.link != nil && fe != nil {
		return fe
	}
	folder := chooseStartupFolder(s.run != "", s.link != nil, repair, rd, fd || fe != nil)
	if s.run == "" && s.link == nil && (fe != nil || re != nil) {
		return fmt.Errorf("无法确认 Windows 启动项状态，请检查系统启动设置：%v", preferenceFailure(nil, "启动文件夹", fe, "注册表", re))
	}
	writeRun := func() error {
		if rd || re != nil {
			return fmt.Errorf("注册表启动项已禁用或状态未知，请检查 Windows 启动设置")
		}
		cmd, e := startupCommand()
		if e != nil {
			return e
		}
		if repair || !sameStartupCommand(s.run, cmd) {
			if e = setStartupValue(cmd); e != nil {
				return e
			}
		}
		if s.link != nil {
			if e = removeStartupLink(s.path); e != nil {
				return e
			}
		}
		startupTrace("启动方式：当前用户 Run 注册表")
		return nil
	}
	if !folder {
		return writeRun()
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if s.link != nil && !repair {
		t, a, e := readStartupLink(s.path)
		if e == nil && strings.EqualFold(t, exe) && a == "--startup" && s.run == "" {
			return nil
		}
	}
	return registerStartupFallback(func() error {
		if e := writeStartupLink(s.path, exe); e != nil {
			return e
		}
		if s.run != "" {
			if e := setStartupValue(""); e != nil {
				return e
			}
		}
		startupTrace("启动方式：当前用户 Startup 文件夹")
		return nil
	}, writeRun, func() bool {
		if !startupFallbackAllowed(s.link != nil, rd, re) {
			return false
		}
		// Recheck on disk: never register both methods after a partial write.
		_, e := os.Lstat(s.path)
		return os.IsNotExist(e)
	}, func(e error) {
		startupTrace("启动文件夹注册失败，尝试 Run 注册表：" + e.Error())
	})
}
func startupSnapshotEqual(a, b startupSnapshot) bool {
	return a.run == b.run && (a.link == nil) == (b.link == nil) && bytes.Equal(a.link, b.link)
}
