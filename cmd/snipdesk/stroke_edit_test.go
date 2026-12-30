package main

import "testing"

func TestEditableStrokeKinds(t *testing.T) {
	for _, k := range []string{"rect", "ellipse", "line", "arrow", "free", "marker", "polyline"} {
		if !editableStroke(k) {
			t.Fatal(k)
		}
	}
	for _, k := range []string{"text", "number", "watermark", "mosaic", "blur", "erase"} {
		if editableStroke(k) {
			t.Fatal(k)
		}
	}
	for _, q := range [][2]int{{-2, 1}, {1, 1}, {9, 9}, {31, 30}} {
		if boundedStrokeWidth(q[0]) != q[1] {
			t.Fatal(q)
		}
	}
}
func TestHollowShapeHit(t *testing.T) {
	for _, kind := range []string{"rect", "ellipse"} {
		if outlineShapeHit(kind, false, 0, 0, 100, 80, 50, 40, 5) {
			t.Fatal("interior blocks drawing", kind)
		}
		if !outlineShapeHit(kind, false, 0, 0, 100, 80, 50, 0, 5) {
			t.Fatal("missed outline", kind)
		}
		if !outlineShapeHit(kind, true, 0, 0, 100, 80, 50, 40, 5) {
			t.Fatal("missed fill", kind)
		}
		if outlineShapeHit(kind, true, 0, 0, 100, 80, 120, 40, 5) {
			t.Fatal("outside", kind)
		}
	}
}
func TestToolbarRecordSlot(t *testing.T) {
	for _, pin := range []bool{false, true} {
		ids := toolbarIDs(pin)
		want := 20
		if pin {
			want = 17
		}
		if len(ids) != want {
			t.Fatal(ids)
		}
		seen := map[int]bool{}
		for slot, id := range ids {
			if seen[id] || toolIDAtSlot(slot, pin) != id || slotForTool(id, pin) != slot {
				t.Fatal(ids, slot, id)
			}
			seen[id] = true
		}
		if seen[recordingTool] == pin || seen[15] == pin || !seen[17] || !seen[16] || !seen[14] {
			t.Fatal(ids)
		}
		if toolIDAtSlot(-1, pin) != -1 || toolIDAtSlot(len(ids), pin) != -1 {
			t.Fatal("invalid slot")
		}
	}
}
