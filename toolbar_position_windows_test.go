package main

import "testing"

func TestWindowsCaptureToolbarBottomRightAndHitTesting(t *testing.T) {
	oldSel, oldMonitors, oldDPI, oldMode, oldOverride, oldPin := sel, monitors, monitorDPI, mode, uiPercentOverride, editingPin
	oldSelected := selectedObject
	defer func() {
		sel, monitors, monitorDPI, mode, uiPercentOverride, editingPin = oldSel, oldMonitors, oldDPI, oldMode, oldOverride, oldPin
		selectedObject = oldSelected
	}()
	m := rect(0, 0, 2560, 1600)
	monitors = []Rect{m}
	monitorDPI = map[Rect]int{m: 120}
	editingPin = 0
	selectedObject = -1
	uiPercentOverride = 125
	sel = rect(150, 58, 2125, 1483)
	mode = "move"
	bar, reserved := captureToolbarLayout()
	if bar.R != sel.R || int(bar.B) != int(sel.B)-ui(5) || reserved.B >= bar.T {
		t.Fatalf("wrong inside layout: %+v %+v", bar, reserved)
	}
	if optionsRect().h() != 0 {
		t.Fatal("hidden options have a hit area")
	}
	mode = "rect"
	if toolbar() != bar || optionsRect() != reserved {
		t.Fatal("tool switching moved the bar")
	}
	for slot, id := range captureToolbarIDs {
		b := uiRect(int(bar.L), int(bar.T), 4+slot*bw, 2, bw, bh-4)
		if toolAt(int(b.L)+b.w()/2, int(b.T)+b.h()/2) != id {
			t.Fatalf("button %d hit test failed", id)
		}
	}
	a := &recUI{toolbarPercent: 125, toolbarY: int(bar.T - reserved.T), optionsY: 0}
	if recLiveToolbarRect(a).h() != bar.h() || int(recLiveToolbarRect(a).T)+int(reserved.T) != int(bar.T) {
		t.Fatal("recording geometry does not match capture")
	}
}
