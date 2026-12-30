package main

import (
	"image"
	imgcolor "image/color"
	"testing"
)

func TestOCRPassPlans(t *testing.T) {
	for _, c := range []struct {
		w, h, scale int
	}{{640, 480, 4}, {1000, 1000, 4}, {1001, 700, 3}, {1920, 1080, 3}, {7680, 2160, 3}} {
		tiles := ocrPasses(c.w, c.h)
		if len(tiles) < 2 {
			t.Fatal(c)
		}
		area := map[int]int{}
		for j, v := range tiles {
			if !v.Core.In(v.Bounds) || !v.Bounds.In(image.Rect(0, 0, c.w, c.h)) || v.Bounds.Dx()*v.Scale > 3000 || v.Bounds.Dy()*v.Scale > 3000 {
				t.Fatal(c, v)
			}
			area[v.Scale] += v.Core.Dx() * v.Core.Dy()
			for _, u := range tiles[:j] {
				if u.Scale == v.Scale && u.Core.Overlaps(v.Core) {
					t.Fatal("duplicate ownership", u, v)
				}
			}
		}
		if area[1] != c.w*c.h || area[c.scale] != c.w*c.h || area[2] != c.w*c.h || len(area) != 3 {
			t.Fatal(c, area)
		}
	}
}
func TestOCRBilinearTile(t *testing.T) {
	parent := image.NewNRGBA(image.Rect(0, 0, 5, 3))
	parent.SetNRGBA(2, 1, imgcolor.NRGBA{R: 0, A: 255})
	parent.SetNRGBA(3, 1, imgcolor.NRGBA{R: 200, A: 255})
	sub := parent.SubImage(image.Rect(2, 1, 4, 2)).(*image.NRGBA)
	out := ocrTileImage(sub, ocrTile{Bounds: image.Rect(0, 0, 2, 1), Scale: 2})
	want := []uint8{0, 50, 150, 200}
	for x, v := range want {
		if got := out.NRGBAAt(x, 0); got.R != v || got.A != 255 {
			t.Fatal(x, got)
		}
	}
	if parent.NRGBAAt(3, 1).R != 200 {
		t.Fatal("source mutated")
	}
}
func TestOCRTileRestore(t *testing.T) {
	tile := ocrTile{Bounds: image.Rect(90, 40, 250, 200), Core: image.Rect(100, 50, 240, 190), Scale: 3}
	words := []ocrWord{{Text: "small", X: 60, Y: 45, W: 30, H: 18}, {Text: "out", X: 0, Y: 0, W: 15, H: 15}, {Text: "edge", X: 460, Y: 90, W: 20, H: 20}, {Text: "invalid", X: 80, Y: 70, W: 0, H: 5}}
	got := ocrMapTile(words, tile, 300, 250)
	if len(got) != 1 || got[0].Text != "small" || got[0].X != 110 || got[0].Y != 55 || got[0].W != 10 || got[0].H != 6 {
		t.Fatal(got)
	}
	if b := wordBox(got[0], 1, 1, 500, 100); b != (ocrBox{610, 155, 620, 161}) {
		t.Fatal(b)
	}
}
func TestOCRMergeEnhancement(t *testing.T) {
	enhanced := []ocrWord{{Text: "Small", X: 20, Y: 15, W: 22, H: 8, Line: 10}, {Text: "second", X: 20, Y: 37, W: 36, H: 9, Line: 0}, {Text: "Small", X: 20.1, Y: 14.9, W: 22, H: 8, Line: 0}}
	base := []ocrWord{{Text: "SmaII", X: 19, Y: 14, W: 24, H: 10}, {Text: "header", X: 20, Y: 0, W: 45, H: 10}, {Text: "text", X: 46, Y: 16, W: 17, H: 7}}
	got := ocrMerge(enhanced, base)
	if len(got) != 4 {
		t.Fatal(got)
	}
	if s := ocrSelectedText(got, []bool{true, true, true, true}); s != "header\r\nSmall text\r\nsecond" {
		t.Fatal(s)
	}
}
func TestOCRTileNoDuplicateSeam(t *testing.T) {
	tiles := ocrTiles(2100, 300, 2, 3000)
	if len(tiles) != 2 {
		t.Fatal(tiles)
	}
	x := float64(tiles[0].Core.Max.X) - 1
	var got []ocrWord
	for _, tile := range tiles {
		got = append(got, ocrMapTile([]ocrWord{{Text: "edge", X: (x-float64(tile.Bounds.Min.X))*2 - 10, Y: 40, W: 20, H: 16}}, tile, 2100, 300)...)
	}
	if len(got) != 1 {
		t.Fatal(got)
	}
}

func TestOCRQualityFirstOrder(t *testing.T) {
	for _, d := range [][2]int{{640, 480}, {1920, 1080}} {
		tiles := ocrPasses(d[0], d[1])
		scale := 3
		if max(d[0], d[1]) <= 1000 {
			scale = 4
		}
		phase := 0
		for _, tile := range tiles {
			switch tile.Scale {
			case 1:
				if phase != 0 {
					t.Fatal("original pass out of order")
				}
			case scale:
				if phase == 2 {
					t.Fatal("quality pass out of order")
				}
				phase = 1
			case 2:
				if phase == 0 {
					t.Fatal("quality pass missing")
				}
				phase = 2
			default:
				t.Fatal(tile.Scale)
			}
		}
		if phase != 2 {
			t.Fatal("missing supplementary pass")
		}
	}
}
func TestOCRMergeAllScales(t *testing.T) {
	got := ocrMergeScales(map[int][]ocrWord{
		4: {{Text: "small", X: 10, Y: 10, W: 20, H: 7}},
		2: {{Text: "smaII", X: 10, Y: 10, W: 20, H: 7}, {Text: "medium", X: 35, Y: 10, W: 35, H: 8}},
		1: {{Text: "header", X: 10, Y: 0, W: 40, H: 9}},
	})
	if len(got) != 3 || ocrSelectedText(got, []bool{true, true, true}) != "header\r\nsmaII medium" {
		t.Fatal(got)
	}
	if got := ocrMergeScales(map[int][]ocrWord{1: {{Text: "partial", X: 0, Y: 0, W: 10, H: 8}}}); len(got) != 1 {
		t.Fatal(got)
	}
}
