package main

import (
	"math"
	"testing"
)

func TestArrowOutlineDirectionsAndScale(t *testing.T) {
	for _, length := range []float64{1, 2, 5, 10, 30, 100, 1000} {
		for _, width := range []float64{1, 2, 3, 9, 30} {
			for angle := 0; angle < 360; angle += 15 {
				ux, uy := math.Cos(float64(angle)*math.Pi/180), math.Sin(float64(angle)*math.Pi/180)
				x, y := 100., 150.
				ex, ey := x+length*ux, y+length*uy
				pts := arrowOutline(x, y, ex, ey, width)
				if len(pts) != 7 {
					t.Fatalf("len=%v width=%v angle=%v: %v", length, width, angle, pts)
				}
				eps := 0.0003
				for j, q := range pts {
					dx, dy := float64(q.X)-x, float64(q.Y)-y
					longitudinal := dx*ux + dy*uy
					if longitudinal < -eps || longitudinal > length+eps {
						t.Fatalf("point %d outside shaft extent: %v", j, longitudinal)
					}
				}
				if math.Hypot(float64(pts[3].X)-ex, float64(pts[3].Y)-ey) > eps {
					t.Fatal("incorrect tip")
				}
				for j := 0; j < 3; j++ {
					a, b := pts[j], pts[6-j]
					ax, ay := float64(a.X)-x, float64(a.Y)-y
					bx, by := float64(b.X)-x, float64(b.Y)-y
					if math.Abs((ax-bx)*ux+(ay-by)*uy) > eps || math.Abs(-(ax+bx)*uy+(ay+by)*ux) > eps {
						t.Fatal("asymmetric arrow")
					}
				}
			}
		}
	}
}
func TestArrowDegenerateAndTranslation(t *testing.T) {
	if arrowOutline(1, 1, 1, 1, 3) != nil || arrowOutline(0, 0, 5, 5, 0) != nil {
		t.Fatal("invalid arrow")
	}
	a, b := arrowOutline(11, 22, 97, 65, 2), arrowOutline(1, 2, 87, 45, 2)
	for j := range a {
		if math.Abs(float64(a[j].X-b[j].X)-10) > 0.0001 || math.Abs(float64(a[j].Y-b[j].Y)-20) > 0.0001 {
			t.Fatal("preview and crop coordinates differ")
		}
	}
}
