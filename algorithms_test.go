package main

import (
	"bytes"
	"encoding/binary"
	"image"
	imgcolor "image/color"
	"testing"
)

func TestBoxPassUniform(t *testing.T) {
	a := make([]byte, 5*3*4)
	b := make([]byte, len(a))
	for j := 0; j < len(a); j += 4 {
		a[j], a[j+1], a[j+2] = 20, 90, 210
	}
	for _, horizontal := range []bool{true, false} {
		boxPass(a, b, 5, 3, 3, horizontal)
		for j := 0; j < len(a); j += 4 {
			if !bytes.Equal(a[j:j+3], b[j:j+3]) {
				t.Fatal("uniform blur changed color")
			}
		}
	}
}
func TestBoxPassImpulse(t *testing.T) {
	a := make([]byte, 5*4)
	b := make([]byte, len(a))
	a[8] = 255
	boxPass(a, b, 5, 1, 1, true)
	want := []byte{0, 85, 85, 85, 0}
	for j, v := range want {
		if b[j*4] != v {
			t.Fatalf("pixel %d: got %d want %d", j, b[j*4], v)
		}
	}
}
func TestBMP(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	im.SetNRGBA(0, 0, imgcolor.NRGBA{255, 0, 0, 255})
	im.SetNRGBA(0, 1, imgcolor.NRGBA{0, 0, 255, 255})
	var b bytes.Buffer
	if e := encodeBMP(&b, im); e != nil {
		t.Fatal(e)
	}
	v := b.Bytes()
	if len(v) != 70 || string(v[:2]) != "BM" || binary.LittleEndian.Uint32(v[10:]) != 54 {
		t.Fatal("invalid BMP header or row padding")
	}
	if !bytes.Equal(v[54:57], []byte{255, 0, 0}) || !bytes.Equal(v[62:65], []byte{0, 0, 255}) {
		t.Fatal("incorrect BGR ordering or row orientation")
	}
}

func TestDistanceSegment(t *testing.T) {
	for _, c := range []struct{ x, y, want float64 }{{5, 0, 0}, {5, 4, 4}, {-3, 0, 3}, {14, 0, 4}} {
		if got := distanceSegment(c.x, c.y, 0, 0, 10, 0); got != c.want {
			t.Fatalf("distance %v want %v", got, c.want)
		}
	}
}
