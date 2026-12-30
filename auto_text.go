package main

// Fit a content-sized box to the selection, preserving the click anchor
// until an edge is reached. A box near an edge grows inward, not off-screen.
func autoTextRect(x, y, w, h, left, top, right, bottom int) (int, int, int, int) {
	w = max(1, min(w, right-left))
	h = max(1, min(h, bottom-top))
	x = max(left, min(x, right-w))
	y = max(top, min(y, bottom-h))
	return x, y, w, h
}

// Content sizing uses native measured widths and visual line count, not a
// character-count approximation (Chinese, proportional fonts and emoji differ).
func autoTextWidth(measured, font, available int) int {
	return max(1, min(available, max(font*2+6, measured+12)))
}
func autoTextHeight(lines, lineHeight, available int) int {
	return max(1, min(available, max(1, lines)*max(1, lineHeight)+8))
}
