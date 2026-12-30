package main

import (
	"image"
	imgcolor "image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

func TestOCRRegionPagesPaddingAndMapping(t *testing.T) {
	regions := []image.Rectangle{image.Rect(100, 40, 155, 70), image.Rect(400, 150, 430, 165)}
	pages := ocrRegionPages(regions, 3000)
	if len(pages) != 1 || len(pages[0].Slots) != 2 {
		t.Fatal(pages)
	}
	p := pages[0]
	var fake []ocrWord
	for _, s := range p.Slots {
		if s.Scale < 1 || s.Dest.Min.X < 32 || !s.Dest.In(image.Rect(0, 0, p.Width, p.Height)) {
			t.Fatal(s)
		}
		fake = append(fake, ocrWord{Text: "test", X: float64(s.Dest.Min.X + 2*s.Scale), Y: float64(s.Dest.Min.Y + 3*s.Scale), W: float64(8 * s.Scale), H: float64(6 * s.Scale)})
	}
	fake = append(fake, ocrWord{Text: "padding", X: 0, Y: 0, W: 10, H: 10})
	out := ocrMapRegionPage(fake, p)
	if len(out) != 2 {
		t.Fatal(out)
	}
	for i, w := range out {
		if w.X != float64(regions[i].Min.X+2) || w.Y != float64(regions[i].Min.Y+3) || w.W != 8 || w.H != 6 {
			t.Fatal(w)
		}
	}
}
func TestOCRRegionPageContrast(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 50, 30))
	draw.Draw(im, im.Bounds(), image.NewUniform(imgcolor.NRGBA{20, 20, 20, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(15, 10, 30, 20), image.NewUniform(imgcolor.White), image.Point{}, draw.Src)
	p := ocrRegionPages([]image.Rectangle{im.Bounds()}, 3000)[0]
	out := ocrRegionPageImage(im, p)
	s := p.Slots[0]
	if out.NRGBAAt(0, 0).R != 255 || out.NRGBAAt(s.Dest.Min.X+20*s.Scale, s.Dest.Min.Y+15*s.Scale).R > 20 || im.NRGBAAt(0, 0).R != 20 {
		t.Fatal("background, polarity or source mutation")
	}
}
func TestOCRRegionPagesSize(t *testing.T) {
	var regions []image.Rectangle
	for i := 0; i < 80; i++ {
		regions = append(regions, image.Rect(0, i*30, 1200, i*30+25))
	}
	n := 0
	for _, p := range ocrRegionPages(regions, 3000) {
		if p.Width > 3000 || p.Height > 3000 {
			t.Fatal(p)
		}
		n += len(p.Slots)
	}
	if n != len(regions) {
		t.Fatal(n)
	}
}

// The screenshot is supplied by the caller, not embedded in the app or archive.
// This tests region detection and mapping, not actual Windows OCR recognition.
func TestOCRUserSampleFiveMissingCells(t *testing.T) {
	path := os.Getenv("SNIPDESK_OCR_SAMPLE")
	if path == "" {
		t.Skip("sample path not provided")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	src, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	im := image.NewNRGBA(src.Bounds())
	draw.Draw(im, im.Bounds(), src, src.Bounds().Min, draw.Src)
	if im.Bounds().Dx() != 1740 || im.Bounds().Dy() != 1349 {
		t.Fatal(im.Bounds())
	}
	targets := []image.Point{{1210, 410}, {780, 469}, {1210, 527}, {1210, 642}, {1210, 700}}
	regions := ocrLayoutRegions(im)
	var known []ocrWord
	for _, r := range regions {
		missing := false
		for _, p := range targets {
			if p.In(r) {
				missing = true
			}
		}
		if !missing {
			known = append(known, ocrWord{Text: "mock known", X: float64(r.Min.X), Y: float64(r.Min.Y), W: float64(r.Dx()), H: float64(r.Dy())})
		}
	}
	missing := ocrUncoveredRegions(im, regions, known, len(regions))
	pages := ocrRegionPages(missing, 3000)
	for _, p := range targets {
		found := false
		for _, page := range pages {
			for _, slot := range page.Slots {
				if p.In(slot.Source) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("missing cell not scheduled: %v", p)
		}
	}
	t.Logf("%d layout regions; %d mock uncovered regions in %d packed pages; all five targets scheduled", len(regions), len(missing), len(pages))
}
