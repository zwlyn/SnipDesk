package main

import (
	"image"
	"math"
	"sort"
	"strings"
)

// Each tile has a non-overlapping ownership region, with surrounding context
// to avoid cutting words at tile boundaries. All geometry is in source pixels.
type ocrTile struct {
	Bounds, Core image.Rectangle
	Scale        int
}

func ocrTiles(w, h, scale, limit int) []ocrTile {
	if w <= 0 || h <= 0 || scale <= 0 || limit < scale {
		return nil
	}
	maxSide := limit / scale
	margin := min(96, maxSide/6)
	step := maxSide - 2*margin
	if step < 1 {
		step = 1
	}
	var out []ocrTile
	for y := 0; y < h; {
		y2 := min(h, y+step)
		if h <= maxSide {
			y2 = h
		}
		for x := 0; x < w; {
			x2 := min(w, x+step)
			if w <= maxSide {
				x2 = w
			}
			core := image.Rect(x, y, x2, y2)
			bounds := image.Rect(max(0, x-margin), max(0, y-margin), min(w, x2+margin), min(h, y2+margin))
			out = append(out, ocrTile{bounds, core, scale})
			x = x2
		}
		y = y2
	}
	return out
}

// Always use the quality-first pipeline. Native-size results preserve context,
// the highest scale targets tiny glyphs, and 2x supplies a complementary pass.
// Highest scale is scheduled before 2x so partial results retain small text.
func ocrPasses(w, h int) []ocrTile {
	scale := 3
	if max(w, h) <= 1000 {
		scale = 4
	}
	out := ocrTiles(w, h, 1, 3000)
	out = append(out, ocrTiles(w, h, scale, 3000)...)
	return append(out, ocrTiles(w, h, 2, 3000)...)
}

// Prefer full context when readings disagree, but use agreement between
// independent preprocessing passes when the boxes describe the same token.
func ocrMergeScales(byScale map[int][]ocrWord) []ocrWord {
	primary := ocrMerge(nil, byScale[1])
	for _, scale := range []int{2, 3, 4} {
		primary = ocrMergeRecovery(primary, byScale[scale])
	}
	for j, word := range primary {
		type vote struct {
			n    int
			word ocrWord
		}
		counts := map[string]vote{}
		for _, scale := range []int{1, 2, 3, 4} {
			bestScore := 0.0
			var best ocrWord
			for _, v := range byScale[scale] {
				// Compare only similarly sized tokens, not a character within a phrase.
				iw := math.Min(word.X+word.W, v.X+v.W) - math.Max(word.X, v.X)
				ih := math.Min(word.Y+word.H, v.Y+v.H) - math.Max(word.Y, v.Y)
				if iw <= 0 || ih <= 0 {
					continue
				}
				overlap := iw * ih
				score := overlap / (word.W*word.H + v.W*v.H - overlap)
				if score >= .60 && score > bestScore {
					best, bestScore = v, score
				}
			}
			if bestScore > 0 {
				key := ocrCompact(best.Text)
				if key != "" {
					v := counts[key]
					if v.n == 0 {
						v.word = best
					}
					v.n++
					counts[key] = v
				}
			}
		}
		base := counts[ocrCompact(word.Text)].n
		for _, v := range counts {
			if v.n >= 2 && v.n > base {
				primary[j].Text = v.word.Text
				base = v.n
			}
		}
	}
	return primary
}

// Bilinear resize using center-of-pixel sampling; never changes the source.
func ocrTileImage(im *image.NRGBA, t ocrTile) *image.NRGBA {
	w, h := t.Bounds.Dx(), t.Bounds.Dy()
	s := t.Scale
	dst := image.NewNRGBA(image.Rect(0, 0, w*s, h*s))
	if s == 1 {
		for y := 0; y < h; y++ {
			p := im.PixOffset(im.Rect.Min.X+t.Bounds.Min.X, im.Rect.Min.Y+t.Bounds.Min.Y+y)
			copy(dst.Pix[y*dst.Stride:y*dst.Stride+w*4], im.Pix[p:p+w*4])
		}
		return dst
	}
	type sample struct{ a, b, weight int }
	axis := func(n int) []sample {
		v := make([]sample, n*s)
		for i := range v {
			p := (float64(i)+.5)/float64(s) - .5
			p = math.Max(0, math.Min(float64(n-1), p))
			a := int(p)
			v[i] = sample{a, min(n-1, a+1), int(math.Round((p - float64(a)) * 256))}
		}
		return v
	}
	xs, ys := axis(w), axis(h)
	for y, sy := range ys {
		p0 := im.PixOffset(im.Rect.Min.X+t.Bounds.Min.X, im.Rect.Min.Y+t.Bounds.Min.Y+sy.a)
		p1 := im.PixOffset(im.Rect.Min.X+t.Bounds.Min.X, im.Rect.Min.Y+t.Bounds.Min.Y+sy.b)
		for x, sx := range xs {
			d := y*dst.Stride + 4*x
			a, b := sx.a*4, sx.b*4
			wx, wy := sx.weight, sy.weight
			for c := 0; c < 4; c++ {
				u := int(im.Pix[p0+a+c])*(256-wx) + int(im.Pix[p0+b+c])*wx
				v := int(im.Pix[p1+a+c])*(256-wx) + int(im.Pix[p1+b+c])*wx
				dst.Pix[d+c] = byte((u*(256-wy) + v*wy + 32768) >> 16)
			}
		}
	}
	return dst
}
func ocrMapTile(words []ocrWord, t ocrTile, w, h int) []ocrWord {
	var out []ocrWord
	for _, v := range words {
		if strings.TrimSpace(v.Text) == "" || v.W <= 0 || v.H <= 0 || math.IsNaN(v.X+v.Y+v.W+v.H) || math.IsInf(v.X+v.Y+v.W+v.H, 0) {
			continue
		}
		s := float64(t.Scale)
		x1 := float64(t.Bounds.Min.X) + v.X/s
		y1 := float64(t.Bounds.Min.Y) + v.Y/s
		x2 := x1 + v.W/s
		y2 := y1 + v.H/s
		cx, cy := (x1+x2)/2, (y1+y2)/2
		if cx < float64(t.Core.Min.X) || cx >= float64(t.Core.Max.X) || cy < float64(t.Core.Min.Y) || cy >= float64(t.Core.Max.Y) {
			continue
		}
		// Reject words visibly clipped by internal tile edges; the overlap or
		// original-size pass can supply the complete word instead.
		if (t.Bounds.Min.X > 0 && x1 <= float64(t.Bounds.Min.X)+.5) || (t.Bounds.Min.Y > 0 && y1 <= float64(t.Bounds.Min.Y)+.5) || (t.Bounds.Max.X < w && x2 >= float64(t.Bounds.Max.X)-.5) || (t.Bounds.Max.Y < h && y2 >= float64(t.Bounds.Max.Y)-.5) {
			continue
		}
		x1 = math.Max(0, x1)
		y1 = math.Max(0, y1)
		x2 = math.Min(float64(w), x2)
		y2 = math.Min(float64(h), y2)
		if x2 <= x1 || y2 <= y1 {
			continue
		}
		v.X, v.Y, v.W, v.H = x1, y1, x2-x1, y2-y1
		out = append(out, v)
	}
	return out
}
func ocrSameArea(a, b ocrWord) bool {
	iw := math.Min(a.X+a.W, b.X+b.W) - math.Max(a.X, b.X)
	ih := math.Min(a.Y+a.H, b.Y+b.H) - math.Max(a.Y, b.Y)
	return iw > 0 && ih > 0 && ih >= .65*math.Min(a.H, b.H) && iw*ih >= .65*math.Min(a.W*a.H, b.W*b.H)
}

// Enhanced results are preferred; original-size results fill missing regions.
// Spatial bins avoid quadratic comparisons for large text-heavy captures.
func ocrMerge(primary, fallback []ocrWord) []ocrWord {
	var out []ocrWord
	bins := make(map[[2]int][]int)
	const size = 64
	cells := func(v ocrWord, f func([2]int)) {
		for y := int(math.Floor(v.Y / size)); y <= int(math.Floor((v.Y+v.H)/size)); y++ {
			for x := int(math.Floor(v.X / size)); x <= int(math.Floor((v.X+v.W)/size)); x++ {
				f([2]int{x, y})
			}
		}
	}
	for _, pass := range [][]ocrWord{primary, fallback} {
		for _, v := range pass {
			duplicate := false
			cells(v, func(k [2]int) {
				if duplicate {
					return
				}
				for _, j := range bins[k] {
					if ocrSameArea(v, out[j]) {
						duplicate = true
						break
					}
				}
			})
			if !duplicate {
				idx := len(out)
				out = append(out, v)
				cells(v, func(k [2]int) { bins[k] = append(bins[k], idx) })
			}
		}
	}
	// Rebuild reading order because each tile has its own line numbering.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Y == out[j].Y {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	type row struct {
		top, bottom float64
		words       []ocrWord
	}
	var rows []row
	for _, v := range out {
		best := -1
		score := 0.0
		for j := len(rows) - 1; j >= 0; j-- {
			r := rows[j]
			if r.bottom < v.Y {
				continue
			}
			overlap := math.Min(r.bottom, v.Y+v.H) - math.Max(r.top, v.Y)
			ratio := overlap / math.Min(r.bottom-r.top, v.H)
			if ratio >= .55 && ratio > score {
				best = j
				score = ratio
			}
		}
		if best < 0 {
			rows = append(rows, row{v.Y, v.Y + v.H, []ocrWord{v}})
		} else {
			rows[best].words = append(rows[best].words, v)
		}
	}
	out = out[:0]
	for j, r := range rows {
		sort.SliceStable(r.words, func(a, b int) bool { return r.words[a].X < r.words[b].X })
		for _, v := range r.words {
			v.Line = j
			out = append(out, v)
		}
	}
	return out
}
