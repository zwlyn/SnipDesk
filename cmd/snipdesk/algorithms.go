package main

import (
	"encoding/binary"
	"image"
	"io"
	"math"
)

func boxPass(src, dst []byte, w, h, r int, horiz bool) {
	outer, inner, stride, outerStride := h, w, 4, w*4
	if !horiz {
		outer, inner, stride, outerStride = w, h, w*4, 4
	}
	for j := 0; j < outer; j++ {
		base := j * outerStride
		for c := 0; c < 3; c++ {
			sum := 0
			for k := -r; k <= r; k++ {
				sum += int(src[base+min(max(k, 0), inner-1)*stride+c])
			}
			for k := 0; k < inner; k++ {
				dst[base+k*stride+c] = byte(sum / (2*r + 1))
				sum += int(src[base+min(max(k+r+1, 0), inner-1)*stride+c]) - int(src[base+min(max(k-r, 0), inner-1)*stride+c])
			}
		}
	}
}
func encodeBMP(w io.Writer, im *image.NRGBA) error {
	width, height := im.Bounds().Dx(), im.Bounds().Dy()
	stride := (width*3 + 3) &^ 3
	header := make([]byte, 54)
	copy(header, "BM")
	binary.LittleEndian.PutUint32(header[2:], uint32(54+stride*height))
	binary.LittleEndian.PutUint32(header[10:], 54)
	binary.LittleEndian.PutUint32(header[14:], 40)
	binary.LittleEndian.PutUint32(header[18:], uint32(width))
	binary.LittleEndian.PutUint32(header[22:], uint32(height))
	binary.LittleEndian.PutUint16(header[26:], 1)
	binary.LittleEndian.PutUint16(header[28:], 24)
	binary.LittleEndian.PutUint32(header[34:], uint32(stride*height))
	if _, e := w.Write(header); e != nil {
		return e
	}
	row := make([]byte, stride)
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			j := y*im.Stride + x*4
			row[x*3] = im.Pix[j+2]
			row[x*3+1] = im.Pix[j+1]
			row[x*3+2] = im.Pix[j]
		}
		if _, e := w.Write(row); e != nil {
			return e
		}
	}
	return nil
}

func distanceSegment(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	n := dx*dx + dy*dy
	t := 0.0
	if n > 0 {
		t = ((x-ax)*dx + (y-ay)*dy) / n
		t = math.Max(0, math.Min(1, t))
	}
	return math.Hypot(x-ax-t*dx, y-ay-t*dy)
}
