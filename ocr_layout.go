package main

import (
	"image"
	"math"
	"sort"
	"strings"
	"unicode"
)

func ocrLuma(im *image.NRGBA, x, y int) int {
	p := im.PixOffset(x+im.Rect.Min.X, y+im.Rect.Min.Y)
	return (77*int(im.Pix[p]) + 150*int(im.Pix[p+1]) + 29*int(im.Pix[p+2]) + 128) >> 8
}

// Reversible geometry, non-destructive tonal preprocessing. Never modifies the source.
// Dark UI is inverted to dark-on-light. Percentile stretching avoids amplifying a few outliers.
func ocrContrast(im *image.NRGBA) *image.NRGBA {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	if w == 0 || h == 0 {
		return im
	}
	var hist [256]int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			hist[ocrLuma(im, x, y)]++
		}
	}
	quant := func(q float64) int {
		target := int(float64(w*h) * q)
		n := 0
		for i, v := range hist {
			n += v
			if n > target {
				return i
			}
		}
		return 255
	}
	lo, hi, mid := quant(.01), quant(.99), quant(.50)
	if hi-lo < 32 {
		lo, hi = 0, 255
	}
	invert := mid < 110
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := max(0, min(255, (ocrLuma(im, x, y)-lo)*255/(hi-lo)))
			if invert {
				v = 255 - v
			}
			p := dst.PixOffset(x, y)
			dst.Pix[p] = byte(v)
			dst.Pix[p+1] = byte(v)
			dst.Pix[p+2] = byte(v)
			dst.Pix[p+3] = 255
		}
	}
	return dst
}

// Text-like horizontal edge clusters. Large empty column gaps split table cells
// so the recognizer need not infer a multi-column layout. Candidates are only
// regions to OCR, not fabricated words or recognition boxes.
func ocrLayoutRegions(im *image.NRGBA) []image.Rectangle {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	if w < 5 || h < 5 {
		return nil
	}
	edges := make([]byte, w*h)
	counts := make([]int, h)
	for y := 0; y < h; y++ {
		prev := ocrLuma(im, 0, y)
		for x := 1; x < w; x++ {
			v := ocrLuma(im, x, y)
			if absIntOCR(v-prev) >= 30 {
				edges[y*w+x] = 1
				counts[y]++
			}
			prev = v
		}
	}
	type band struct{ a, b int }
	var bands []band
	for y := 0; y < h; {
		if counts[y] < 3 {
			y++
			continue
		}
		a, last := y, y
		y++
		for y < h && y-last <= 4 {
			if counts[y] >= 3 {
				last = y
			}
			y++
		}
		if last-a+1 >= 4 && last-a+1 <= 72 {
			bands = append(bands, band{a, last + 1})
		}
	}
	var out []image.Rectangle
	for _, b := range bands {
		height := b.b - b.a
		gap := max(18, height*2)
		first, last := -1, -1
		emit := func() {
			if first >= 0 && last-first >= 3 {
				out = append(out, image.Rect(max(0, first-6), max(0, b.a-4), min(w, last+7), min(h, b.b+4)))
			}
		}
		for x := 0; x < w; x++ {
			n := 0
			for y := b.a; y < b.b; y++ {
				n += int(edges[y*w+x])
			}
			if n == 0 {
				continue
			}
			if first < 0 {
				first = x
			} else if x-last > gap {
				emit()
				first = x
			}
			last = x
		}
		emit()
	}
	return out
}
func absIntOCR(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Check actual edge coverage, not just whether a region contains a single word.
// This detects missing table cells and missing words at the ends of lines.
func ocrUncoveredRegions(im *image.NRGBA, regions []image.Rectangle, words []ocrWord, limit int) []image.Rectangle {
	type candidate struct {
		r       image.Rectangle
		missing float64
	}
	var candidates []candidate
	for _, r := range regions {
		covered := make([]bool, r.Dx())
		for _, v := range words {
			if v.Y+v.H <= float64(r.Min.Y+3) || v.Y >= float64(r.Max.Y-3) {
				continue
			}
			a := max(r.Min.X, int(math.Floor(v.X))-1)
			b := min(r.Max.X, int(math.Ceil(v.X+v.W))+1)
			for x := a; x < b; x++ {
				covered[x-r.Min.X] = true
			}
		}
		total, missing := 0, 0
		for x := r.Min.X + 1; x < r.Max.X; x++ {
			n := 0
			for y := r.Min.Y; y < r.Max.Y; y++ {
				if absIntOCR(ocrLuma(im, x, y)-ocrLuma(im, x-1, y)) >= 30 {
					n++
				}
			}
			if n >= 2 {
				total++
				if !covered[x-r.Min.X] {
					missing++
				}
			}
		}
		if missing >= 3 && total > 0 && float64(missing)/float64(total) >= .09 {
			candidates = append(candidates, candidate{r, float64(missing) / float64(total)})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].missing > candidates[j].missing })
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	out := make([]image.Rectangle, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, c.r)
	}
	return out
}
func ocrCompact(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}

// Only replace overlapping partial tokens when the longer candidate actually
// contains the old reading. No dictionary correction of business identifiers.
func ocrRecoverFragments(primary, fallback []ocrWord) []ocrWord {
	out := append([]ocrWord(nil), primary...)
	for _, v := range fallback {
		var hits []int
		for j, a := range out {
			if ocrSameArea(a, v) {
				hits = append(hits, j)
			}
		}
		if len(hits) == 0 {
			continue
		}
		sort.Slice(hits, func(i, j int) bool { return out[hits[i]].X < out[hits[j]].X })
		var b strings.Builder
		left, right := math.Inf(1), math.Inf(-1)
		for _, j := range hits {
			a := out[j]
			b.WriteString(ocrCompact(a.Text))
			left = math.Min(left, a.X)
			right = math.Max(right, a.X+a.W)
		}
		old, newText := b.String(), ocrCompact(v.Text)
		if old == "" || len([]rune(newText)) <= len([]rune(old)) || !strings.Contains(newText, old) || v.W < (right-left)*.95 || v.X > left+2 || v.X+v.W < right-2 {
			continue
		}
		skip := map[int]bool{}
		for _, j := range hits {
			skip[j] = true
		}
		next := make([]ocrWord, 0, len(out)-len(hits)+1)
		for j, a := range out {
			if !skip[j] {
				next = append(next, a)
			}
		}
		out = append(next, v)
	}
	return out
}
func ocrMergeRecovery(primary, fallback []ocrWord) []ocrWord {
	return ocrMerge(ocrRecoverFragments(primary, fallback), fallback)
}
