package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	imgcolor "image/color"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOutputFailedEncoderPreservesExistingFile(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "截图.png")
	if err := os.WriteFile(p, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	err := writeCompleteFile(p, func(w io.Writer) error { w.Write([]byte("partial")); return errors.New("simulated encoder failure") })
	if err == nil {
		t.Fatal("expected failure")
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "original" {
		t.Fatal(string(b), e)
	}
	entries, _ := os.ReadDir(d)
	if len(entries) != 1 {
		t.Fatal("temporary file leaked", entries)
	}
}
func TestOutputSuccessfulReplacement(t *testing.T) {
	p := filepath.Join(t.TempDir(), "测试.gif")
	for _, s := range []string{"first", "second"} {
		if e := writeCompleteFile(p, func(w io.Writer) error { _, e := io.WriteString(w, s); return e }); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "second" {
		t.Fatal(string(b), e)
	}
}
func TestOutputFailedNewFileNotPublished(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "failed.bmp")
	if writeCompleteFile(p, func(w io.Writer) error { return io.ErrShortWrite }) == nil {
		t.Fatal("expected error")
	}
	es, e := os.ReadDir(d)
	if e != nil || len(es) != 0 {
		t.Fatal(es, e)
	}
}
func TestOutputGIFCopyRetryAndUnicodePath(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source.gif")
	dst := filepath.Join(d, "录屏.gif")
	if e := os.WriteFile(src, []byte("GIF89a-demo"), 0600); e != nil {
		t.Fatal(e)
	}
	if copyCompleteFile(src, filepath.Join(d, "missing", "a.gif")) == nil {
		t.Fatal("expected failure")
	}
	if e := copyCompleteFile(src, dst); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(dst)
	if e != nil || string(b) != "GIF89a-demo" {
		t.Fatal(string(b), e)
	}
	if _, e = os.Stat(src); e != nil {
		t.Fatal("source lost", e)
	}
}
func TestOutputRenameFailureDoesNotRemoveDirectory(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "folder")
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	if writeCompleteFile(p, func(w io.Writer) error { _, e := io.WriteString(w, "payload"); return e }) == nil {
		t.Fatal("directory overwritten")
	}
	entries, _ := os.ReadDir(d)
	if len(entries) != 1 || !entries[0].IsDir() {
		t.Fatal(entries)
	}
}

func TestOutputImageFormats(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 31, 23))
	for y := 0; y < 23; y++ {
		for x := 0; x < 31; x++ {
			im.SetNRGBA(x, y, imgcolor.NRGBA{R: 40, G: 80, B: 120, A: 255})
		}
	}
	for _, ext := range []string{".png", ".jpg", ".bmp"} {
		t.Run(ext, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "测试"+ext)
			if e := writeImageFile(p, im, ext); e != nil {
				t.Fatal(e)
			}
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if ext == ".bmp" {
				if string(raw[:2]) != "BM" || binary.LittleEndian.Uint32(raw[18:]) != 31 || binary.LittleEndian.Uint32(raw[22:]) != 23 || !bytes.Equal(raw[54:57], []byte{120, 80, 40}) {
					t.Fatal("BMP geometry or color")
				}
				return
			}
			got, _, e := image.Decode(bytes.NewReader(raw))
			if e != nil || got.Bounds() != im.Bounds() {
				t.Fatal(e)
			}
			r, g, b, _ := got.At(15, 11).RGBA()
			for j, v := range []uint32{r >> 8, g >> 8, b >> 8} {
				want := []int{40, 80, 120}[j]
				if int(v) < want-4 || int(v) > want+4 {
					t.Fatal("color", j, v)
				}
			}
		})
	}
}
