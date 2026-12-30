package main

import (
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsMicNativeLayout(t *testing.T) {
	if unsafe.Sizeof(micHeader{}) != 48 || unsafe.Offsetof(micHeader{}.Flags) != 24 || unsafe.Offsetof(micHeader{}.Next) != 32 {
		t.Fatal("WAVEHDR x64 layout")
	}
	if unsafe.Offsetof(micFormat{}.Extra) != 16 {
		t.Fatal("WAVEFORMATEX layout")
	}
}

// Explicit opt-in only: captures the local default mic briefly in RAM and
// discards it. No recording is uploaded or stored.
func TestWindowsMicToggleSmoke(t *testing.T) {
	if os.Getenv("SNIPDESK_TEST_MIC") != "1" {
		t.Skip("opt-in microphone hardware test")
	}
	j := &recJob{}
	j.clock.tick(false)
	done := make(chan struct{})
	res := make(chan recordingAudio, 1)
	go runRecordingMic(j, done, res)
	time.Sleep(100 * time.Millisecond)
	if j.micState.Load() != 0 {
		t.Error("mic must default off")
	}
	j.micRequested.Store(true)
	time.Sleep(700 * time.Millisecond)
	j.micRequested.Store(false)
	time.Sleep(250 * time.Millisecond)
	if j.micState.Load() == 2 {
		t.Error("microphone should stop")
	}
	j.clock.finish()
	close(done)
	select {
	case a := <-res:
		if !a.used || len(a.pcm) < recAudioRate/4 || a.note != "" {
			t.Fatal("native audio capture failed", len(a.pcm), a.note)
		}
		if len(a.pcm) >= audioSampleAt(j.clock.tick(false))*2 {
			t.Fatal("off interval recorded")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("mic worker failed to stop")
	}
}
