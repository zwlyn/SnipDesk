package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMP4Sizes(t *testing.T) {
	for _, c := range [][4]int{{1920, 1080, 1920, 1080}, {3840, 2160, 1920, 1080}, {1365, 767, 1364, 766}, {1080, 1920, 606, 1080}, {63, 31, 62, 30}} {
		w, h := mp4Size(c[0], c[1])
		if w != c[2] || h != c[3] {
			t.Fatal(c, w, h)
		}
	}
}
func TestMP4LongTimeline(t *testing.T) {
	if longAudioSampleAt(24*time.Hour) != 1382400000 || longAudioSampleAt(25*time.Hour) != 1382400000 || longAudioSampleAt(time.Hour) != 57600000 {
		t.Fatal("24h timeline")
	}
	if mp4MaxDuration/mp4SegmentDuration != 24 {
		t.Fatal("segment count")
	}
	if mp4Bitrate(1920, 1080) != 3000000 || mp4Bitrate(1280, 720) != 1843200 {
		t.Fatal("target bitrate")
	}
}
func TestMP4AudioRing(t *testing.T) {
	a := new(mp4AudioRing)
	a.put(1, []byte{1, 2, 3, 4}, 3)
	d := make([]byte, 24)
	a.read48(0, 4, d)
	if !bytes.Equal(d, []byte{0, 0, 0, 0, 0, 0, 1, 2, 1, 2, 1, 2, 3, 4, 3, 4, 3, 4, 0, 0, 0, 0, 0, 0}) {
		t.Fatal(d)
	}
	// Move cursor to a position near 24 hours, wrap, and verify stale data never reappears.
	last := longAudioSampleAt(24*time.Hour) - 4
	a.read48(last-1, last, d[:6])
	a.put(last, []byte{7, 8, 9, 10}, last+2)
	a.trim(last + 1)
	a.read48(last, last+4, d)
	if !bytes.Equal(d[:6], []byte{7, 8, 7, 8, 7, 8}) || !bytes.Equal(d[6:], make([]byte, 18)) {
		t.Fatal(d)
	}
	a.put(last+4+mp4AudioBufferSamples, []byte{1, 2}, last+5+mp4AudioBufferSamples)
	if !a.lost() {
		t.Fatal("no overrun detection")
	}
}
func TestMP4NV12(t *testing.T) {
	src := []byte{0, 0, 0, 0, 255, 255, 255, 0, 0, 0, 255, 0, 255, 0, 0, 0}
	d := make([]byte, 6)
	bgraToNV12(src, d, 2, 2)
	if d[0] != 16 || d[1] != 235 || d[2] != 82 || d[3] != 41 || d[4] <= 128 || d[5] <= 128 {
		t.Fatal(d)
	}
}
func TestMP4SaveSingle(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "temp")
	os.Mkdir(dir, 0700)
	p := filepath.Join(dir, "part_001.mp4")
	os.WriteFile(p, []byte("video"), 0600)
	target := filepath.Join(root, "录像.mp4")
	if _, e := saveMP4Parts([]string{p}, dir, target); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(target)
	if e != nil || string(b) != "video" {
		t.Fatal(e, b)
	}
}
func TestMP4SavePartsAndCollision(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "temp")
	os.Mkdir(dir, 0700)
	p := filepath.Join(dir, "part_001.mp4")
	q := filepath.Join(dir, "part_002.mp4")
	os.WriteFile(p, []byte("one"), 0600)
	os.WriteFile(q, []byte("two"), 0600)
	target := filepath.Join(root, "record.mp4")
	os.Mkdir(filepath.Join(root, "record"), 0700)
	if _, e := saveMP4Parts([]string{p, q}, dir, target); e == nil {
		t.Fatal("overwrote existing directory")
	}
	if _, e := os.Stat(q); e != nil {
		t.Fatal("lost source", e)
	}
	os.Remove(filepath.Join(root, "record"))
	folder, e := saveMP4Parts([]string{p, q}, dir, target)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(folder, "part_002.mp4"))
	if e != nil || string(b) != "two" {
		t.Fatal(e, b)
	}
}
func TestMP4SaveClosesOnlyItsScreenshot(t *testing.T) {
	if !closeCaptureAfterRecording(true, 5, 5, 5) || closeCaptureAfterRecording(false, 5, 5, 5) || closeCaptureAfterRecording(true, 0, 0, 0) || closeCaptureAfterRecording(true, 5, 5, 6) {
		t.Fatal("incorrect capture close policy")
	}
}
func TestMP4SaveRejectTemporaryDirectory(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "part_001.mp4")
	os.WriteFile(p, []byte("video"), 0600)
	if _, e := saveMP4Parts([]string{p}, root, filepath.Join(root, "save.mp4")); e == nil {
		t.Fatal("saved into cleanup folder")
	}
	if _, e := os.Stat(p); e != nil {
		t.Fatal("lost recording", e)
	}
}
