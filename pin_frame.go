package main

// The frame occupies two physical pixels outside the image. Pin dimensions and
// backup coordinates continue to describe the image, not the enclosing window.
const pinFrame = 2

func pinOuter(x, y, w, h int) (int, int, int, int) {
	return x - pinFrame, y - pinFrame, w + 2*pinFrame, h + 2*pinFrame
}

func pinInner(x, y int) (int, int) { return x + pinFrame, y + pinFrame }

func pinZoomOrigin(mouse, outer, oldSize, newSize int) int {
	if oldSize < 1 {
		return outer
	}
	return mouse - pinFrame - int(float64(mouse-outer-pinFrame)*float64(newSize)/float64(oldSize))
}

func pinSourcePixel(client, display, source int) int {
	if display < 1 || source < 1 {
		return 0
	}
	return min(max(client-pinFrame, 0), display-1) * source / display
}
