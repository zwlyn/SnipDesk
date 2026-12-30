package main

type uiVectorKey struct {
	name string
	size int
	ink  uintptr
}

var uiVectorCache = map[uiVectorKey]*Bitmap{}

// Premultiplied alpha, so the same high-resolution master can be drawn on
// any hover/selected background without jagged edges or a white square.
func drawUIVector(dc uintptr, name string, x, y, size int, ink uintptr) bool {
	mask, ok := uiVectorMasks[name]
	if !ok || size < 1 {
		return false
	}
	key := uiVectorKey{name, size, ink}
	b := uiVectorCache[key]
	if b == nil {
		b = newBitmap(size, size)
		if b == nil {
			return false
		}
		for yy := 0; yy < size; yy++ {
			for xx := 0; xx < size; xx++ {
				a := uint32(iconAlpha(mask, 96, size, xx, yy))
				i := (yy*size + xx) * 4
				for c := 0; c < 3; c++ {
					shift := uint(16 - 8*c)
					b.Data[i+c] = byte((uint32(ink>>shift&255)*a + 127) / 255)
				}
				b.Data[i+3] = byte(a)
			}
		}
		if len(uiVectorCache) >= 256 {
			freeUIVectors()
		}
		uiVectorCache[key] = b
	}
	return call(alphaBlend, dc, i(x), i(y), i(size), i(size), b.DC, 0, 0, i(size), i(size), 0x01ff0000) != 0
}
func freeUIVectors() {
	for k, b := range uiVectorCache {
		b.free()
		delete(uiVectorCache, k)
	}
}
