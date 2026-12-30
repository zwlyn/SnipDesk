package main

import "testing"

func TestRecorderToolbarMatchesCapture(t *testing.T) {
	for i := 0; i < 14; i++ {
		if recorderToolbarIDs[i] != captureToolbarIDs[i] {
			t.Fatal(i)
		}
	}
}
func TestRecorderAllSlotsUnchanged(t *testing.T) {
	if len(recorderToolbarIDs) != len(captureToolbarIDs) {
		t.Fatal("different toolbar width")
	}
	for i, id := range captureToolbarIDs {
		if recorderToolbarIDs[i] != id {
			t.Fatalf("slot %d changed", i)
		}
	}
	for _, id := range []int{10, recordingTool, scrollTool, 14, 15, 16, 17, recorderDesktopTool, recorderClearTool} {
		if recorderCaptureToolEnabled(id) {
			t.Fatalf("unexpected enabled slot %d", id)
		}
	}
	for _, id := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13} {
		if !recorderCaptureToolEnabled(id) {
			t.Fatalf("disabled annotation %d", id)
		}
	}
}
func TestRecorderControlOutsideOriginalStrip(t *testing.T) {
	for _, c := range [][16]int{{100, 100, 1000, 500, 392, 505, 1000, 575, 0, 0, 1920, 1080, 608, 94, 6, 0}, {-1800, 100, -1000, 950, -1608, 25, -1000, 95, -1920, 0, 0, 1080, 608, 94, 6, 0}, {0, 0, 1920, 1080, 1312, 1005, 1920, 1075, 0, 0, 1920, 1080, 608, 94, 6, 0}} {
		x, y := recorderControlPosition(c[0], c[1], c[2], c[3], c[4], c[5], c[6], c[7], c[8], c[9], c[10], c[11], c[12], c[13], c[14])
		if x < c[8] || y < c[9] || x+c[12] > c[10] || y+c[13] > c[11] {
			t.Fatalf("outside screen %d %d", x, y)
		}
		if x < c[6] && x+c[12] > c[4] && y < c[7] && y+c[13] > c[5] {
			t.Fatalf("overlap toolbar %d %d", x, y)
		}
	}
}
