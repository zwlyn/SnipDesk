package main

import "testing"

func TestOCRWordBounds(t *testing.T) {
	b := wordBox(ocrWord{X: 1.2, Y: 3.5, W: 4.1, H: 6.3}, 2, 2, 100, 200)
	if b != (ocrBox{102, 207, 111, 220}) {
		t.Fatal(b)
	}
	if !b.overlaps(ocrBox{110, 219, 111, 220}) || b.overlaps(ocrBox{111, 220, 120, 230}) {
		t.Fatal("intersection")
	}
}
func TestOCRCopyMixedLines(t *testing.T) {
	w := []ocrWord{{Text: "医院", Line: 0}, {Text: "名称", Line: 0}, {Text: "Hello", Line: 1}, {Text: "world", Line: 1}, {Text: "!", Line: 1}, {Text: "遗漏", Line: 2}}
	if s := ocrSelectedText(w, []bool{true, true, true, true, true, false}); s != "医院名称\r\nHello world!" {
		t.Fatal(s)
	}
	if s := ocrSelectedText(w, []bool{}); s != "" {
		t.Fatal(s)
	}
}
func TestPickerIdleSelection(t *testing.T) {
	for _, c := range []struct {
		enabled, selected, inside, idle, blocked bool
		drag                                     int
		want                                     bool
	}{{true, true, true, true, false, 0, true}, {true, true, false, true, false, 0, false}, {true, true, true, false, false, 0, false}, {true, true, true, true, true, 0, false}, {false, true, true, true, false, 0, false}, {true, false, false, true, false, 0, true}, {true, true, true, false, false, 1, true}, {true, true, true, true, false, 2, false}} {
		if got := pickerIdleVisible(c.enabled, c.selected, c.inside, c.idle, c.blocked, c.drag); got != c.want {
			t.Fatal(c, got)
		}
	}
}
