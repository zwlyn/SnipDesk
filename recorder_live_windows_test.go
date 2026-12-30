package main

import (
	"sync"
	"testing"
)

func TestWindowsRecorderSnapshotIsolation(t *testing.T) {
	l := &recLiveUI{store: &recLiveStore{}, shapes: []Shape{{Kind: "line", Pts: []Point{{1, 2}, {5, 6}}, Width: 3}}, selected: -1}
	l.snapshot()
	old := l.store.load()
	l.shapes[0].Pts[0].X = 42
	l.snapshot()
	if old[0].Pts[0].X != 1 || l.store.load()[0].Pts[0].X != 42 {
		t.Fatal("snapshot mutated")
	}
}
func TestWindowsRecorderUndoRedoAndDraft(t *testing.T) {
	l := &recLiveUI{store: &recLiveStore{}, selected: -1}
	l.checkpoint()
	l.shapes = append(l.shapes, Shape{Kind: "rect", Pts: []Point{{1, 2}, {5, 6}}})
	l.snapshot()
	l.draft = &Shape{Kind: "arrow", Pts: []Point{{2, 3}, {4, 5}}}
	l.snapshot()
	if len(l.store.load()) != 2 || len(l.shapes) != 1 {
		t.Fatal("draft state")
	}
	l.draft = nil
	l.history(false)
	if len(l.store.load()) != 0 {
		t.Fatal("undo")
	}
	l.history(true)
	if len(l.store.load()) != 1 {
		t.Fatal("redo")
	}
}
func TestWindowsRecorderSnapshotConcurrent(t *testing.T) {
	s := &recLiveStore{}
	s.publish([]Shape{{Pts: []Point{{0, 0}}}})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 1000; j++ {
			v := s.load()
			if len(v) != 1 || len(v[0].Pts) != 1 {
				t.Error("invalid snapshot")
				return
			}
		}
	}()
	for j := 0; j < 1000; j++ {
		s.publish([]Shape{{Pts: []Point{{int32(j), 0}}}})
	}
	wg.Wait()
}
func TestWindowsRecorderSelectionHitIsolation(t *testing.T) {
	ss := []Shape{{Kind: "rect", Pts: []Point{{20, 20}, {80, 80}}, Width: 2}}
	if hitShapeIn(ss, 20, 50, false) != 0 || hitShapeIn(ss, 50, 50, false) != -1 {
		t.Fatal("outline hit")
	}
}

func TestWindowsRecorderDirectWidthColorUndo(t *testing.T) {
	l := &recLiveUI{store: &recLiveStore{}, width: 3, color: red, selected: 0, shapes: []Shape{{Kind: "rect", Pts: []Point{{1, 2}, {8, 9}}, Width: 3, C: red}}}
	recLiveSetWidth(l, 9)
	recLiveSetColor(l, cyan)
	l.snapshot()
	if l.shapes[0].Width != 9 || l.shapes[0].C != cyan || len(l.undo) != 2 {
		t.Fatal("selected annotation property change")
	}
	l.history(false)
	if l.shapes[0].C != red || l.shapes[0].Width != 9 {
		t.Fatal("color undo")
	}
	l.history(false)
	if l.shapes[0].Width != 3 {
		t.Fatal("width undo")
	}
}
func TestWindowsRecorderTextDraftReplacement(t *testing.T) {
	l := &recLiveUI{store: &recLiveStore{}, shapes: []Shape{{Kind: "text", Text: "original", Pts: []Point{{1, 2}}}}, editIndex: 0, textDraft: &Shape{Kind: "text", Text: "new", Pts: []Point{{1, 2}}}}
	l.snapshot()
	if len(l.store.load()) != 1 || l.store.load()[0].Text != "new" || l.shapes[0].Text != "original" {
		t.Fatal("text preview mutated original")
	}
}
func TestWindowsRecorderToolbarDPIHit(t *testing.T) {
	for _, p := range []int{75, 100, 125, 150, 200} {
		a := &recUI{toolbarPercent: p, toolbarY: scaledUI(94, p)}
		for slot, id := range recorderToolbarIDs {
			x := scaledUI(4+slot*bw+bw/2, p)
			y := a.toolbarY + scaledUI(bh/2, p)
			if recLiveToolAt(a, x, y) != id {
				t.Fatalf("dpi %d slot %d", p, slot)
			}
		}
	}
}
