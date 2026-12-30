package main

// Every ordinary capture slot is retained, including disabled export actions.
// Recording-only actions live in the separate recorder control strip.
var recorderToolbarIDs = captureToolbarIDs

const recorderDesktopTool = 20
const recorderClearTool = 21

func recorderCaptureToolEnabled(id int) bool { return id >= 0 && id <= 13 && id != 10 }

// Keep the annotation row fixed. Place the independent control strip outside
// both the selection and the reserved annotation/options footprint if possible.
func recorderControlPosition(l, t, r, b, al, at, ar, ab, wl, wt, wr, wb, w, h, gap int) (int, int) {
	x := max(wl, min(ar-w, wr-w))
	y := max(wt, min(at, wb-h))
	intersects := func(x, y, l, t, r, b int) bool { return x < r && x+w > l && y < b && y+h > t }
	for _, p := range [][2]int{{x, ab + gap}, {x, at - h - gap}, {al - w - gap, y}, {ar + gap, y}, {max(wl, min(r-w, wr-w)), b + gap}, {max(wl, min(r-w, wr-w)), t - h - gap}} {
		if p[0] >= wl && p[1] >= wt && p[0]+w <= wr && p[1]+h <= wb && !intersects(p[0], p[1], al, at, ar, ab) && !intersects(p[0], p[1], l, t, r, b) {
			return p[0], p[1]
		}
	}
	for _, p := range [][2]int{{x, ab + gap}, {x, at - h - gap}, {al - w - gap, y}, {ar + gap, y}} {
		if p[0] >= wl && p[1] >= wt && p[0]+w <= wr && p[1]+h <= wb && !intersects(p[0], p[1], al, at, ar, ab) {
			return p[0], p[1]
		}
	}
	return x, max(wt, min(wb-h, ab+gap))
}
