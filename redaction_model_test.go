package main

import (
	"bytes"
	"image"
	"testing"
)

func TestRedactEllipseMask(t *testing.T) {
	b := image.Rect(10, 20, 30, 40)
	m := redactMask(b, []image.Point{{10, 20}, {30, 40}}, 0, true, false)
	if len(m) != 400 || m[0] != 0 || m[399] != 0 || m[10*20+10] != 1 {
		t.Fatal("ellipse mask")
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			if m[y*20+x] != m[(19-y)*20+19-x] {
				t.Fatal("asymmetry")
			}
		}
	}
}
func TestRedactBrushDot(t *testing.T) {
	b := image.Rect(0, 0, 40, 40)
	m := redactMask(b, []image.Point{{20, 20}}, 8, false, true)
	if m[20*40+20] != 1 || m[0] != 0 || m[20*40+26] != 0 {
		t.Fatal("brush dot")
	}
}
func TestRedactFastStroke(t *testing.T) {
	b := image.Rect(0, 0, 160, 40)
	m := redactMask(b, []image.Point{{3, 20}, {157, 20}}, 12, false, true)
	for x := 3; x <= 157; x++ {
		if m[20*160+x] != 1 {
			t.Fatal("gap", x)
		}
	}
}
func TestRedactMaskedOutput(t *testing.T) {
	o := []byte{1, 2, 3, 9, 4, 5, 6, 8}
	f := []byte{99, 99, 99, 0, 77, 77, 77, 0}
	applyRedactMask(o, f, []byte{0, 1})
	if !bytes.Equal(o, []byte{1, 2, 3, 9, 77, 77, 77, 8}) {
		t.Fatal(o)
	}
}
func TestRedactPixelate(t *testing.T) {
	b := []byte{0, 0, 0, 255, 100, 100, 100, 255, 10, 10, 10, 255}
	pixelateArea(b, 3, 1, 2)
	if !bytes.Equal(b, []byte{50, 50, 50, 255, 50, 50, 50, 255, 10, 10, 10, 255}) {
		t.Fatal(b)
	}
}
func TestRedactBlurUniform(t *testing.T) {
	b := bytes.Repeat([]byte{20, 40, 60, 255}, 64)
	o := append([]byte(nil), b...)
	gaussianApprox(b, 8, 8, 3)
	if !bytes.Equal(b, o) {
		t.Fatal("uniform color changed")
	}
}
func TestAnnotationNumber(t *testing.T) {
	if annotationNumber(nil, 1) != 1 || annotationNumber([]int{1, 3, 2}, 1) != 4 || annotationNumber([]int{1, 2}, 10) != 10 {
		t.Fatal("sequence")
	}
}
