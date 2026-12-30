package main

import (
	"bytes"
	"encoding/binary"
	"image"
	imgcolor "image/color"
	"math"
	"os"
	"testing"
	"time"
)

func recordingFixture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	g, e := newGIFStream(&b, 64, 48)
	if e != nil {
		t.Fatal(e)
	}
	pal := imgcolor.Palette{imgcolor.RGBA{20, 40, 220, 255}, imgcolor.RGBA{220, 20, 40, 255}}
	p := image.NewPaletted(image.Rect(0, 0, 64, 48), pal)
	if e = g.frame(p, 50); e != nil {
		t.Fatal(e)
	}
	p = image.NewPaletted(image.Rect(20, 10, 40, 30), pal)
	for i := range p.Pix {
		p.Pix[i] = 1
	}
	if e = g.frame(p, 50); e != nil {
		t.Fatal(e)
	}
	if e = g.close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestRecordedGIFDeltaReader(t *testing.T) {
	g, e := newRecordedGIFReader(bytes.NewReader(recordingFixture(t)))
	if e != nil {
		t.Fatal(e)
	}
	if delay, e := g.next(); e != nil || delay != 50 {
		t.Fatal(delay, e)
	}
	if delay, e := g.next(); e != nil || delay != 50 {
		t.Fatal(delay, e)
	}
	if g.canvas.RGBAAt(0, 0).B != 220 || g.canvas.RGBAAt(25, 15).R != 220 {
		t.Fatal("delta frame lost unchanged pixels")
	}
}
func TestRecordingAudioGaps(t *testing.T) {
	var a recordingAudio
	a.put(3, []byte{5, 6, 7, 8, 9, 10}, 5)
	a.put(7, []byte{1, 2}, 8)
	expected := []byte{0, 0, 0, 0, 0, 0, 5, 6, 7, 8, 0, 0, 0, 0, 1, 2}
	if !bytes.Equal(a.pcm, expected) {
		t.Fatalf("%v", a.pcm)
	}
	if audioSampleAt(time.Second) != 16000 || audioSampleAt(-time.Second) != 0 {
		t.Fatal("sample timeline")
	}
}
func TestRecordingAVIStreams(t *testing.T) {
	var pcm = make([]byte, recAudioRate*2)
	for n := recAudioRate / 4; n < recAudioRate*3/4; n++ {
		v := int16(math.Sin(float64(n)*2*math.Pi*440/recAudioRate) * 8000)
		binary.LittleEndian.PutUint16(pcm[n*2:], uint16(v))
	}
	f, e := os.CreateTemp(t.TempDir(), "test*.avi")
	if e != nil {
		t.Fatal(e)
	}
	frames, e := gifAudioAVI(bytes.NewReader(recordingFixture(t)), f, pcm, 10, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	if frames != 10 {
		t.Fatal(frames)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(f.Name())
	if e != nil {
		t.Fatal(e)
	}
	if string(b[:4]) != "RIFF" || int(binary.LittleEndian.Uint32(b[4:8])) != len(b)-8 || !bytes.Contains(b, []byte("MJPG")) {
		t.Fatal("header")
	}
	ix := bytes.LastIndex(b, []byte("idx1"))
	if ix < 0 || binary.LittleEndian.Uint32(b[ix+4:]) != 10*2*16 {
		t.Fatal("index")
	}
	movi := bytes.Index(b, []byte("movi"))
	if movi < 0 {
		t.Fatal("movi")
	}
	var audio []byte
	for pos := movi + 4; pos < ix; {
		tag := string(b[pos : pos+4])
		n := int(binary.LittleEndian.Uint32(b[pos+4:]))
		if tag == "01wb" {
			audio = append(audio, b[pos+8:pos+8+n]...)
		}
		pos += 8 + n + (n & 1)
	}
	if !bytes.Equal(audio, pcm) {
		t.Fatal("PCM changed")
	}
	if out := os.Getenv("SNIPDESK_AVI_SAMPLE_OUT"); out != "" {
		if e = os.WriteFile(out, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRecordingClockPause(t *testing.T) {
	c := recordingClock{last: time.Now().Add(-time.Second)}
	before := c.tick(true)
	time.Sleep(15 * time.Millisecond)
	paused := c.tick(true)
	if before < time.Second || paused != before {
		t.Fatal(before, paused)
	}
	c.tick(false)
	time.Sleep(15 * time.Millisecond)
	after := c.finish()
	if after <= before || c.tick(false) != after {
		t.Fatal(after)
	}
}
