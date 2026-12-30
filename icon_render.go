package main

// Area-filter the vector master at the actual device-pixel target size.
// Integer overlap weights make the result deterministic at fractional DPI.
func iconAlpha(mask []byte, master, size, x, y int) byte {
	if master < 1 || size < 1 || len(mask) != master*master {
		return 0
	}
	x0, x1, y0, y1 := x*master, (x+1)*master, y*master, (y+1)*master
	sum := 0
	for sy := y0 / size; sy < (y1+size-1)/size; sy++ {
		wy := min(y1, (sy+1)*size) - max(y0, sy*size)
		for sx := x0 / size; sx < (x1+size-1)/size; sx++ {
			wx := min(x1, (sx+1)*size) - max(x0, sx*size)
			sum += int(mask[sy*master+sx]) * wx * wy
		}
	}
	return byte((sum + master*master/2) / (master * master))
}
