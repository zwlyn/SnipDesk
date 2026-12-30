package main

import (
	"math"
	"testing"
)

func TestRotateXY(t *testing.T) {
	x, y := rotateXY(15, 10, 10, 10, 90)
	if math.Abs(x-10) > 1e-8 || math.Abs(y-15) > 1e-8 {
		t.Fatal(x, y)
	}
	x, y = rotateXY(x, y, 10, 10, -90)
	if math.Abs(x-15) > 1e-8 || math.Abs(y-10) > 1e-8 {
		t.Fatal(x, y)
	}
}
func TestScaleTextBox(t *testing.T) {
	w, h, n := scaleTextBox(100, 50, 20, 2)
	if w != 200 || h != 100 || n != 40 {
		t.Fatal(w, h, n)
	}
	w, h, n = scaleTextBox(100, 50, 48, 4)
	if w != 200 || h != 100 || n != 96 {
		t.Fatal(w, h, n)
	}
}
func TestNormalizeAngle(t *testing.T) {
	if normalizeAngle(270) != -90 || normalizeAngle(-450) != -90 || normalizeAngle(360) != 0 {
		t.Fatal("angle")
	}
}

func TestAnchoredScaleAllCorners(t *testing.T) {
	for _, tc := range []struct {
		corner int
		dx, dy float64
		l, t   int
	}{{3, -100, -50, -90, -30}, {4, 100, -50, 10, -30}, {5, 100, 50, 10, 20}, {6, -100, 50, -90, 20}} {
		l, top, w, h, n := anchoredTextScale(10, 20, 100, 50, 20, tc.corner, 0, tc.dx, tc.dy)
		if l != tc.l || top != tc.t || w != 200 || h != 100 || n != 40 {
			t.Fatalf("corner %d got %d %d %d %d %d", tc.corner, l, top, w, h, n)
		}
	}
}
func TestAnchoredScaleRotated(t *testing.T) {
	l, top, w, h, n := anchoredTextScale(10, 20, 100, 50, 20, 5, 90, -50, 100)
	if l != -65 || top != 45 || w != 200 || h != 100 || n != 40 {
		t.Fatal(l, top, w, h, n)
	}
}
func TestAnchoredScaleCrossing(t *testing.T) {
	l, top, w, h, n := anchoredTextScale(10, 20, 100, 50, 20, 5, 0, -200, -100)
	if l != 10 || top != 20 || w != 40 || h != 20 || n != 8 {
		t.Fatal(l, top, w, h, n)
	}
}
func TestHighResolutionWheel(t *testing.T) {
	n, r := accumulateWheel(0, 60)
	if n != 0 || r != 60 {
		t.Fatal(n, r)
	}
	n, r = accumulateWheel(r, 60)
	if n != 1 || r != 0 {
		t.Fatal(n, r)
	}
	n, r = accumulateWheel(r, -250)
	if n != -2 || r != -10 {
		t.Fatal(n, r)
	}
	n, r = accumulateWheel(r, 10)
	if n != 0 || r != 0 {
		t.Fatal(n, r)
	}
}
func TestFitTextHeight(t *testing.T) {
	l, top, h := fitTextHeight(10, 20, 100, 50, 150, 0, 0, 0, 200, 120)
	if l != 10 || top != 20 || h != 100 {
		t.Fatal(l, top, h)
	}
	l, top, h = fitTextHeight(10, 20, 100, 50, 150, 90, 0, 0, 200, 200)
	if l != 10 || top != 20 || h != 50 {
		t.Fatal(l, top, h)
	}
	l, top, h = fitTextHeight(10, 20, 100, 50, 150, 90, 0, -100, 200, 200)
	if l != -8 || top != 3 || h != 85 {
		t.Fatal(l, top, h)
	}
}
