package main

import (
	"bufio"
	"compress/lzw"
	"encoding/binary"
	"errors"
	"image"
	imgcolor "image/color"
	"io"
	"sort"
	"time"
)

// GIF writer streams frames with independent adaptive palettes; no external encoder.
type gifStream struct {
	w             *bufio.Writer
	width, height int
	frames        int
	closed        bool
}

func newGIFStream(w io.Writer, width, height int) (*gifStream, error) {
	if width < 1 || height < 1 || width > 65535 || height > 65535 {
		return nil, errors.New("invalid GIF dimensions")
	}
	g := &gifStream{w: bufio.NewWriterSize(w, 65536), width: width, height: height}
	h := []byte{'G', 'I', 'F', '8', '9', 'a', 0, 0, 0, 0, 0x80, 0, 0, 0, 0, 0, 255, 255, 255}
	binary.LittleEndian.PutUint16(h[6:], uint16(width))
	binary.LittleEndian.PutUint16(h[8:], uint16(height))
	if _, e := g.w.Write(h); e != nil {
		return nil, e
	}
	// NETSCAPE infinite loop.
	_, e := g.w.Write([]byte{0x21, 0xff, 11, 'N', 'E', 'T', 'S', 'C', 'A', 'P', 'E', '2', '.', '0', 3, 1, 0, 0, 0})
	return g, e
}

type gifBlocks struct {
	w   io.Writer
	buf [255]byte
	n   int
}

func (b *gifBlocks) flush() error {
	if b.n == 0 {
		return nil
	}
	if _, e := b.w.Write([]byte{byte(b.n)}); e != nil {
		return e
	}
	_, e := b.w.Write(b.buf[:b.n])
	b.n = 0
	return e
}
func (b *gifBlocks) Write(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		k := copy(b.buf[b.n:], p)
		b.n += k
		n += k
		p = p[k:]
		if b.n == 255 {
			if e := b.flush(); e != nil {
				return n, e
			}
		}
	}
	return n, nil
}
func (g *gifStream) frame(p *image.Paletted, delay int) error {
	if g.closed || p.Rect.Empty() || !p.Rect.In(image.Rect(0, 0, g.width, g.height)) || len(p.Palette) > 256 || len(p.Palette) == 0 {
		return errors.New("invalid GIF frame")
	}
	for delay > 65535 {
		if e := g.frame(p, 65535); e != nil {
			return e
		}
		delay -= 65535
	}
	if delay < 1 {
		delay = 1
	}
	// Disposal 1: unchanged canvas remains visible, enabling changed rectangle frames.
	h := []byte{0x21, 0xf9, 4, 4, 0, 0, 0, 0, 0x2c, 0, 0, 0, 0, 0, 0, 0, 0, 0x87}
	binary.LittleEndian.PutUint16(h[4:], uint16(delay))
	binary.LittleEndian.PutUint16(h[9:], uint16(p.Rect.Min.X))
	binary.LittleEndian.PutUint16(h[11:], uint16(p.Rect.Min.Y))
	binary.LittleEndian.PutUint16(h[13:], uint16(p.Rect.Dx()))
	binary.LittleEndian.PutUint16(h[15:], uint16(p.Rect.Dy()))
	if _, e := g.w.Write(h); e != nil {
		return e
	}
	var palette [768]byte
	for j, c := range p.Palette {
		r, gg, b, _ := c.RGBA()
		palette[j*3] = byte(r >> 8)
		palette[j*3+1] = byte(gg >> 8)
		palette[j*3+2] = byte(b >> 8)
	}
	if _, e := g.w.Write(palette[:]); e != nil {
		return e
	}
	if e := g.w.WriteByte(8); e != nil {
		return e
	}
	blocks := &gifBlocks{w: g.w}
	lz := lzw.NewWriter(blocks, lzw.LSB, 8)
	for y := 0; y < p.Rect.Dy(); y++ {
		if _, e := lz.Write(p.Pix[y*p.Stride : y*p.Stride+p.Rect.Dx()]); e != nil {
			_ = lz.Close()
			return e
		}
	}
	if e := lz.Close(); e != nil {
		return e
	}
	if e := blocks.flush(); e != nil {
		return e
	}
	if e := g.w.WriteByte(0); e != nil {
		return e
	}
	g.frames++
	return g.w.Flush()
}
func (g *gifStream) close() error {
	if g.closed {
		return nil
	}
	g.closed = true
	if e := g.w.WriteByte(0x3b); e != nil {
		return e
	}
	return g.w.Flush()
}

// Quantize 5-bit RGB histogram with weighted median cut, retaining exact
// average colors in each bin (especially desktop text and solid backgrounds).
type recBin struct{ id, n, r, g, b int }
type recBox struct {
	bins        []recBin
	axis, score int
}

func makeRecBox(b []recBin) recBox {
	q := recBox{bins: b}
	if len(b) < 2 {
		return q
	}
	lo, hi := [3]int{31, 31, 31}, [3]int{}
	total := 0
	for _, v := range b {
		c := [3]int{v.id >> 10, (v.id >> 5) & 31, v.id & 31}
		for j := 0; j < 3; j++ {
			if c[j] < lo[j] {
				lo[j] = c[j]
			}
			if c[j] > hi[j] {
				hi[j] = c[j]
			}
		}
		total += v.n
	}
	for j := 0; j < 3; j++ {
		s := (hi[j] - lo[j]) * total
		if s > q.score {
			q.score = s
			q.axis = j
		}
	}
	return q
}
func recKey(b, g, r byte) int { return int(r>>3)<<10 | int(g>>3)<<5 | int(b>>3) }
func quantizeRecording(bgra []byte, width int, r image.Rectangle) *image.Paletted {
	hist := make([]recBin, 32768)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			j := (y*width + x) * 4
			b, g, rr := bgra[j], bgra[j+1], bgra[j+2]
			k := recKey(b, g, rr)
			v := &hist[k]
			v.id = k
			v.n++
			v.r += int(rr)
			v.g += int(g)
			v.b += int(b)
		}
	}
	bins := make([]recBin, 0, 1024)
	for _, b := range hist {
		if b.n > 0 {
			bins = append(bins, b)
		}
	}
	boxes := []recBox{makeRecBox(bins)}
	for len(boxes) < 256 {
		best := -1
		for j, v := range boxes {
			if v.score > 0 && (best < 0 || v.score > boxes[best].score) {
				best = j
			}
		}
		if best < 0 {
			break
		}
		q := boxes[best]
		shift := uint(10 - q.axis*5)
		sort.Slice(q.bins, func(a, b int) bool { return (q.bins[a].id>>shift)&31 < (q.bins[b].id>>shift)&31 })
		total := 0
		for _, v := range q.bins {
			total += v.n
		}
		n, cut := 0, 1
		for j, v := range q.bins[:len(q.bins)-1] {
			n += v.n
			cut = j + 1
			if n*2 >= total {
				break
			}
		}
		boxes[best] = makeRecBox(q.bins[:cut])
		boxes = append(boxes, makeRecBox(q.bins[cut:]))
	}
	pal := make(imgcolor.Palette, len(boxes))
	lookup := make([]byte, 32768)
	for j, q := range boxes {
		var n, rr, g, b int
		for _, v := range q.bins {
			n += v.n
			rr += v.r
			g += v.g
			b += v.b
			lookup[v.id] = byte(j)
		}
		if n == 0 {
			n = 1
		}
		pal[j] = imgcolor.RGBA{uint8(rr / n), uint8(g / n), uint8(b / n), 255}
	}
	im := image.NewPaletted(r, pal)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			j := (y*width + x) * 4
			im.Pix[(y-r.Min.Y)*im.Stride+x-r.Min.X] = lookup[recKey(bgra[j], bgra[j+1], bgra[j+2])]
		}
	}
	return im
}
func recordingDiff(a, b []byte, w, h int) image.Rectangle {
	if len(a) != len(b) {
		return image.Rect(0, 0, w, h)
	}
	x0, y0, x1, y1 := w, h, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			j := (y*w + x) * 4
			if a[j] != b[j] || a[j+1] != b[j+1] || a[j+2] != b[j+2] {
				if x < x0 {
					x0 = x
				}
				if y < y0 {
					y0 = y
				}
				if x+1 > x1 {
					x1 = x + 1
				}
				if y+1 > y1 {
					y1 = y + 1
				}
			}
		}
	}
	if x1 == 0 {
		return image.Rectangle{}
	}
	return image.Rect(x0, y0, x1, y1)
}
func recordingDelay(d time.Duration) int {
	v := int((d + 5*time.Millisecond) / (10 * time.Millisecond))
	if v < 1 {
		return 1
	}
	return v
}
func recordingOutputSize(w, h, scale int) (int, int) {
	if scale < 1 {
		scale = 100
	}
	x, y := w*scale/100, h*scale/100
	if x < 1 {
		x = 1
	}
	if y < 1 {
		y = 1
	}
	return x, y
}

// Quantize the absolute timeline instead of rounding each frame independently.
// Splitting a 15fps recording into many frames must not change its total length.
func recordingTimelineDelay(start, end time.Duration) int {
	a := int((start + 5*time.Millisecond) / (10 * time.Millisecond))
	b := int((end + 5*time.Millisecond) / (10 * time.Millisecond))
	return max(1, b-a)
}
