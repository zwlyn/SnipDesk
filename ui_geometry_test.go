package main

import "testing"

func TestToolbarDPI(t *testing.T) {
	for _, p := range []int{75, 100, 125, 150, 175, 200, 250, 300} {
		for j := 0; j < 19; j++ {
			l, r := scaledUI(4+j*30, p), scaledUI(4+(j+1)*30, p)
			for x := l; x < r; x++ {
				if toolbarIndex(x, p, 19, 30) != j {
					t.Fatalf("DPI %d x=%d tool %d", p, x, j)
				}
			}
		}
		if toolbarIndex(scaledUI(574, p), p, 19, 30) != -1 {
			t.Fatal("right padding is clickable")
		}
	}
}
func TestToolbarNarrowMonitor(t *testing.T) {
	if p := toolbarPercent(192, 0, 800); scaledUI(488, p) > 800 {
		t.Fatal("toolbar out of bounds")
	}
	if p := toolbarPercent(144, 0, 1920); p != 150 {
		t.Fatal(p)
	}
	if p := toolbarPercent(144, 125, 1920); p != 125 {
		t.Fatal(p)
	}
}
func TestResizeAxisFixedOpposite(t *testing.T) {
	l, h := resizeAxis(10, 100, 200, -1, 0, 200)
	if l != 99 || h != 100 {
		t.Fatal(l, h)
	}
	l, h = resizeAxis(10, 100, -200, 1, 0, 200)
	if l != 10 || h != 11 {
		t.Fatal(l, h)
	}
	l, h = resizeAxis(10, 100, 500, 1, 0, 200)
	if l != 10 || h != 200 {
		t.Fatal(l, h)
	}
}
func TestRemapAxis(t *testing.T) {
	for _, q := range []struct{ in, want int }{{10, 20}, {20, 40}, {30, 60}} {
		if remapAxis(q.in, 10, 30, 20, 60) != q.want {
			t.Fatal(q)
		}
	}
	if remapAxis(0, 0, 0, 10, 20) != 15 {
		t.Fatal("flat axis")
	}
}
func TestRotatedResizeDirection(t *testing.T) {
	for _, q := range []struct {
		base  int
		angle float64
		want  int
	}{{0, 90, 2}, {1, 90, 3}, {2, -90, 0}, {3, 45, 0}, {0, -45, 3}, {1, 180, 1}} {
		if rotatedResizeDirection(q.base, q.angle) != q.want {
			t.Fatal(q)
		}
	}
}
func TestSafeUTF16Boundary(t *testing.T) {
	c := []uint16{'a', 0xd83d, 0xde00, 'b'}
	if safeUTF16Boundary(c, 2, false) != 1 || safeUTF16Boundary(c, 2, true) != 3 || safeUTF16Boundary(c, 3, false) != 3 {
		t.Fatal("split surrogate")
	}
}

func TestBottomRightToolbarPlacement(t *testing.T) {
	for _, c := range []struct {
		name                           string
		r, b, ml, mt, mr, mb, x, y, oy int
	}{
		{"outside", 900, 500, 0, 0, 1920, 1080, 292, 505, 541},
		{"bottom-near-edge", 900, 1050, 0, 0, 1920, 1080, 292, 1011, 977},
		{"fullscreen", 1920, 1080, 0, 0, 1920, 1080, 1312, 1041, 1007},
		{"exact-outside-fit", 900, 1007, 0, 0, 1920, 1080, 292, 1012, 1048},
		{"one-pixel-short", 900, 1008, 0, 0, 1920, 1080, 292, 969, 935},
		{"narrow-selection", 200, 1050, 0, 0, 1920, 1080, 0, 1011, 977},
		{"negative-monitor", -1000, 1050, -1920, 0, 0, 1080, -1608, 1011, 977},
		{"monitor-above", 1600, -4, 0, -1080, 1920, 0, 992, -43, -77},
	} {
		t.Run(c.name, func(t *testing.T) {
			x, y, oy := bottomRightToolbarLayout(c.r, c.b, c.ml, c.mt, c.mr, c.mb, 608, 34, 32, 5, 2)
			if x != c.x || y != c.y || oy != c.oy {
				t.Fatalf("got %d,%d,%d want %d,%d,%d", x, y, oy, c.x, c.y, c.oy)
			}
		})
	}
}

func TestBottomRightToolbarDPIAndBounds(t *testing.T) {
	for _, p := range []int{75, 100, 110, 125, 150, 175, 200, 225, 250, 300} {
		sc := func(n int) int { return scaledUI(n, p) }
		w, bh, oh, gap, margin := sc(608), sc(34), sc(32), max(1, sc(2)), sc(5)
		for b := 1; b <= 1440; b++ {
			x, y, oy := bottomRightToolbarLayout(2400, b, 0, 0, 2560, 1440, w, bh, oh, margin, gap)
			if x+w != 2400 || x < 0 || y < 0 || y+bh > 1440 || oy < 0 || oy+oh > 1440 {
				t.Fatalf("DPI %d bottom %d out of bounds: %d %d %d", p, b, x, y, oy)
			}
			if !(oy+oh <= y || y+bh <= oy) {
				t.Fatal("rows overlap")
			}
			if b+margin+bh+gap+oh <= 1440 {
				if y != b+margin || oy != y+bh+gap {
					t.Fatal("incorrect outside placement")
				}
			} else if y+bh != b-margin || oy+oh+gap != y {
				t.Fatal("incorrect inside placement")
			}
		}
	}
}
