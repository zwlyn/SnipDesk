package main

import "math"

// Float coordinates preserve fractional arrow edges at every angle.
type strokePoint struct{ X, Y float32 }

// arrowOutline forms one solid, non-overlapping polygon with a filled head.
// Its tip stays at the actual mouse endpoint. Short arrows scale their head
// and shaft together rather than allowing wings to extend behind the start.
func arrowOutline(x, y, ex, ey, width float64) []strokePoint {
	dx, dy := ex-x, ey-y
	length := math.Hypot(dx, dy)
	if length < 1-1e-9 || width <= 0 {
		return nil
	}
	ux, uy := dx/length, dy/length
	nx, ny := -uy, ux
	shaft := math.Min(width, length*0.55)
	head := math.Min(math.Max(10, shaft*3.5+4), length*0.70)
	wing := math.Max(shaft*0.9, head*0.36)
	wing = math.Min(wing, head*0.65)
	baseX, baseY := ex-ux*head, ey-uy*head
	pt := func(a, b, offset float64) strokePoint {
		return strokePoint{float32(a + nx*offset), float32(b + ny*offset)}
	}
	return []strokePoint{
		pt(x, y, shaft/2), pt(baseX, baseY, shaft/2), pt(baseX, baseY, wing),
		{float32(ex), float32(ey)}, pt(baseX, baseY, -wing), pt(baseX, baseY, -shaft/2), pt(x, y, -shaft/2),
	}
}
