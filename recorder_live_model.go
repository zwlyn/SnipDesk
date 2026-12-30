package main

// Build a premultiplied BGRA overlay from the difference between a live desktop
// frame and its annotated version. Unchanged pixels are transparent in desktop
// mode, or alpha=1 in drawing mode so the entire selection can receive input.
func recorderOverlayPixels(raw, painted []byte, drawing bool) {
	for i := 0; i+3 < len(raw) && i+3 < len(painted); i += 4 {
		if raw[i] != painted[i] || raw[i+1] != painted[i+1] || raw[i+2] != painted[i+2] {
			painted[i+3] = 255
			continue
		}
		painted[i], painted[i+1], painted[i+2], painted[i+3] = 0, 0, 0, 0
		if drawing {
			painted[i+3] = 1
		}
	}
}
