package main

import (
	"fmt"
	"strconv"
	"strings"
)

const pickerWidth, pickerHeight = 176, 174
const pickerCells, pickerCell = 13, 8

type pickedColor struct{ R, G, B byte }

func (c pickedColor) value(rgb bool) string {
	if rgb {
		return fmt.Sprintf("RGB(%d, %d, %d)", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}
func sampleBGRA(data []byte, w, h, x, y int) (pickedColor, bool) {
	if w < 1 || h < 1 || x < 0 || y < 0 || x >= w || y >= h || int64(w)*int64(h) > int64(len(data)/4) {
		return pickedColor{}, false
	}
	n := (y*w + x) * 4
	return pickedColor{data[n+2], data[n+1], data[n]}, true
}
func parsePickedColor(s string) (pickedColor, bool) {
	s = strings.TrimSpace(s)
	if len(s) == 7 && s[0] == '#' {
		n, e := strconv.ParseUint(s[1:], 16, 24)
		if e == nil {
			return pickedColor{byte(n >> 16), byte(n >> 8), byte(n)}, true
		}
	}
	if strings.HasPrefix(strings.ToUpper(s), "RGB(") && strings.HasSuffix(s, ")") {
		parts := strings.Split(s[4:len(s)-1], ",")
		if len(parts) == 3 {
			var v [3]byte
			for j, p := range parts {
				n, e := strconv.ParseUint(strings.TrimSpace(p), 10, 8)
				if e != nil {
					return pickedColor{}, false
				}
				v[j] = byte(n)
			}
			return pickedColor{v[0], v[1], v[2]}, true
		}
	}
	return pickedColor{}, false
}

// The lens stays on the pointer's monitor, even when that monitor has negative coordinates.
func pickerPosition(x, y, left, top, right, bottom int) (int, int) {
	px, py := x+18, y+20
	if px+pickerWidth > right {
		px = x - pickerWidth - 18
	}
	if py+pickerHeight > bottom {
		py = y - pickerHeight - 20
	}
	px = max(left, min(px, max(left, right-pickerWidth)))
	py = max(top, min(py, max(top, bottom-pickerHeight)))
	return px, py
}

// Source crop and destination cell offset preserve a centered target at image edges.
func pickerAxis(p, size int) (start, count, offset int) {
	start = max(0, p-pickerCells/2)
	end := min(size, p+pickerCells/2+1)
	return start, max(0, end-start), start - (p - pickerCells/2)
}
func pinPickPoint(cx, cy, w, h, srcW, srcH int) (int, int, bool) {
	if w < 1 || h < 1 || srcW < 1 || srcH < 1 || cx < pinFrame || cy < pinFrame || cx >= pinFrame+w || cy >= pinFrame+h {
		return 0, 0, false
	}
	return pinSourcePixel(cx, w, srcW), pinSourcePixel(cy, h, srcH), true
}

// A color command must correspond to a visible lens. Alt+C in a color-capable
// annotation tool changes the brush rather than ending the capture.
func pickerCommand(visible, ctrl, alt, annotation, busy bool) int {
	if !visible || ctrl || busy {
		return 0
	}
	if alt && annotation {
		return 2
	}
	return 1
}
func pickerBrushMode(mode string) bool {
	switch mode {
	case "rect", "ellipse", "line", "arrow", "free", "marker", "polyline", "text", "number":
		return true
	}
	return false
}
func pickerAutoVisible(enabled, selected bool, drag int) bool {
	return enabled && (!selected || drag == 1 || drag >= 16)
}
