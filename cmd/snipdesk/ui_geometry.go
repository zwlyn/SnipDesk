package main

import "math"

// UI measurements are DIPs; bitmap and annotation geometry remain physical pixels.
func scaledUI(n, percent int) int { return int(math.Round(float64(n) * float64(percent) / 100)) }
func logicalUI(n, percent int) int {
	return int(math.Floor(float64(n) * 100 / float64(max(1, percent))))
}
func toolbarPercent(dpi, preferred, available int) int {
	p := max(100, min(300, int(math.Round(float64(dpi)*100/96))))
	if preferred > 0 {
		p = preferred
	}
	return max(1, min(p, available*100/578))
}

// Reserve the options row so selecting a tool never moves the main row.
// Prefer below the selection; otherwise anchor the main row inside its
// bottom edge, with options above. Never jump to the selection's top edge.
func bottomRightToolbarLayout(r, b, ml, mt, mr, mb, w, barH, optionH, margin, rowGap int) (x, barY, optionY int) {
	x = max(ml, min(r-w, max(ml, mr-w)))
	if b+margin+barH+rowGap+optionH <= mb && b+margin >= mt {
		barY = b + margin
		return x, barY, barY + barH + rowGap
	}
	barY = max(mt, min(b-margin-barH, max(mt, mb-barH)))
	optionY = barY - rowGap - optionH
	if optionY < mt && barY+barH+rowGap+optionH <= mb {
		optionY = barY + barH + rowGap
	}
	return x, barY, optionY
}

// The opposite edge stays fixed; geometry never flips after crossing it.
func resizeAxis(lo, hi, delta, side, boundLo, boundHi int) (int, int) {
	if side < 0 {
		lo = max(boundLo, min(hi-1, lo+delta))
	}
	if side > 0 {
		hi = min(boundHi, max(lo+1, hi+delta))
	}
	return lo, hi
}
func remapAxis(v, oldLo, oldHi, newLo, newHi int) int {
	if oldHi == oldLo {
		return (newLo + newHi) / 2
	}
	return newLo + int(math.Round(float64(v-oldLo)*float64(newHi-newLo)/float64(oldHi-oldLo)))
}

// Use the exact rounded boundaries used by the painted toolbar, not the inverse of a rounded coordinate.
func toolbarIndex(x, percent, count, width int) int {
	for j := 0; j < count; j++ {
		if x >= scaledUI(4+j*width, percent) && x < scaledUI(4+(j+1)*width, percent) {
			return j
		}
	}
	return -1
}

// 0 = horizontal, 1 = NW-SE, 2 = vertical, 3 = NE-SW.
func rotatedResizeDirection(base int, angle float64) int {
	return ((int(math.Round((float64(base)*45+angle)/45)) % 4) + 4) % 4
}

// Never place a simulated caret between the UTF-16 halves of a surrogate pair.
func safeUTF16Boundary(chars []uint16, index int, right bool) int {
	index = max(0, min(index, len(chars)))
	if index > 0 && index < len(chars) && chars[index] >= 0xdc00 && chars[index] <= 0xdfff && chars[index-1] >= 0xd800 && chars[index-1] <= 0xdbff {
		if right {
			return index + 1
		}
		return index - 1
	}
	return index
}
