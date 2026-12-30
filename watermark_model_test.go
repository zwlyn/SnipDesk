package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestWatermarkTemplate(t *testing.T) {
	at := time.Date(2026, 12, 3, 12, 5, 7, 0, time.UTC)
	got := resolveWatermark("{user} · {datetime} / {date} {time} {computer} {app}", at, "alice", "PC")
	if got != "alice · 2026-12-03 12:05:07 / 2026-12-03 12:05:07 PC SnipDesk" {
		t.Fatal(got)
	}
}
func TestWatermarkNormalize(t *testing.T) {
	s := normalizedWatermark(WatermarkSpec{Template: strings.Repeat("字", 150) + "\x00", Style: 9, Position: -1, Size: 500, Opacity: 0, Color: 20, CustomRGB: 0xffffffff})
	if len([]rune(s.Template)) != 120 || s.Style != 2 || s.Position != 0 || s.Size != 128 || s.Opacity != 5 || s.Color != 6 || s.CustomRGB != 0xffffff {
		t.Fatal(s)
	}
}
func TestWatermarkNinePositions(t *testing.T) {
	s := defaultWatermark()
	s.Style = 0
	for p := 0; p < 9; p++ {
		s.Position = p
		pts := watermarkPositions(500, 300, 100, 50, s)
		if len(pts) != 1 {
			t.Fatal(pts)
		}
		q := pts[0]
		if q.X != []int{14, 200, 386}[p%3] || q.Y != []int{14, 125, 236}[p/3] {
			t.Fatal(p, q)
		}
	}
}
func TestWatermarkCentered(t *testing.T) {
	s := defaultWatermark()
	s.Style = 1
	s.Position = 8
	p := watermarkPositions(500, 300, 100, 50, s)
	if len(p) != 1 || p[0] != (watermarkPoint{200, 125}) {
		t.Fatal(p)
	}
}
func TestWatermarkTileLayout(t *testing.T) {
	s := defaultWatermark()
	p := watermarkPositions(1920, 1080, 180, 90, s)
	if len(p) < 5 {
		t.Fatal(p)
	}
	seen := map[watermarkPoint]bool{}
	for _, q := range p {
		if q.X >= 1920 || q.X+180 <= 0 || q.Y >= 1080 || q.Y+90 <= 0 || seen[q] {
			t.Fatal(q)
		}
		seen[q] = true
	}
	if n := len(watermarkPositions(20000, 5000, 20, 10, s)); n > 800 || n == 0 {
		t.Fatal(n)
	}
}
func TestWatermarkRotationBounds(t *testing.T) {
	w, h := watermarkRotatedSize(200, 40, -30)
	if w < 192 || w > 195 || h < 133 || h > 136 {
		t.Fatal(w, h)
	}
	w, h = watermarkRotatedSize(200, 40, 0)
	if w != 200 || h != 40 {
		t.Fatal(w, h)
	}
}
func TestWatermarkSettingsRoundTrip(t *testing.T) {
	s := defaults()
	s.Watermark = WatermarkSpec{Template: "{date} 内部", Style: 0, Position: 3, Size: 45, Opacity: 60, Color: 6, CustomRGB: 0x123456}
	b, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	r := defaults()
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	normalizeSettings(&r)
	if s != r {
		t.Fatal(s, r)
	}
	r = defaults()
	if e = json.Unmarshal([]byte(`{"CaptureKey":113}`), &r); e != nil {
		t.Fatal(e)
	}
	normalizeSettings(&r)
	if r.Watermark != defaultWatermark() || r.CaptureKey != 113 {
		t.Fatal(r)
	}
}
