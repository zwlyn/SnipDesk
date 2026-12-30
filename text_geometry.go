package main

import "math"

// Coordinates are in screen pixels; positive angles rotate clockwise.
func rotateXY(x, y, cx, cy, angle float64) (float64, float64) {
	s, c := math.Sincos(angle * math.Pi / 180)
	dx, dy := x-cx, y-cy
	return cx + c*dx - s*dy, cy + s*dx + c*dy
}
func normalizeAngle(a float64) float64 { return math.Mod(math.Mod(a+180, 360)+360, 360) - 180 }
func scaleTextBox(w, h, font int, factor float64) (int, int, int) {
	if font < 8 {
		font = 8
	}
	if font > 96 {
		font = 96
	}
	size := min(96, max(8, int(math.Round(float64(font)*factor))))
	f := float64(size) / float64(font)
	return max(8, int(math.Round(float64(w)*f))), max(8, int(math.Round(float64(h)*f))), size
}

// Project a corner drag onto its original diagonal, anchoring the opposite
// corner in world space. Crossing the anchor clamps at the minimum size.
func anchoredTextScale(left, top, w, h, font, corner int, angle, dx, dy float64) (int, int, int, int, int) {
	cx, cy := float64(left)+float64(w)/2, float64(top)+float64(h)/2
	sx, sy := 1.0, 1.0
	if corner == 3 || corner == 6 {
		sx = -1
	}
	if corner == 3 || corner == 4 {
		sy = -1
	}
	ax, ay := rotateXY(cx-sx*float64(w)/2, cy-sy*float64(h)/2, cx, cy, angle)
	vx, vy := rotateXY(sx*float64(w), sy*float64(h), 0, 0, angle)
	denom := vx*vx + vy*vy
	factor := 1.0
	if denom > 0 {
		factor = 1 + (dx*vx+dy*vy)/denom
	}
	nw, nh, nf := scaleTextBox(w, h, font, factor)
	nx, ny := rotateXY(sx*float64(nw)/2, sy*float64(nh)/2, 0, 0, angle)
	return int(math.Round(ax + nx - float64(nw)/2)), int(math.Round(ay + ny - float64(nh)/2)), nw, nh, nf
}

// Accumulate high-resolution wheel deltas; a partial notch must not be
// treated as a whole step (otherwise precision touchpads change size too fast).
func accumulateWheel(remainder, delta int) (int, int) {
	total := remainder + delta
	return total / 120, total % 120
}

// Fit a text box vertically while anchoring its rotated top edge. Never grow
// beyond the selection. The caller can show the remaining overflow if space
// is insufficient. Return the original box if its top edge is already outside.
func fitTextHeight(left, top, w, h, desired int, angle float64, sl, st, sr, sb int) (int, int, int) {
	if desired <= h {
		return left, top, h
	}
	cx, cy := float64(left)+float64(w)/2, float64(top)+float64(h)/2
	ax, ay := rotateXY(float64(left), float64(top), cx, cy, angle)
	bx, by := rotateXY(float64(left+w), float64(top), cx, cy, angle)
	vx, vy := rotateXY(0, 1, 0, 0, angle)
	limit := float64(desired)
	for _, p := range [][2]float64{{ax, ay}, {bx, by}} {
		if p[0] < float64(sl)-1e-6 || p[0] > float64(sr)+1e-6 || p[1] < float64(st)-1e-6 || p[1] > float64(sb)+1e-6 {
			return left, top, h
		}
		if vx > 1e-9 {
			limit = math.Min(limit, (float64(sr)-p[0])/vx)
		} else if vx < -1e-9 {
			limit = math.Min(limit, (float64(sl)-p[0])/vx)
		}
		if vy > 1e-9 {
			limit = math.Min(limit, (float64(sb)-p[1])/vy)
		} else if vy < -1e-9 {
			limit = math.Min(limit, (float64(st)-p[1])/vy)
		}
	}
	nh := int(math.Floor(limit + 1e-7))
	if nh <= h {
		return left, top, h
	}
	return int(math.Round((ax+bx)/2 + vx*float64(nh)/2 - float64(w)/2)), int(math.Round((ay+by)/2 + vy*float64(nh)/2 - float64(nh)/2)), nh
}
