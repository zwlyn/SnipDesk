package main

import (
	"image"
	"reflect"
	"testing"
)

func TestMosaicClick(t *testing.T) {
	s := image.Rect(10, 20, 110, 120)
	m := mosaicBrushTiles([]image.Point{image.Pt(50, 60)}, s, 24, 10)
	if len(m) < 4 {
		t.Fatal(m)
	}
	if _, ok := m[image.Pt(4, 4)]; !ok {
		t.Fatal("click center not covered")
	}
	if _, ok := m[image.Pt(0, 0)]; ok {
		t.Fatal("far tile covered")
	}
}
func TestMosaicFastDrag(t *testing.T) {
	s := image.Rect(0, 0, 500, 100)
	m := mosaicBrushTiles([]image.Point{image.Pt(5, 50), image.Pt(490, 50)}, s, 8, 4)
	for x := 5; x <= 490; x++ {
		if _, ok := m[image.Pt(x/4, 50/4)]; !ok {
			t.Fatalf("gap at %d", x)
		}
	}
}
func TestMosaicEdge(t *testing.T) {
	s := image.Rect(101, 103, 124, 126)
	m := mosaicBrushTiles([]image.Point{image.Pt(123, 125)}, s, 24, 10)
	for q := range m {
		r := mosaicTileRect(q, s, 10)
		if r.Empty() || !r.In(s) {
			t.Fatal(r)
		}
	}
	if r := mosaicTileRect(image.Pt(2, 2), s, 10); r.Dx() != 3 || r.Dy() != 3 {
		t.Fatal(r)
	}
}
func TestMosaicTranslation(t *testing.T) {
	s := image.Rect(10, 20, 110, 120)
	p := []image.Point{image.Pt(20, 30), image.Pt(90, 90)}
	m := mosaicBrushTiles(p, s, 24, 10)
	shift := image.Pt(-10, -20)
	for j := range p {
		p[j] = p[j].Add(shift)
	}
	if !reflect.DeepEqual(m, mosaicBrushTiles(p, s.Add(shift), 24, 10)) {
		t.Fatal("grid changed with export origin")
	}
}
func TestMosaicAverage(t *testing.T) {
	p := []byte{0, 10, 20, 255, 100, 50, 40, 255, 7, 8, 9, 255, 200, 100, 60, 255}
	mosaicAverage(p, 16, image.Rect(0, 0, 2, 1))
	want := []byte{50, 30, 30, 255, 50, 30, 30, 255, 7, 8, 9, 255, 200, 100, 60, 255}
	if !reflect.DeepEqual(p, want) {
		t.Fatal(p)
	}
}
func TestMosaicDuplicateStrokePoints(t *testing.T) {
	s := image.Rect(0, 0, 100, 100)
	p := image.Pt(50, 50)
	if !reflect.DeepEqual(mosaicBrushTiles([]image.Point{p}, s, 24, 10), mosaicBrushTiles([]image.Point{p, p, p}, s, 24, 10)) {
		t.Fatal("duplicate point changed mask")
	}
}
