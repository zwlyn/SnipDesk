package main

import (
	"strings"
	"testing"
)

func TestTrayCompactLayout(t *testing.T) {
	a := trayItems("Ctrl+1 / Ctrl+Alt+A", "F3", 3)
	ids := map[int]bool{}
	count := 0
	for _, v := range a {
		if v.ID == 0 {
			continue
		}
		count++
		if ids[v.ID] {
			t.Fatal("duplicate command")
		}
		ids[v.ID] = true
	}
	if count != 6 || a[len(a)-1].ID != trayExit {
		t.Fatal("unexpected menu layout")
	}
	if !strings.Contains(a[0].Label, "Ctrl+1") || !strings.Contains(a[1].Label, "F3") {
		t.Fatal("configured shortcuts missing")
	}
	if !ids[trayPrefs] || !ids[trayGroupMenu] || !ids[trayRecord] {
		t.Fatal("navigation missing")
	}
}

func TestTrayShortcutLabel(t *testing.T) {
	if got := trayShortcutLabel("截图", "Ctrl+1 / Ctrl+Alt+A"); got != "截图 (Ctrl+1)" {
		t.Fatal(got)
	}
	if got := trayShortcutLabel("贴图", "托盘菜单"); got != "贴图" {
		t.Fatal(got)
	}
}
