package main

import "testing"

func TestPinFrameRoundTrip(t *testing.T) {
	for _, v := range [][4]int{{10, 20, 100, 200}, {-1920, -40, 1, 1}, {0, 0, 16000, 12000}} {
		x, y, w, h := pinOuter(v[0], v[1], v[2], v[3])
		ix, iy := pinInner(x, y)
		if ix != v[0] || iy != v[1] || w != v[2]+4 || h != v[3]+4 {
			t.Fatalf("frame geometry: %v", v)
		}
	}
}
func TestPinFrameZoomAnchor(t *testing.T) {
	for _, v := range [][4]int{{52, 0, 100, 200}, {-148, -200, 100, 50}, {2, 0, 100, 200}, {102, 0, 100, 200}} {
		m, o, old, n := v[0], v[1], v[2], v[3]
		x := pinZoomOrigin(m, o, old, n)
		if (m-x-pinFrame)*old != (m-o-pinFrame)*n {
			t.Fatalf("anchor moved: %v got %d", v, x)
		}
	}
}
func TestPinFrameSourcePixel(t *testing.T) {
	for _, v := range [][4]int{{0, 100, 100, 0}, {2, 100, 100, 0}, {52, 100, 200, 100}, {101, 100, 100, 99}, {104, 100, 100, 99}, {2, 1, 1, 0}} {
		if got := pinSourcePixel(v[0], v[1], v[2]); got != v[3] {
			t.Fatalf("source %v got %d", v, got)
		}
	}
}
