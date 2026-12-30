package main

import (
	"image"
	"math"
)

// The grid is anchored to the screenshot selection, not to the moving mouse
// or the paint damage rectangle. One stroke is a union of covered tiles.
func mosaicBrushTiles(points []image.Point, selection image.Rectangle, diameter, block int) map[image.Point]struct{} {
	tiles := make(map[image.Point]struct{})
	if selection.Empty() || len(points) == 0 || block < 1 || diameter < 1 {
		return tiles
	}
	radius := float64(diameter) / 2
	stamp := func(x, y float64) {
		l := max(0, int(math.Floor((x-radius-float64(selection.Min.X))/float64(block))))
		t := max(0, int(math.Floor((y-radius-float64(selection.Min.Y))/float64(block))))
		r := min((selection.Dx()-1)/block, int(math.Floor((x+radius-float64(selection.Min.X))/float64(block))))
		b := min((selection.Dy()-1)/block, int(math.Floor((y+radius-float64(selection.Min.Y))/float64(block))))
		for gy := t; gy <= b; gy++ {
			for gx := l; gx <= r; gx++ {
				q := image.Pt(gx, gy)
				if _, ok := tiles[q]; ok {
					continue
				}
				tile := mosaicTileRect(q, selection, block)
				dx := math.Max(0, math.Max(float64(tile.Min.X)-x, x-float64(tile.Max.X)))
				dy := math.Max(0, math.Max(float64(tile.Min.Y)-y, y-float64(tile.Max.Y)))
				if dx*dx+dy*dy <= radius*radius {
					tiles[q] = struct{}{}
				}
			}
		}
	}
	stamp(float64(points[0].X), float64(points[0].Y))
	for j := 1; j < len(points); j++ {
		a, b := points[j-1], points[j]
		dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
		n := max(1, int(math.Ceil(math.Hypot(dx, dy)/math.Max(1, math.Min(radius/2, float64(block)/2)))))
		for k := 1; k <= n; k++ {
			f := float64(k) / float64(n)
			stamp(float64(a.X)+dx*f, float64(a.Y)+dy*f)
		}
	}
	return tiles
}
func mosaicTileRect(q image.Point, selection image.Rectangle, block int) image.Rectangle {
	x, y := selection.Min.X+q.X*block, selection.Min.Y+q.Y*block
	return image.Rect(x, y, x+block, y+block).Intersect(selection)
}

// Average the underlying BGRA pixels exactly once per tile, preserving all
// pixels outside the mask. Input tiles are disjoint, so overlap cannot amplify
// the effect or make it depend on mouse event frequency.
func mosaicAverage(data []byte, stride int, r image.Rectangle) {
	if r.Empty() {
		return
	}
	var b, g, red int64
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i := y*stride + x*4
			b += int64(data[i])
			g += int64(data[i+1])
			red += int64(data[i+2])
		}
	}
	n := int64(r.Dx()) * int64(r.Dy())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i := y*stride + x*4
			data[i] = byte(b / n)
			data[i+1] = byte(g / n)
			data[i+2] = byte(red / n)
		}
	}
}
