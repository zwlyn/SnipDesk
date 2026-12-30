package main

import "math"

var selectedObject = -1
var objectHandle int
var objectBefore []Shape
var objectOrigin Shape
var objectStart Point

func resetObject() { selectedObject = -1; objectHandle = 0; objectBefore = nil }
func objectValid() bool {
	return selectedObject >= 0 && selectedObject < len(shapes) && len(shapes[selectedObject].Pts) > 0 && shapes[selectedObject].Kind != "text"
}
func objectBox(s Shape) Rect {
	if len(s.Pts) == 0 {
		return Rect{}
	}
	a := s.Pts[0]
	l, t, r, b := a.X, a.Y, a.X, a.Y
	for _, q := range s.Pts {
		if q.X < l {
			l = q.X
		}
		if q.Y < t {
			t = q.Y
		}
		if q.X > r {
			r = q.X
		}
		if q.Y > b {
			b = q.Y
		}
	}
	if (isRedactBrush(s.Kind) || s.Kind == "number") && len(s.Pts) == 1 {
		r := int32(max(4, s.Width/2))
		return Rect{l - r, t - r, r + l, r + t}
	}
	// Nonzero handles even for horizontal or vertical lines.
	if r <= l {
		r = l + 1
	}
	if b <= t {
		b = t + 1
	}
	return Rect{l, t, r, b}
}
func objectGrip(r Rect, j int) Rect {
	x, y := int(r.L+r.R)/2, int(r.T+r.B)/2
	if j&1 != 0 {
		x = int(r.L)
	}
	if j&2 != 0 {
		x = int(r.R)
	}
	if j&4 != 0 {
		y = int(r.T)
	}
	if j&8 != 0 {
		y = int(r.B)
	}
	k := max(3, ui(4))
	return rect(x-k, y-k, 2*k+1, 2*k+1)
}

var objectGrips = []int{5, 6, 9, 10, 1, 2, 4, 8}

func drawObjectHandles(dc uintptr) {
	if !objectValid() {
		return
	}
	r := objectBox(shapes[selectedObject])
	drawTextBorder(dc, r)
	for _, j := range objectGrips {
		g := objectGrip(r, j)
		fill(dc, g, white)
		outline(dc, g, cyan, 1, false)
	}
}
func beginObjectAt(x, y int) bool {
	j, handle := -1, 0
	if objectValid() {
		r := objectBox(shapes[selectedObject])
		for _, e := range objectGrips {
			if expanded(objectGrip(r, e), 2).has(x, y) {
				j = selectedObject
				handle = e
				break
			}
		}
	}
	if j < 0 && sel.has(x, y) {
		j = hitShape(x, y, false)
	}
	if j < 0 {
		return false
	}
	if shapes[j].Kind == "text" {
		resetObject()
		mode = "text"
		startTextBox(textBox(shapes[j]), j)
		return true
	}
	selectedObject = j
	objectHandle = handle
	objectBefore = cloneShapes(shapes)
	objectOrigin = cloneShapes(shapes[j : j+1])[0]
	objectStart = Point{int32(x), int32(y)}
	drag = 4
	mode = "move"
	call(setCapture, overlay)
	refresh()
	return true
}
func updateObjectDrag(x, y int) {
	if !objectValid() || objectBefore == nil {
		return
	}
	s := cloneShapes([]Shape{objectOrigin})[0]
	r := objectBox(s)
	dx, dy := x-int(objectStart.X), y-int(objectStart.Y)
	if objectHandle == 0 {
		dx = objectDelta(dx, int(sel.L-r.L), int(sel.R-r.R))
		dy = objectDelta(dy, int(sel.T-r.T), int(sel.B-r.B))
		shiftShapes([]Shape{s}, int32(dx), int32(dy))
	} else {
		h, v := 0, 0
		if objectHandle&1 != 0 {
			h = -1
		}
		if objectHandle&2 != 0 {
			h = 1
		}
		if objectHandle&4 != 0 {
			v = -1
		}
		if objectHandle&8 != 0 {
			v = 1
		}
		l, rr := resizeAxis(int(r.L), int(r.R), dx, h, int(sel.L), int(sel.R))
		t, b := resizeAxis(int(r.T), int(r.B), dy, v, int(sel.T), int(sel.B))
		// For a perfectly horizontal/vertical stroke keep its flat axis unless that axis is being dragged.
		for j, q := range s.Pts {
			s.Pts[j] = Point{int32(remapAxis(int(q.X), int(r.L), int(r.R), l, rr)), int32(remapAxis(int(q.Y), int(r.T), int(r.B), t, b))}
		}
		if h != 0 && v != 0 {
			factor := math.Min(float64(rr-l)/float64(r.w()), float64(b-t)/float64(r.h()))
			if isRedactBrush(s.Kind) || s.Kind == "number" {
				s.Width = clamp(int(math.Round(float64(s.Width)*factor)), 8, 120)
			} else {
				s.Width = clamp(int(math.Round(float64(s.Width)*factor)), 1, 30)
			}
		}
	}
	shapes[selectedObject] = s
	revision++
}
func sameObject(a, b Shape) bool {
	if a.Width != b.Width || len(a.Pts) != len(b.Pts) {
		return false
	}
	for j, q := range a.Pts {
		if q != b.Pts[j] {
			return false
		}
	}
	return true
}
func finishObjectDrag() {
	if objectValid() && objectBefore != nil && !sameObject(objectOrigin, shapes[selectedObject]) {
		undoHistory = append(undoHistory, objectBefore)
		if len(undoHistory) > 60 {
			undoHistory = undoHistory[1:]
		}
		redoHistory = nil
		revision++
	}
	objectBefore = nil
	objectHandle = 0
}
func abortObjectDrag() {
	if objectBefore != nil {
		shapes = objectBefore
		revision++
	}
	resetObject()
}
func objectKey(key uintptr, ctrl bool) bool {
	if !objectValid() || ctrl {
		return false
	}
	switch key {
	case 27:
		if drag == 4 {
			abortObjectDrag()
			drag = 0
			call(releaseCapture)
		} else {
			resetObject()
		}
	case 46:
		recordChange()
		shapes = append(shapes[:selectedObject], shapes[selectedObject+1:]...)
		resetObject()
	case 37, 38, 39, 40:
		dx, dy := 0, 0
		d := 1
		if call(getKeyState, 16)&0x8000 != 0 {
			d = 10
		}
		switch key {
		case 37:
			dx = -d
		case 38:
			dy = -d
		case 39:
			dx = d
		case 40:
			dy = d
		}
		r := objectBox(shapes[selectedObject])
		dx = objectDelta(dx, int(sel.L-r.L), int(sel.R-r.R))
		dy = objectDelta(dy, int(sel.T-r.T), int(sel.B-r.B))
		if dx != 0 || dy != 0 {
			recordChange()
			shiftShapes(shapes[selectedObject:selectedObject+1], int32(dx), int32(dy))
		}
	default:
		return false
	}
	refresh()
	return true
}

func objectDelta(delta, lo, hi int) int {
	if hi < lo {
		return 0
	}
	return clamp(delta, lo, hi)
}

func selectedStroke() bool { return objectValid() && editableStroke(shapes[selectedObject].Kind) }
func currentStrokeWidth() int {
	if selectedStroke() {
		return shapes[selectedObject].Width
	}
	return strokeWidth
}
func currentStrokeColor() uintptr {
	if selectedStroke() {
		return shapes[selectedObject].C
	}
	return strokeColor
}
func changeStrokeWidth(n int) {
	n = boundedStrokeWidth(n)
	if selectedStroke() {
		if shapes[selectedObject].Width == n {
			return
		}
		recordChange()
		shapes[selectedObject].Width = n
	} else {
		strokeWidth = n
		if active != nil && editableStroke(active.Kind) {
			active.Width = n
		}
	}
}
func changeStrokeColor(c uintptr) {
	if selectedStroke() {
		if shapes[selectedObject].C != c {
			recordChange()
			shapes[selectedObject].C = c
		}
		return
	}
	strokeColor = c
}
func currentStrokeKind() string {
	if selectedStroke() {
		return shapes[selectedObject].Kind
	}
	return mode
}
func currentStrokeFill() bool {
	if selectedStroke() {
		return shapes[selectedObject].Filled
	}
	return fillShapes
}
