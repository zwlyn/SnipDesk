package main

import (
	"runtime"
	"testing"
	"unsafe"
)

// Exercise actual Win32 child creation and draft state without writing settings,
// changing registered hotkeys, or accessing the user's screenshot files.
func TestWindowsPreferencePagesAndDirtyState(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := settings
	oldProvider := prefStartupStatusProvider
	prefStartupStatusProvider = func() (string, bool) { return "测试：未启用开机启动", false }
	defer func() { settings = old; prefStartupStatusProvider = oldProvider }()
	settings = defaults()
	prefDraft = settings
	prefPage = 0
	recording = -1
	prefScale = 100
	inst = call(getModule, 0)
	if !register("SnipDeskPrefLayoutTest14", prefProcCB, 32512) {
		t.Fatal("register test class")
	}
	initPrefTheme()
	prefH = call(createWindow, 0, str("SnipDeskPrefLayoutTest14"), str("Preference layout test"), 0x82000000, 0, 0, prefClientW, prefClientH, 0, 0, inst, 0)
	if prefH == 0 {
		freePrefTheme()
		t.Fatal("create preferences")
	}
	defer func() {
		if prefH != 0 {
			call(destroyWindow, prefH)
		}
	}()
	for page := range prefTabs {
		prefPage = page
		buildPref()
		if prefDraft != settings {
			t.Fatalf("page %d changed defaults", page)
		}
		for _, id := range []int{prefOK, prefCancel, prefReset, prefApply, prefTab + page} {
			if prefControls[id] == 0 {
				t.Fatalf("page %d missing control %d", page, id)
			}
		}
		if call(p(u, "IsWindowEnabled"), prefControls[prefApply]) != 0 {
			t.Fatalf("page %d apply enabled with clean draft", page)
		}
		var client Rect
		call(getClientRect, prefH, uintptr(unsafe.Pointer(&client)))
		for _, hw := range prefChildren {
			var r Rect
			call(getWindowRect, hw, uintptr(unsafe.Pointer(&r)))
			a, b := Point{r.L, r.T}, Point{r.R, r.B}
			call(screenToClient, prefH, uintptr(unsafe.Pointer(&a)))
			call(screenToClient, prefH, uintptr(unsafe.Pointer(&b)))
			if a.X < 0 || a.Y < 0 || b.X > client.R || b.Y > client.B {
				t.Fatalf("page %d child outside client area: %v %v", page, a, b)
			}
		}
	}
	// All pages have been visited. Repeated navigation must retain the same
	// HWNDs, never recreate the shell, and leave only the active page visible.
	firstCount := len(prefChildren)
	shellHandle := prefControls[prefOK]
	controlHandle := prefControls[prefRecord]
	for cycle := 0; cycle < 8; cycle++ {
		for page := range prefTabs {
			prefPage = page
			buildPref()
			if len(prefChildren) != firstCount || prefControls[prefOK] != shellHandle || prefControls[prefRecord] != controlHandle {
				t.Fatalf("page %d rebuilt cached HWNDs", page)
			}
			for n, pageControls := range prefCachedPages {
				for _, hw := range pageControls {
					visible := call(p(u, "GetWindowLongPtrW"), hw, i(-16))&0x10000000 != 0
					if visible != (page == n) {
						t.Fatalf("page %d, child in page %d has wrong visibility", page, n)
					}
				}
			}
		}
	}
	prefPage = 0
	buildPref()
	call(sendMessage, prefControls[10], 0xf1, 0, 0)
	updatePrefStatus()
	if prefDraft.TrayClick || call(p(u, "IsWindowEnabled"), prefControls[prefApply]) == 0 {
		t.Fatal("changed checkbox not reflected in dirty state")
	}
	prefPage = 3
	buildPref()
	if prefDraft.TrayClick {
		t.Fatal("page switch lost draft")
	}
	prefDraft.setHot(0, Hotkey{88, 3})
	setCtl(prefRecord, hotLabel(prefDraft.keys()[0]))
	updatePrefStatus()
	if ctlText(prefRecord) != "Ctrl+Alt+X" {
		t.Fatal("shortcut display mismatch")
	}
}
