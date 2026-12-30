package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Read-only access probes: request a handle with the specific permission,
// then close it immediately. No registry values or startup files are changed.
func probeStartupDirectory(path string) error {
	n, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return e
	}
	const fileAddFile = 2
	const backupSemantics = 0x02000000
	h, e := syscall.CreateFile(n, fileAddFile, 7, nil, syscall.OPEN_EXISTING, backupSemantics, 0)
	if e != nil {
		return e
	}
	return syscall.CloseHandle(h)
}
func probeStartupRegistry(access uint32) error {
	k, _ := syscall.UTF16PtrFromString(runKey)
	var h syscall.Handle
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, access, &h); e != nil {
		return e
	}
	return syscall.RegCloseKey(h)
}
func startupDiagnostic() string {
	var b strings.Builder
	fmt.Fprintln(&b, "SnipDesk 39.0 启动权限诊断（只读，不注册启动项）")
	fmt.Fprintln(&b, time.Now().Format("2006-01-02 15:04:05"))
	exe, e := os.Executable()
	fmt.Fprintf(&b, "EXE: %s; %v\n", exe, e)
	fmt.Fprintf(&b, "配置启用: %t\n", settings.StartWithWindows)
	status, _ := startupStatus()
	fmt.Fprintln(&b, "实际状态:", status)
	result := func(label string, e error) {
		if e == nil {
			fmt.Fprintln(&b, label+": OK")
		} else {
			fmt.Fprintf(&b, "%s: %v\n", label, e)
		}
	}
	path, e := startupLinkPath()
	if e != nil {
		result("启动文件夹定位", e)
	} else {
		fmt.Fprintln(&b, "启动文件夹:", filepath.Dir(path))
		result("目录 FILE_ADD_FILE 权限", probeStartupDirectory(filepath.Dir(path)))
	}
	result("Run 注册表 KEY_QUERY_VALUE 权限", probeStartupRegistry(syscall.KEY_QUERY_VALUE))
	result("Run 注册表 KEY_SET_VALUE 权限", probeStartupRegistry(syscall.KEY_SET_VALUE))
	rd, re := startupDisabled()
	fmt.Fprintf(&b, "Run 禁用状态: %t; %v\n", rd, re)
	fd, fe := startupApproval(approvedFolderKey, "SnipDesk.lnk")
	fmt.Fprintf(&b, "StartupFolder 禁用状态: %t; %v\n", fd, fe)
	fmt.Fprintln(&b, "注意：权限探测成功不代表实际写入一定被允许，终端安全软件仍可能拦截。若拒绝访问，请联系管理员核查 ACL、组策略及安全软件日志。")
	return b.String()
}
func saveStartupDiagnostic() (string, error) {
	path := filepath.Join(dataDir(), "startup-diagnostic.txt")
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return "", e
	}
	e := os.WriteFile(path, append([]byte{0xef, 0xbb, 0xbf}, []byte(startupDiagnostic())...), 0600)
	return path, e
}
