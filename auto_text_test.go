package main

import "testing"

func TestAutoTextRect(t *testing.T) {
	for _, c := range []struct {
		x, y, w, h int
		want       [4]int
	}{
		{20, 30, 80, 40, [4]int{20, 30, 80, 40}},
		{190, 95, 80, 40, [4]int{120, 60, 80, 40}},
		{190, 95, 400, 300, [4]int{0, 0, 200, 100}},
		{20, 30, 1, 1, [4]int{20, 30, 1, 1}},
	} {
		x, y, w, h := autoTextRect(c.x, c.y, c.w, c.h, 0, 0, 200, 100)
		if [4]int{x, y, w, h} != c.want {
			t.Fatal(c, x, y, w, h)
		}
	}
}
func TestAutoTextContentDimensions(t *testing.T) {
	if autoTextWidth(0, 24, 500) != 54 || autoTextWidth(100, 24, 500) != 112 || autoTextWidth(600, 24, 500) != 500 {
		t.Fatal("width")
	}
	if autoTextHeight(1, 28, 100) != 36 || autoTextHeight(3, 28, 100) != 92 || autoTextHeight(4, 28, 100) != 100 {
		t.Fatal("height")
	}
}
