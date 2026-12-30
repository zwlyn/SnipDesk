package main

import "math"

func editableStroke(kind string) bool {
	switch kind {
	case "rect", "ellipse", "line", "arrow", "free", "marker", "polyline":
		return true
	}
	return false
}
func boundedStrokeWidth(n int) int {
	if n < 1 {
		return 1
	}
	if n > 30 {
		return 30
	}
	return n
}

// Match the painted outline, not the whole interior of an unfilled shape.
// This lets a user draw inside a large hollow rectangle without selecting it.
func outlineShapeHit(kind string, filled bool, l, t, r, b, x, y, tol float64) bool {
	if x < l-tol || x > r+tol || y < t-tol || y > b+tol {
		return false
	}
	if kind == "rect" {
		return filled || math.Min(math.Min(math.Abs(x-l), math.Abs(x-r)), math.Min(math.Abs(y-t), math.Abs(y-b))) <= tol
	}
	rx, ry := (r-l)/2, (b-t)/2
	if rx < 1 || ry < 1 {
		return true
	}
	dx, dy := x-(l+r)/2, y-(t+b)/2
	outer := dx*dx/((rx+tol)*(rx+tol))+dy*dy/((ry+tol)*(ry+tol)) <= 1
	if !outer {
		return false
	}
	if filled || rx <= tol || ry <= tol {
		return true
	}
	return dx*dx/((rx-tol)*(rx-tol))+dy*dy/((ry-tol)*(ry-tol)) >= 1
}
