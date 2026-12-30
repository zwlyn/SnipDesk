package main

import (
	"image"
	imgcolor "image/color"
	"testing"
)

func TestOCRDarkContrast(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 30, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 30; x++ {
			v := uint8(18)
			if x > 12 && x < 17 {
				v = 220
			}
			im.SetNRGBA(x, y, imgcolor.NRGBA{v, v, v, 255})
		}
	}
	out := ocrContrast(im)
	if out.NRGBAAt(0, 0).R < 240 || out.NRGBAAt(15, 10).R > 20 || im.NRGBAAt(0, 0).R != 18 {
		t.Fatal("contrast or mutation")
	}
}
func TestOCRLayoutMissingCell(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 240, 50))
	for y := 0; y < 50; y++ {
		for x := 0; x < 240; x++ {
			v := uint8(20)
			if y >= 12 && y < 24 && ((x >= 10 && x < 55) || (x >= 100 && x < 130) || (x >= 190 && x < 220)) && x%4 < 2 {
				v = 230
			}
			im.SetNRGBA(x, y, imgcolor.NRGBA{v, v, v, 255})
		}
	}
	regions := ocrLayoutRegions(im)
	if len(regions) != 3 {
		t.Fatal(regions)
	}
	r := ocrUncoveredRegions(im, regions, []ocrWord{{Text: "left", X: 10, Y: 12, W: 45, H: 12}, {Text: "right", X: 190, Y: 12, W: 30, H: 12}}, 48)
	if len(r) != 1 || !image.Pt(115, 17).In(r[0]) {
		t.Fatal(r)
	}
}
func TestOCRRecoverPartial(t *testing.T) {
	a := []ocrWord{{Text: "识别", X: 20, Y: 10, W: 20, H: 12}}
	b := []ocrWord{{Text: "放大识别", X: 0, Y: 10, W: 40, H: 12}}
	got := ocrMergeRecovery(a, b)
	if len(got) != 1 || got[0].Text != "放大识别" {
		t.Fatal(got)
	}
}
func TestOCRTableTabs(t *testing.T) {
	a := []ocrWord{{Text: "原尺寸识别", X: 0, Y: 0, W: 80, H: 15}, {Text: "支持", X: 200, Y: 0, W: 30, H: 15}, {Text: "保留", X: 400, Y: 0, W: 30, H: 15}}
	if got := ocrSelectedText(a, []bool{true, true, true}); got != "原尺寸识别\t支持\t保留" {
		t.Fatal(got)
	}
}

func TestOCRConsensus(t *testing.T) {
	a := ocrWord{Text: "支寺", X: 5, Y: 10, W: 25, H: 14}
	b := a
	b.Text = "支持"
	got := ocrMergeScales(map[int][]ocrWord{1: {a}, 2: {b}, 3: {b}})
	if len(got) != 1 || got[0].Text != "支持" {
		t.Fatal(got)
	}
}
