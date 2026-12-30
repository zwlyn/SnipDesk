package main

import "testing"

func TestPickerBGRA(t *testing.T) {
	data := []byte{3, 2, 1, 0, 255, 128, 0, 255, 0, 0, 255, 0, 42, 57, 63, 0}
	c, ok := sampleBGRA(data, 2, 2, 1, 0)
	if !ok || c.value(false) != "#0080FF" || c.value(true) != "RGB(0, 128, 255)" {
		t.Fatal(c, ok)
	}
	for _, q := range [][2]int{{-1, 0}, {2, 0}, {0, 2}} {
		if _, ok := sampleBGRA(data, 2, 2, q[0], q[1]); ok {
			t.Fatal(q)
		}
	}
	if _, ok := sampleBGRA(data, 3, 3, 0, 0); ok {
		t.Fatal("short buffer")
	}
}
func TestPickerColorRoundTrip(t *testing.T) {
	for _, c := range []pickedColor{{0, 0, 0}, {255, 255, 255}, {1, 10, 250}, {255, 128, 0}} {
		for _, rgb := range []bool{false, true} {
			s := c.value(rgb)
			v, ok := parsePickedColor(s)
			if !ok || v != c {
				t.Fatal(s, v, ok)
			}
		}
	}
	for _, s := range []string{"#GG1111", "#1234567", "RGB(256, 0, 1)", "RGB(1,2,3,4)", "RGB(-1,0,0)"} {
		if _, ok := parsePickedColor(s); ok {
			t.Fatal(s)
		}
	}
}
func TestPickerEdgeCenter(t *testing.T) {
	for _, size := range []int{1, 2, 13, 100} {
		for x := 0; x < size; x++ {
			start, count, offset := pickerAxis(x, size)
			if start < 0 || count < 1 || start+count > size || offset < 0 || offset+count > pickerCells || offset+x-start != pickerCells/2 {
				t.Fatal(x, size, start, count, offset)
			}
		}
	}
}
func TestPickerMonitorPlacement(t *testing.T) {
	for _, r := range [][4]int{{0, 0, 1920, 1080}, {-1920, -1080, 0, 0}, {1920, 0, 4480, 1440}} {
		for _, q := range [][2]int{{r[0], r[1]}, {r[2] - 1, r[3] - 1}, {r[0], r[3] - 1}, {r[2] - 1, r[1]}} {
			x, y := pickerPosition(q[0], q[1], r[0], r[1], r[2], r[3])
			if x < r[0] || y < r[1] || x+pickerWidth > r[2] || y+pickerHeight > r[3] {
				t.Fatal(r, q, x, y)
			}
		}
	}
}
func TestPickerPinScaledCoordinates(t *testing.T) {
	x, y, ok := pinPickPoint(2+50, 2+25, 100, 50, 400, 200)
	if !ok || x != 200 || y != 100 {
		t.Fatal(x, y, ok)
	}
	for _, q := range [][2]int{{1, 5}, {102, 5}, {5, 52}, {5, 1}} {
		if _, _, ok := pinPickPoint(q[0], q[1], 100, 50, 400, 200); ok {
			t.Fatal(q)
		}
	}
}

func TestPickerCommandRouting(t *testing.T) {
	for _, c := range []struct {
		visible, ctrl, alt, annotation, busy bool
		want                                 int
	}{
		{true, false, false, false, false, 1}, {true, false, true, true, false, 2},
		{true, false, false, true, false, 1}, {true, false, true, false, false, 1},
		{false, false, false, false, false, 0}, {false, false, true, true, false, 0},
		{true, true, true, true, false, 0}, {true, false, true, true, true, 0},
	} {
		if got := pickerCommand(c.visible, c.ctrl, c.alt, c.annotation, c.busy); got != c.want {
			t.Fatal(c, got)
		}
	}
}
func TestPickerAutoVisibility(t *testing.T) {
	for _, c := range []struct {
		enabled, selected bool
		drag              int
		want              bool
	}{
		{true, false, 0, true}, {false, false, 0, false}, {true, true, 0, false},
		{true, true, 1, true}, {true, true, 17, true}, {true, true, 3, false}, {false, true, 17, false},
	} {
		if got := pickerAutoVisible(c.enabled, c.selected, c.drag); got != c.want {
			t.Fatal(c, got)
		}
	}
}
func TestPickerBrushModes(t *testing.T) {
	for _, m := range []string{"rect", "ellipse", "line", "arrow", "free", "marker", "polyline", "text"} {
		if !pickerBrushMode(m) {
			t.Fatal(m)
		}
	}
	for _, m := range []string{"move", "mosaic", "blur", "erase"} {
		if pickerBrushMode(m) {
			t.Fatal(m)
		}
	}
}
