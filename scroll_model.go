package main

import (
	"errors"
	"math"
	"sort"
)

// Pixels are top-down BGRX; alpha is deliberately ignored (GDI does not set it).
type scrollFrame struct {
	w, h int
	pix  []byte
}

const scrollPixelLimit = 40_000_000
const scrollHeightLimit = 60000

func (f scrollFrame) valid() bool {
	return f.w > 0 && f.h > 0 && int64(f.w)*int64(f.h) <= scrollPixelLimit && len(f.pix) == f.w*f.h*4
}
func scrollRowDiff(a, b scrollFrame, ya, yb int) float64 {
	// Sample interior columns; ignore the rightmost scrollbar and outer border.
	left, right := min(3, a.w/8), max(1, a.w-max(4, min(24, a.w/12)))
	if right <= left {
		left, right = 0, a.w
	}
	step := max(1, (right-left)/160)
	sum, n := 0, 0
	for x := left; x < right; x += step {
		i, j := (ya*a.w+x)*4, (yb*b.w+x)*4
		for c := 0; c < 3; c++ {
			v := int(a.pix[i+c]) - int(b.pix[j+c])
			if v < 0 {
				v = -v
			}
			sum += v
			n++
		}
	}
	return float64(sum) / float64(max(1, n))
}
func scrollSame(a, b scrollFrame) bool {
	if !a.valid() || !b.valid() || a.w != b.w || a.h != b.h {
		return false
	}
	sum := 0.0
	changed := 0
	for y := 0; y < a.h; y++ {
		d := scrollRowDiff(a, b, y, y)
		sum += d
		if d > 1.5 {
			changed++
		}
	}
	return sum/float64(a.h) < 0.35 && changed <= max(1, a.h/100)
}

type scrollMatch struct {
	shift, top, bottom int
	score              float64
}

// Sample dense horizontal blocks once per frame. Row signatures make the
// all-offset search cheap; verification uses actual sampled RGB pixels.
const scrollBands = 8
const scrollBins = 4
const scrollFeatures = scrollBands * scrollBins

type scrollRows struct {
	f   scrollFrame
	sig [][scrollFeatures]uint8
	xs  []int
	ink []bool
}

func makeScrollRows(f scrollFrame) scrollRows {
	left, right := min(3, f.w/8), f.w-max(4, min(24, f.w/12))
	if right <= left {
		left, right = 0, f.w
	}
	r := scrollRows{f: f, sig: make([][scrollFeatures]uint8, f.h), xs: make([]int, scrollFeatures*8), ink: make([]bool, f.h)}
	for i := range r.xs {
		r.xs[i] = left + (2*i+1)*(right-left)/(2*len(r.xs))
	}
	for y := 0; y < f.h; y++ {
		low, high := 255, 0
		for k := 0; k < scrollFeatures; k++ {
			sum := 0
			for _, x := range r.xs[k*8 : k*8+8] {
				j := (y*f.w + x) * 4
				v := (int(f.pix[j]) + 2*int(f.pix[j+1]) + int(f.pix[j+2])) / 4
				low = min(low, v)
				high = max(high, v)
				sum += v
			}
			r.sig[y][k] = uint8(sum / 8)
		}
		r.ink[y] = high-low >= 16
	}
	return r
}

// Cap the influence of one moving cursor, caret, or changing cell. Do not
// discard a whole column: sparse tables often have only one informative cell.
func scrollSigDiff(a, b *scrollRows, ya, yb int) int {
	sum := 0
	for k, v := range a.sig[ya] {
		sum += min(40, absScroll(int(v)-int(b.sig[yb][k])))
	}
	return sum
}
func scrollPixelDiff(a, b *scrollRows, ya, yb int) float64 {
	sum := 0
	for _, x := range a.xs {
		i, j := (ya*a.f.w+x)*4, (yb*b.f.w+x)*4
		for c := 0; c < 3; c++ {
			sum += min(64, absScroll(int(a.f.pix[i+c])-int(b.f.pix[j+c])))
		}
	}
	return float64(sum) / float64(len(a.xs)*3)
}

type scrollCandidate struct {
	d        int
	score    float64
	evidence int
	rows     int
}

func scrollMatchFrames(a, b scrollFrame) (scrollMatch, error) {
	if !a.valid() || !b.valid() || a.w != b.w || a.h != b.h {
		return scrollMatch{}, errors.New("截图尺寸不一致")
	}
	if scrollSame(a, b) {
		return scrollMatch{}, nil
	}
	ar, br := makeScrollRows(a), makeScrollRows(b)
	h := a.h
	same := make([]int, h)
	for y := range same {
		same[y] = scrollSigDiff(&ar, &br, y, y)
	}
	top, bot := 0, 0
	// A fixed band can occupy more than a third of the viewport. A few
	// changed pixels in it should not prevent matching the scrolling body.
	for top < h*45/100 && same[top] <= 10 && scrollPixelDiff(&ar, &br, top, top) <= 0.6 {
		top++
	}
	for bot < h*45/100 && same[h-1-bot] <= 10 && scrollPixelDiff(&ar, &br, h-1-bot, h-1-bot) <= 0.6 {
		bot++
	}
	// Don't classify a large uniform page margin as a fixed band blindly.
	if top == h*45/100 {
		top = 0
	}
	if bot == h*45/100 {
		bot = 0
	}
	span := h - top - bot
	maxD := span - max(12, min(24, span/12))
	if maxD < 1 {
		return scrollMatch{}, errors.New("可匹配内容太少")
	}
	score := func(d int, verify bool) scrollCandidate {
		start, end := top, h-bot-d
		if d < 0 {
			start, end = top-d, h-bot
		}
		n := end - start
		step := 1
		if !verify {
			step = max(1, n/100)
		}
		sum, weight := 0.0, 0.0
		evidence, good := 0, 0
		for y := start; y < end; y += step {
			sd := same[y]
			dif := float64(scrollSigDiff(&ar, &br, y+d, y)) / scrollFeatures
			base := float64(sd) / scrollFeatures
			if verify {
				dif = scrollPixelDiff(&ar, &br, y+d, y)
				base = scrollPixelDiff(&ar, &br, y, y)
			}
			// Give moving ink much more weight than shared white background.
			w := 1.0
			if base > 0.65 {
				w = 3
				if ar.ink[y+d] && br.ink[y] && dif < base*0.55 && dif < 2.5 {
					evidence++
				}
			}
			if dif < 1.5 {
				good++
			}
			sum += math.Min(15.0, dif) * w
			weight += w
		}
		rows := (n + step - 1) / step
		if weight == 0 {
			return scrollCandidate{d: d, score: 1000}
		}
		// Penalize tiny evidence, but retain short, exact, unique overlaps.
		sc := sum/weight + 0.12*float64(max(0, 30-n))/30
		if good*100 < rows*68 {
			sc += 5
		}
		return scrollCandidate{d, sc, evidence, rows}
	}
	cs := make([]scrollCandidate, 0, 2*maxD)
	for d := -maxD; d <= maxD; d++ {
		if d != 0 {
			c := score(d, false)
			if c.evidence >= 2 {
				cs = append(cs, c)
			}
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].score < cs[j].score })
	if len(cs) == 0 {
		return scrollMatch{}, errors.New("未找到可靠重叠 · 请反向滚回一点")
	}
	// Preserve competing offsets for ambiguity detection. Exact repeated
	// content must still be refused, even if it has more than one match.
	if len(cs) > 48 {
		cs = cs[:48]
	}
	for i := range cs {
		cs[i] = score(cs[i].d, true)
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].score < cs[j].score })
	best := cs[0]
	if best.evidence < 5 || best.score > 3.6 || (best.rows < 35 && (best.evidence < 8 || best.score > 1.1)) {
		return scrollMatch{}, errors.New("暂未匹配 · 稍等或反向滚回一点")
	}
	for _, c := range cs[1:] {
		if absScroll(c.d-best.d) > 2 && c.evidence >= 5 && c.score < best.score+0.20 {
			return scrollMatch{}, errors.New("相似内容较多 · 请小幅滚动")
		}
	}
	return scrollMatch{best.d, top, bot, best.score}, nil
}
func absScroll(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// The last matched viewport is a moving anchor, not the end of the document.
// pos is its scroll offset from the first captured body row; origin is the
// original screenshot's offset. Both move when new content is prepended.
type scrollDocument struct {
	last        scrollFrame
	pix         []byte
	w, h        int
	pos, origin int
	top, bottom int
	count       int
}

func newScrollDocument(f scrollFrame) *scrollDocument {
	return &scrollDocument{last: f, pix: append([]byte(nil), f.pix...), w: f.w, h: f.h, count: 1}
}
func (d *scrollDocument) add(f scrollFrame) (bool, error) {
	m, e := scrollMatchFrames(d.last, f)
	if e != nil {
		// A scrollbar jump may land inside content already captured, with no
		// overlap with the last viewport. Re-anchor only to a unique, verified
		// position in the document; never append unknown pixels on a guess.
		if pos, ok := d.findCaptured(f); ok {
			d.pos, d.last = pos, f
			return false, nil
		}
		return false, e
	}
	if m.shift == 0 {
		return false, nil
	}
	pos := d.pos + m.shift
	maxPos := d.h - f.h
	prepend := pos < 0
	added := max(-pos, pos-maxPos)
	// Traversal inside already captured content: move the anchor without
	// adding pixels or an undo record. This also makes direction reversal safe.
	if added <= 0 {
		d.pos, d.last = pos, f
		return false, nil
	}
	next := d.h + added
	if next > scrollHeightLimit || int64(next)*int64(d.w) > scrollPixelLimit {
		return false, errors.New("已达到长图尺寸上限，请完成并保存")
	}
	stride := d.w * 4
	d.top, d.bottom = m.top, m.bottom
	if prepend {
		// Keep one fixed header; insert only the newly exposed body at its end.
		cut := m.top * stride
		oldLen := len(d.pix)
		d.pix = append(d.pix, make([]byte, added*stride)...)
		copy(d.pix[(m.top+added)*stride:], d.pix[cut:oldLen])
		copy(d.pix[:(m.top+added)*stride], f.pix[:(m.top+added)*stride])
		d.origin += added
		d.pos = 0
	} else {
		// Keep one fixed footer; append only the newly exposed body and footer.
		cut := (d.h - m.bottom) * stride
		from := (f.h - m.bottom - added) * stride
		d.pix = append(d.pix[:cut], f.pix[from:]...)
		d.pos = pos
	}
	d.h, d.last = next, f
	d.count++
	return true, nil
}

// Recover a jump back into already captured content without adding rows.
// Use several independent exact row hashes, then verify the full viewport.
// Ambiguous matches are deliberately refused (repeated/blank rows).
func scrollRowHash(f scrollFrame, y int) uint64 {
	var hash uint64 = 14695981039346656037
	left, right := min(3, f.w/8), f.w-max(4, min(24, f.w/12))
	if right <= left {
		left, right = 0, f.w
	}
	for k := 0; k < 48; k++ {
		x := left + (2*k+1)*(right-left)/96
		i := (y*f.w + x) * 4
		for c := 0; c < 3; c++ {
			hash ^= uint64(f.pix[i+c])
			hash *= 1099511628211
		}
	}
	return hash
}
func (d *scrollDocument) findCaptured(f scrollFrame) (int, bool) {
	if !f.valid() || f.w != d.w || f.h != d.last.h || d.h <= f.h {
		return 0, false
	}
	top, bot := d.top, d.bottom
	if f.h-top-bot < 40 {
		return 0, false
	}
	rows := makeScrollRows(f)
	anchors := make([]int, 0, 5)
	// Choose informative rows distributed across the viewport.
	span := f.h - top - bot
	for k := 0; k < 5; k++ {
		lo, hi := top+k*span/5, top+(k+1)*span/5
		best, energy := -1, 0
		for y := lo; y < hi; y++ {
			if !rows.ink[y] {
				continue
			}
			low, high := 255, 0
			for _, v := range rows.sig[y] {
				low = min(low, int(v))
				high = max(high, int(v))
			}
			if high-low > energy {
				best, energy = y, high-low
			}
		}
		if best >= 0 {
			anchors = append(anchors, best)
		}
	}
	if len(anchors) < 3 {
		return 0, false
	}
	hashes := make([]uint64, len(anchors))
	for k, y := range anchors {
		hashes[k] = scrollRowHash(f, y)
	}
	full := scrollFrame{d.w, d.h, d.pix}
	stride := d.w * 4
	match, attempts := -1, 0
	for pos := 0; pos <= d.h-f.h; pos++ {
		if scrollRowHash(full, pos+anchors[0]) != hashes[0] {
			continue
		}
		ok := true
		for k := 1; k < len(anchors); k++ {
			if scrollRowHash(full, pos+anchors[k]) != hashes[k] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		attempts++
		if attempts > 12 {
			return 0, false
		}
		// Fixed header/footer are outside the body and don't move.
		bodyA := scrollFrame{d.w, span, full.pix[(pos+top)*stride : (pos+f.h-bot)*stride]}
		bodyB := scrollFrame{d.w, span, f.pix[top*stride : (f.h-bot)*stride]}
		if !scrollSame(bodyA, bodyB) {
			continue
		}
		if match >= 0 {
			return 0, false
		}
		match = pos
	}
	return match, match >= 0
}

// Prefer the same right edge as the ordinary capture strip, then try either side.
func scrollControlPosition(l, t, r, b, wl, wt, wr, wb, w, h, gap int) (int, int, bool) {
	x := max(wl, min(r-w, wr-w))
	y := max(wt, min(t, wb-h))
	for _, p := range [][2]int{{x, b + gap}, {x, t - h - gap}, {r + gap, y}, {l - w - gap, y}} {
		if p[0] >= wl && p[1] >= wt && p[0]+w <= wr && p[1]+h <= wb && (p[0]+w <= l || p[0] >= r || p[1]+h <= t || p[1] >= b) {
			return p[0], p[1], true
		}
	}
	return x, y, false
}
