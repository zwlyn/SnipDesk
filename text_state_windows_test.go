package main

import "testing"

func TestTextAnnotationNoOp(t *testing.T) {
	a := Shape{Kind: "text", Pts: []Point{{10, 20}}, Text: "中文", FontSize: 24, TextWidth: 100, TextHeight: 70, C: 123}
	b := cloneShapes([]Shape{a})[0]
	b.TextLines = []string{"中文"}
	b.TextLineHeight = 25
	if !sameTextAnnotation(a, b) {
		t.Fatal("layout-only change should not affect undo")
	}
	b.FontSize = 26
	if sameTextAnnotation(a, b) {
		t.Fatal("font change lost")
	}
	b.FontSize = 24
	b.Text = ""
	if sameTextAnnotation(a, b) {
		t.Fatal("delete lost")
	}
	b.Text = a.Text
	b.Pts[0].X++
	if sameTextAnnotation(a, b) {
		t.Fatal("move lost")
	}
}
func TestTextOverflow(t *testing.T) {
	s := Shape{TextLines: []string{"a", "b"}, TextLineHeight: 20, TextHeight: 46}
	if textOverflow(s) {
		t.Fatal("exact fit flagged")
	}
	s.TextHeight = 45
	if !textOverflow(s) {
		t.Fatal("overflow missed")
	}
}
