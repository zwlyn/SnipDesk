package main

import (
	"math"
	"strings"
	"time"
)

// Style: corner, diagonal, tile. Position: row-major 3x3. Color: automatic, black, white, gray, blue, red.
type WatermarkSpec struct {
	Template                              string
	Style, Position, Size, Opacity, Color int
	CustomRGB                             uint32
}

func defaultWatermark() WatermarkSpec {
	return WatermarkSpec{Template: "仅内部使用", Style: 2, Position: 8, Size: 26, Opacity: 15, Color: 0}
}
func normalizedWatermark(s WatermarkSpec) WatermarkSpec {
	s.Template = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(s.Template, "\x00", ""), "\r", " "), "\n", " ")
	r := []rune(s.Template)
	if len(r) > 120 {
		s.Template = string(r[:120])
	}
	s.Style = max(0, min(2, s.Style))
	s.Position = max(0, min(8, s.Position))
	s.Size = max(8, min(128, s.Size))
	s.Opacity = max(5, min(100, s.Opacity))
	s.Color = max(0, min(6, s.Color))
	s.CustomRGB &= 0xffffff
	return s
}
func resolveWatermark(t string, at time.Time, user, computer string) string {
	return strings.NewReplacer("{datetime}", at.Format("2006-01-02 15:04:05"), "{date}", at.Format("2006-01-02"), "{time}", at.Format("15:04:05"), "{user}", user, "{computer}", computer, "{app}", "SnipDesk").Replace(t)
}

// Bounding dimensions for a rotated raster; shared by fitting and rendering.
func watermarkRotatedSize(w, h int, angle float64) (int, int) {
	s, c := math.Sincos(angle * math.Pi / 180)
	return max(1, int(math.Ceil(math.Abs(c)*float64(w)+math.Abs(s)*float64(h)))), max(1, int(math.Ceil(math.Abs(s)*float64(w)+math.Abs(c)*float64(h))))
}

type watermarkPoint struct{ X, Y int }

func watermarkPositions(w, h, tw, th int, s WatermarkSpec) []watermarkPoint {
	if w < 1 || h < 1 || tw < 1 || th < 1 {
		return nil
	}
	margin := min(14, max(0, min(w-tw, h-th)/2))
	if s.Style != 2 {
		p := s.Position
		if s.Style == 1 {
			p = 4
		}
		xs := []int{margin, (w - tw) / 2, w - tw - margin}
		ys := []int{margin, (h - th) / 2, h - th - margin}
		return []watermarkPoint{{max(0, xs[p%3]), max(0, ys[p/3])}}
	}
	// Center a staggered grid, keep a practical minimum pitch even on very large images.
	sx, sy := max(110, tw+max(24, s.Size)), max(75, th+max(18, s.Size/2))
	for (w/sx+2)*(h/sy+2) > 800 {
		sx += max(1, sx/5)
		sy += max(1, sy/5)
	}
	out := []watermarkPoint{}
	nx, ny := max(1, (w+sx-1)/sx), max(1, (h+sy-1)/sy)
	for y := 0; y < ny; y++ {
		for x := 0; x < nx; x++ {
			px := (w-(nx-1)*sx-tw)/2 + x*sx
			if y%2 == 1 && nx > 1 {
				px += sx / 4
			}
			py := (h-(ny-1)*sy-th)/2 + y*sy
			if px < w && px+tw > 0 && py < h && py+th > 0 {
				out = append(out, watermarkPoint{px, py})
			}
		}
	}
	return out
}
