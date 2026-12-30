package main

import (
	"errors"
	"strings"
	"testing"
)

func TestStartupStatusCases(t *testing.T) {
	cmd := `"C:\Program Files\SnipDesk\SnipDesk_v31.exe" --startup`
	for _, c := range []struct {
		wanted                   bool
		actual                   string
		disabled, unknown, issue bool
		contains                 string
	}{
		{false, "", false, false, false, "未启用"}, {false, cmd, false, false, true, "仍有启动项"}, {true, "", false, false, true, "不存在"}, {true, `"C:\old.exe"`, false, false, true, "旧版本"}, {true, cmd, true, false, true, "Windows 禁用"}, {true, cmd, false, true, true, "无法确认"}, {true, strings.ToLower(cmd), false, false, false, "已注册当前"},
	} {
		s, b := describeStartup(c.wanted, c.actual, cmd, c.disabled, c.unknown)
		if b != c.issue || !strings.Contains(s, c.contains) {
			t.Fatalf("%+v: %s %v", c, s, b)
		}
	}
}

func TestStartupApprovalByte(t *testing.T) {
	for _, c := range []struct {
		b                 byte
		disabled, unknown bool
	}{{2, false, false}, {6, false, false}, {3, true, false}, {7, true, false}, {0, false, true}, {4, false, true}, {255, false, true}} {
		d, e := startupApprovalByte(c.b)
		if d != c.disabled || (e != nil) != c.unknown {
			t.Fatalf("%+v => %v %v", c, d, e)
		}
	}
}
func TestStartupMethodSelection(t *testing.T) {
	for _, c := range []struct{ run, link, repair, rd, fd, want bool }{{false, false, false, false, false, true}, {true, false, false, false, false, false}, {true, false, true, false, false, true}, {true, false, true, true, false, false}, {true, false, true, false, true, false}, {false, true, false, false, false, true}, {true, true, true, true, false, false}, {true, true, true, false, false, true}} {
		if got := chooseStartupFolder(c.run, c.link, c.repair, c.rd, c.fd); got != c.want {
			t.Fatalf("%+v => %v", c, got)
		}
	}
}

func TestStartupFolderDeniedFallback(t *testing.T) {
	calls := []string{}
	denied := errors.New("Access is denied")
	e := registerStartupFallback(func() error { calls = append(calls, "folder"); return denied }, func() error { calls = append(calls, "run"); return nil }, func() bool { return startupFallbackAllowed(false, false, nil) }, func(e error) {
		if !errors.Is(e, denied) {
			t.Fatal(e)
		}
		calls = append(calls, "trace")
	})
	if e != nil || strings.Join(calls, ",") != "folder,trace,run" {
		t.Fatal(e, calls)
	}
}
func TestStartupFallbackDoesNotDuplicateOrBypassDisabled(t *testing.T) {
	for _, c := range []struct {
		link, disabled bool
		unknown        error
	}{{true, false, nil}, {false, true, nil}, {false, false, errors.New("unknown")}} {
		e := registerStartupFallback(func() error { return errors.New("denied") }, func() error { t.Fatal("unexpected registry write"); return nil }, func() bool { return startupFallbackAllowed(c.link, c.disabled, c.unknown) }, func(error) { t.Fatal("unexpected fallback") })
		if e == nil {
			t.Fatal(c)
		}
	}
}
func TestStartupBothMethodsFail(t *testing.T) {
	e := registerStartupFallback(func() error { return errors.New("folder denied") }, func() error { return errors.New("registry denied") }, func() bool { return true }, func(error) {})
	if e == nil || !strings.Contains(e.Error(), "folder denied") || !strings.Contains(e.Error(), "registry denied") {
		t.Fatal(e)
	}
}
func TestStartupFolderSuccessDoesNotWriteRegistry(t *testing.T) {
	e := registerStartupFallback(func() error { return nil }, func() error { t.Fatal("registry write"); return nil }, func() bool { t.Fatal("fallback check"); return false }, func(error) { t.Fatal("fallback log") })
	if e != nil {
		t.Fatal(e)
	}
}
func TestStartupChangeIsolation(t *testing.T) {
	old := defaults()
	old.StartWithWindows = true
	next := old
	next.DefaultWidth++
	if startupChangeRequested(next, old, false, true) {
		t.Fatal("unrelated preference tried to fix startup")
	}
	if !startupChangeRequested(next, old, true, true) {
		t.Fatal("explicit repair ignored")
	}
	next.StartWithWindows = false
	if !startupChangeRequested(next, old, false, false) {
		t.Fatal("toggle ignored")
	}
	if startupChangeRequested(old, old, false, true) || startupChangeRequested(old, old, false, false) {
		t.Fatal("unchanged settings should not retry a blocked startup")
	}
}
func TestPreferenceFailureOmitsSuccessfulRollback(t *testing.T) {
	e := preferenceFailure(errors.New("denied"), "恢复快捷键", nil, "恢复启动项", nil)
	if e == nil || e.Error() != "denied" {
		t.Fatal(e)
	}
	if preferenceFailure(nil, "恢复快捷键", nil, "恢复启动项", nil) != nil {
		t.Fatal("false error")
	}
	e = preferenceFailure(errors.New("denied"), "恢复快捷键", errors.New("occupied"), "恢复启动项", nil)
	if e.Error() != "denied\n恢复快捷键：occupied" {
		t.Fatal(e)
	}
}
