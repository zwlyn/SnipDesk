package main

import "testing"

func TestToolbarMasks(t *testing.T) {
	if len(iconMasks) != 20 {
		t.Fatalf("expected 20 masks")
	}
	for j, m := range iconMasks {
		if len(m) != iconMasterSize*iconMasterSize {
			t.Fatalf("icon %d bad dimensions", j)
		}
		n := 0
		for _, a := range m {
			if a > 127 {
				n++
			}
		}
		if n < 10 {
			t.Fatalf("icon %d is blank", j)
		}
	}
}

func TestIconRasterAtDPI(t *testing.T) {
	for _, size := range []int{18, 24, 30, 36, 42, 48, 60, 72} {
		for j, m := range iconMasks {
			solid := 0
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					a := iconAlpha(m, iconMasterSize, size, x, y)
					if a > 127 {
						solid++
					}
					if (x == 0 || y == 0 || x == size-1 || y == size-1) && a > 20 {
						t.Fatalf("icon %d clips at %d", j, size)
					}
				}
			}
			if solid < 8 {
				t.Fatalf("icon %d invisible at %d", j, size)
			}
		}
	}
}

func TestUIVectorMastersAtDPI(t *testing.T) {
	for name, m := range uiVectorMasks {
		if len(m) != 96*96 {
			t.Fatal(name)
		}
		for _, size := range []int{16, 18, 20, 24, 30, 36, 48} {
			solid, soft := 0, 0
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					a := iconAlpha(m, 96, size, x, y)
					if a > 127 {
						solid++
					}
					if a > 0 && a < 255 {
						soft++
					}
				}
			}
			if solid < 8 || soft == 0 {
				t.Fatal(name, size, solid, soft)
			}
		}
	}
}
