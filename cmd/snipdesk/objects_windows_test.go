package main

import "testing"

func TestObjectNoOpAndUndo(t *testing.T) {
	sel = rect(0, 0, 500, 500)
	shapes = []Shape{{Kind: "rect", Pts: []Point{{10, 20}, {100, 120}}, Width: 3}}
	clearHistory()
	selectedObject = 0
	objectOrigin = cloneShapes(shapes)[0]
	objectBefore = cloneShapes(shapes)
	finishObjectDrag()
	if len(undoHistory) != 0 {
		t.Fatal("no-op created undo")
	}
	objectBefore = cloneShapes(shapes)
	objectStart = Point{0, 0}
	updateObjectDrag(20, 30)
	finishObjectDrag()
	if len(undoHistory) != 1 || shapes[0].Pts[0] != (Point{30, 50}) {
		t.Fatal("move or undo failed")
	}
	if undoHistory[0][0].Pts[0] != (Point{10, 20}) {
		t.Fatal("undo snapshot mutated")
	}
}
func TestObjectAbort(t *testing.T) {
	sel = rect(0, 0, 500, 500)
	shapes = []Shape{{Kind: "free", Pts: []Point{{10, 20}, {100, 120}}, Width: 3}}
	clearHistory()
	selectedObject = 0
	objectOrigin = cloneShapes(shapes)[0]
	objectBefore = cloneShapes(shapes)
	objectStart = Point{}
	updateObjectDrag(20, 30)
	abortObjectDrag()
	if shapes[0].Pts[0] != (Point{10, 20}) || selectedObject != -1 || len(undoHistory) != 0 {
		t.Fatal("abort failed")
	}
}

func TestSelectedStrokeWidthAndHistory(t *testing.T) {
	shapes = []Shape{{Kind: "line", Pts: []Point{{10, 20}, {100, 120}}, Width: 2}, {Kind: "rect", Pts: []Point{{20, 30}, {80, 90}}, Width: 3}}
	clearHistory()
	strokeWidth = 2
	mode = "move"
	selectedObject = 1
	changeStrokeWidth(9)
	if shapes[0].Width != 2 || shapes[1].Width != 9 || strokeWidth != 2 || currentStrokeWidth() != 9 || len(undoHistory) != 1 || undoHistory[0][1].Width != 3 {
		t.Fatal("selected width or history")
	}
	changeStrokeWidth(9)
	if len(undoHistory) != 1 {
		t.Fatal("no-op history")
	}
	resetObject()
	changeStrokeWidth(5)
	if strokeWidth != 5 || shapes[1].Width != 9 || len(undoHistory) != 1 {
		t.Fatal("new pen must not alter old shape")
	}
}
