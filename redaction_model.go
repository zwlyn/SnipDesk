package main

import (
	"image"
	"math"
)

func isRedactBrush(kind string) bool { return kind == "mosaic_brush" || kind == "blur_brush" }
func isRedactRect(kind string) bool  { return kind == "mosaic" || kind == "blur" }

// Mask pixel centers with an ellipse or a swept circular brush. The latter uses
// half-pixel sample steps so fast drags do not leave gaps. Coordinates are local.
func redactMask(bounds image.Rectangle, pts []image.Point, diameter int, oval, brush bool) []byte {
	if bounds.Empty() || len(pts) == 0 {
		return nil
	}
	w, h := bounds.Dx(), bounds.Dy()
	mask := make([]byte, w*h)
	stamp := func(cx, cy, rx, ry float64) {
		if rx <= 0 || ry <= 0 {
			return
		}
		y0 := max(bounds.Min.Y, int(math.Floor(cy-ry)))
		y1 := min(bounds.Max.Y, int(math.Ceil(cy+ry)))
		for y := y0; y < y1; y++ {
			d := (float64(y) + .5 - cy) / ry
			if math.Abs(d) > 1 {
				continue
			}
			span := rx * math.Sqrt(1-d*d)
			x0 := max(bounds.Min.X, int(math.Ceil(cx-span-.5)))
			x1 := min(bounds.Max.X, int(math.Floor(cx+span-.5))+1)
			for x := x0; x < x1; x++ {
				mask[(y-bounds.Min.Y)*w+x-bounds.Min.X] = 1
			}
		}
	}
	if brush {
		r := float64(max(1, diameter)) / 2
		a := pts[0]
		stamp(float64(a.X)+.5, float64(a.Y)+.5, r, r)
		for _, b := range pts[1:] {
			dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
			steps := max(1, int(math.Ceil(math.Hypot(dx, dy)/math.Max(.5, r/8))))
			for j := 1; j <= steps; j++ {
				f := float64(j) / float64(steps)
				stamp(float64(a.X)+.5+dx*f, float64(a.Y)+.5+dy*f, r, r)
			}
			a = b
		}
	} else if oval {
		a, b := pts[0], pts[len(pts)-1]
		stamp(float64(a.X+b.X)/2, float64(a.Y+b.Y)/2, float64(absInt(a.X-b.X))/2, float64(absInt(a.Y-b.Y))/2)
	} else {
		for j := range mask {
			mask[j] = 1
		}
	}
	return mask
}
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
func applyRedactMask(original, filtered, mask []byte) {
	for j, m := range mask {
		if m != 0 {
			copy(original[4*j:4*j+3], filtered[4*j:4*j+3])
		}
	}
}
func pixelateArea(data []byte, w, h, block int) {
	for y := 0; y < h; y += block {
		for x := 0; x < w; x += block {
			mosaicAverage(data, w*4, image.Rect(x, y, min(w, x+block), min(h, y+block)))
		}
	}
}
func gaussianApprox(data []byte, w, h, r int) {
	tmp := make([]byte, len(data))
	for j := 0; j < 3; j++ {
		boxPass(data, tmp, w, h, r, true)
		boxPass(tmp, data, w, h, r, false)
	}
}
func annotationNumber(numbers []int, start int) int {
	n := start
	for _, v := range numbers {
		if v >= n {
			n = v + 1
		}
	}
	return min(9999, n)
}
