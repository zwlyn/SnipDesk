package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsStartupShortcutRoundTrip(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "中文 启动.lnk")
	for n := 0; n < 2; n++ {
		if e = writeStartupLink(path, exe); e != nil {
			t.Fatal(e)
		}
		target, args, e := readStartupLink(path)
		if e != nil || !strings.EqualFold(target, exe) || args != "--startup" {
			t.Fatalf("%q %q %v", target, args, e)
		}
	}
	if e = removeStartupLink(path); e != nil {
		t.Fatal(e)
	}
	if e = removeStartupLink(path); e != nil {
		t.Fatal(e)
	}
}
