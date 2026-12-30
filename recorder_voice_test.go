package main

import (
	"encoding/binary"
	"math"
	"testing"
)

func voiceBlock(amplitude float64) []byte {
	b := make([]byte, 640)
	for i := 0; i < len(b)/2; i++ {
		binary.LittleEndian.PutUint16(b[i*2:], uint16(int16(math.Round(amplitude*math.Sin(2*math.Pi*float64(i)/32)))))
	}
	return b
}
func voiceRMS(b []byte) float64 {
	var s float64
	for i := 0; i < len(b)/2; i++ {
		v := float64(int16(binary.LittleEndian.Uint16(b[i*2:])))
		s += v * v
	}
	return math.Sqrt(s / float64(len(b)/2))
}
func TestVoiceGainQuietSpeech(t *testing.T) {
	var v voiceGain
	in := voiceBlock(1200)
	out := make([]byte, len(in))
	level := v.process(in, out)
	ratio := voiceRMS(out) / voiceRMS(in)
	if ratio < 4.8 || ratio > 5.01 || level <= 0 {
		t.Fatalf("gain %.2f, meter %d", ratio, level)
	}
}
func TestVoiceGainSilence(t *testing.T) {
	var v voiceGain
	in := make([]byte, 640)
	out := make([]byte, 640)
	if v.process(in, out) != 0 || voiceRMS(out) != 0 {
		t.Fatal("silence changed")
	}
}
func TestVoiceGainNoiseFloor(t *testing.T) {
	var v voiceGain
	in := voiceBlock(50)
	out := make([]byte, len(in))
	v.process(in, out)
	if voiceRMS(out) != voiceRMS(in) {
		t.Fatal("noise floor boosted")
	}
}
func TestVoiceGainLoudAfterQuiet(t *testing.T) {
	var v voiceGain
	quiet := voiceBlock(1000)
	out := make([]byte, len(quiet))
	v.process(quiet, out)
	loud := voiceBlock(32767)
	v.process(loud, out)
	for i := 0; i < len(out)/2; i++ {
		n := int(int16(binary.LittleEndian.Uint16(out[2*i:])))
		if n > 31127 || n < -31127 {
			t.Fatalf("peak clipped: %d", n)
		}
	}
	if v.gain >= 5 || v.gain <= 1 {
		t.Fatal("gain did not adapt gradually")
	}
}
func TestVoiceGainPreservesInputAndLength(t *testing.T) {
	var v voiceGain
	in := voiceBlock(1200)
	old := append([]byte(nil), in...)
	out := make([]byte, len(in))
	v.process(in, out)
	for i := range in {
		if in[i] != old[i] {
			t.Fatal("native input altered")
		}
	}
	if len(out) != len(in) {
		t.Fatal("duration changed")
	}
}
func TestVoiceGainRecoversAfterLoud(t *testing.T) {
	var v voiceGain
	out := make([]byte, 640)
	v.process(voiceBlock(30000), out)
	quiet := voiceBlock(1200)
	for i := 0; i < 40; i++ {
		v.process(quiet, out)
	}
	if voiceRMS(out)/voiceRMS(quiet) < 4.8 {
		t.Fatal("gain did not recover")
	}
}
