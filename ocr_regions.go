package main

import (
	"image"
	imgcolor "image/color"
	"image/draw"
	"math"
	"strings"
)

type ocrRegionSlot struct {
	Source, Dest image.Rectangle
	Scale        int
}
type ocrRegionPage struct {
	Slots         []ocrRegionSlot
	Width, Height int
}

// White-padded independent text regions, packed vertically for efficient OCR.
func ocrRegionPages(regions []image.Rectangle, limit int) []ocrRegionPage {
	const pad = 32
	var pages []ocrRegionPage
	var page ocrRegionPage
	flush := func() {
		if len(page.Slots) > 0 {
			pages = append(pages, page)
			page = ocrRegionPage{}
		}
	}
	for _, r := range regions {
		if r.Empty() || r.Dx()+2*pad > limit || r.Dy()+2*pad > limit {
			continue
		}
		scale := min(4, max(1, int(math.Ceil(44/float64(max(1, r.Dy()-8))))))
		scale = min(scale, min((limit-2*pad)/r.Dx(), (limit-2*pad)/r.Dy()))
		if scale < 1 {
			continue
		}
		w, h := r.Dx()*scale, r.Dy()*scale
		if page.Height+h+2*pad > limit || len(page.Slots) >= 24 {
			flush()
		}
		dest := image.Rect(pad, page.Height+pad, pad+w, page.Height+pad+h)
		page.Slots = append(page.Slots, ocrRegionSlot{r, dest, scale})
		page.Width = max(page.Width, w+2*pad)
		page.Height += h + 2*pad
	}
	flush()
	return pages
}
func ocrRegionPageImage(im *image.NRGBA, page ocrRegionPage) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, page.Width, page.Height))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(imgcolor.White), image.Point{}, draw.Src)
	for _, s := range page.Slots {
		tile := ocrTileImage(im, ocrTile{Bounds: s.Source, Core: s.Source, Scale: 1})
		norm := ocrContrast(tile)
		enlarged := ocrTileImage(norm, ocrTile{Bounds: norm.Bounds(), Core: norm.Bounds(), Scale: s.Scale})
		draw.Draw(dst, s.Dest, enlarged, image.Point{}, draw.Src)
	}
	return dst
}
func ocrMapRegionPage(words []ocrWord, page ocrRegionPage) []ocrWord {
	var result []ocrWord
	for _, w := range words {
		if strings.TrimSpace(w.Text) == "" || w.W <= 0 || w.H <= 0 || math.IsNaN(w.X+w.Y+w.W+w.H) || math.IsInf(w.X+w.Y+w.W+w.H, 0) {
			continue
		}
		cx, cy := w.X+w.W/2, w.Y+w.H/2
		for _, s := range page.Slots {
			d := s.Dest
			if cx < float64(d.Min.X) || cx >= float64(d.Max.X) || cy < float64(d.Min.Y) || cy >= float64(d.Max.Y) {
				continue
			}
			x1, y1 := math.Max(w.X, float64(d.Min.X)), math.Max(w.Y, float64(d.Min.Y))
			x2, y2 := math.Min(w.X+w.W, float64(d.Max.X)), math.Min(w.Y+w.H, float64(d.Max.Y))
			if x2 <= x1 || y2 <= y1 {
				break
			}
			k := float64(s.Scale)
			w.X = float64(s.Source.Min.X) + (x1-float64(d.Min.X))/k
			w.Y = float64(s.Source.Min.Y) + (y1-float64(d.Min.Y))/k
			w.W = (x2 - x1) / k
			w.H = (y2 - y1) / k
			result = append(result, w)
			break
		}
	}
	return result
}
