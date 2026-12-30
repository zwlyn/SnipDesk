package main

// Draw the frame outside the bitmap. Keeping the decoration out of Pin.B
// preserves the clipboard, save, backup and annotation output exactly.
func drawPinFrame(dc uintptr, w, h int, active, through bool) {
	outer, inner := color(106, 117, 130), color(238, 242, 247)
	if active {
		outer, inner = color(25, 109, 210), color(106, 176, 255)
	}
	if through {
		outer, inner = color(166, 119, 46), color(239, 193, 108)
	}
	ww, hh := w+2*pinFrame, h+2*pinFrame
	for n, c := range []uintptr{outer, inner} {
		fill(dc, rect(n, n, ww-2*n, 1), c)
		fill(dc, rect(n, hh-n-1, ww-2*n, 1), c)
		fill(dc, rect(n, n+1, 1, hh-2*n-2), c)
		fill(dc, rect(ww-n-1, n+1, 1, hh-2*n-2), c)
	}
}

func paintPin(dc uintptr, pin *Pin) {
	call(setStretchMode, dc, 4)
	call(stretchBlt, dc, pinFrame, pinFrame, i(pin.W), i(pin.H), pin.B.DC, 0, 0, i(pin.B.W), i(pin.B.H), SRCCOPY)
	drawPinFrame(dc, pin.W, pin.H, pin.Focused, pin.Through)
}
