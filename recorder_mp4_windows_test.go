package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Tests the real Windows Media Foundation encoder with synthetic video/audio.
// No desktop/microphone access. Opt-in because Windows N may lack codecs.
func TestWindowsNativeMP4(t *testing.T) {
	if os.Getenv("SNIPDESK_TEST_MP4") != "1" {
		t.Skip("opt-in Windows native encoder test")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	shutdown, e := mfInit()
	if e != nil {
		t.Fatal(e)
	}
	defer shutdown()
	path := filepath.Join(t.TempDir(), "sample.mp4")
	w, e := openMP4(path, 64, 64, 10)
	if e != nil {
		t.Fatal(e)
	}
	defer w.close()
	video := make([]byte, 64*64*3/2)
	for n := 64 * 64; n < len(video); n++ {
		video[n] = 128
	}
	audio := make([]byte, 4800*2)
	for n := 0; n < 10; n++ {
		for p := 0; p < 64*64; p++ {
			video[p] = byte(20 + n*15)
		}
		if e = w.write(w.video, video, int64(n)*1000000, 1000000); e != nil {
			t.Fatal(e)
		}
		if e = w.write(w.audio, audio, int64(n)*1000000, 1000000); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.close(); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil || len(b) < 16 || string(b[4:8]) != "ftyp" || !bytes.Contains(b, []byte("avc1")) || !bytes.Contains(b, []byte("mp4a")) || !bytes.Contains(b, []byte("moov")) {
		t.Fatal("invalid H264/AAC MP4", e)
	}
}
