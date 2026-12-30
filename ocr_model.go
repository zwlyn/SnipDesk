package main

import (
	"math"
	"strings"
	"unicode"
)

type ocrWord struct {
	Text       string
	X, Y, W, H float64
	Line       int
}
type ocrBox struct{ X1, Y1, X2, Y2 int }

func wordBox(w ocrWord, scaleX, scaleY float64, x, y int) ocrBox {
	return ocrBox{x + int(math.Floor(w.X*scaleX)), y + int(math.Floor(w.Y*scaleY)), x + int(math.Ceil((w.X+w.W)*scaleX)), y + int(math.Ceil((w.Y+w.H)*scaleY))}
}
func (b ocrBox) hit(x, y int) bool { return x >= b.X1 && x < b.X2 && y >= b.Y1 && y < b.Y2 }
func (b ocrBox) overlaps(a ocrBox) bool {
	return b.X1 < a.X2 && a.X1 < b.X2 && b.Y1 < a.Y2 && a.Y1 < b.Y2
}
func cjk(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}
func ocrSelectedText(words []ocrWord, selected []bool) string {
	var b strings.Builder
	lastLine := -1
	var last rune
	var prev ocrWord
	for j, w := range words {
		if j >= len(selected) || !selected[j] {
			continue
		}
		s := strings.TrimSpace(w.Text)
		if s == "" {
			continue
		}
		rs := []rune(s)
		if lastLine >= 0 {
			if w.Line != lastLine {
				b.WriteString("\r\n")
			} else if prev.W > 0 && w.W > 0 && w.X-(prev.X+prev.W) >= math.Max(24, 2.5*math.Max(prev.H, w.H)) {
				b.WriteByte('\t')
			} else if prev.W > 0 && w.W > 0 && w.X-(prev.X+prev.W) >= math.Max(2, .28*math.Max(prev.H, w.H)) && !strings.ContainsRune(",.!?;:，。！？；：、)]}", rs[0]) {
				b.WriteByte(' ')
			} else if !cjk(last) && !cjk(rs[0]) && !strings.ContainsRune(",.!?;:，。！？；：、)]}", rs[0]) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(s)
		lastLine = w.Line
		last = rs[len(rs)-1]
		prev = w
	}
	return b.String()
}

// Automatic selection hover is only active when no annotation object/tool is selected.
func pickerIdleVisible(enabled, selected, inside, idle, blocked bool, drag int) bool {
	return enabled && (!selected && drag == 0 || drag == 1 || drag >= 16 || selected && inside && idle && !blocked && drag == 0)
}
