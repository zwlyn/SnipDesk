package main

import (
	"bytes"
	"testing"
)

func TestRecorderOverlayTransparency(t *testing.T) {
	raw := []byte{10, 20, 30, 0, 10, 20, 30, 255}
	painted := []byte{10, 20, 30, 123, 40, 50, 60, 0}
	recorderOverlayPixels(raw, painted, false)
	if !bytes.Equal(painted, []byte{0, 0, 0, 0, 40, 50, 60, 255}) {
		t.Fatal(painted)
	}
}
func TestRecorderOverlayDrawingHitRegion(t *testing.T) {
	raw := []byte{10, 20, 30, 255, 0, 0, 0, 0}
	painted := []byte{10, 20, 30, 0, 0, 0, 1, 0}
	recorderOverlayPixels(raw, painted, true)
	if !bytes.Equal(painted, []byte{0, 0, 0, 1, 0, 0, 1, 255}) {
		t.Fatal(painted)
	}
}
