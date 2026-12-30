package main

import "testing"

func TestPreferenceLayoutFitsWorkArea(t *testing.T) {
	for _, v := range []struct{ dpi, w, h, want int }{{96, 1920, 1040, 100}, {144, 2560, 1400, 150}, {192, 3840, 2120, 200}, {144, 1366, 728, 108}, {96, 1024, 600, 88}} {
		n := prefFit(v.dpi, v.w, v.h)
		if n != v.want {
			t.Fatalf("DPI %d area %dx%d: scale=%d want %d", v.dpi, v.w, v.h, n, v.want)
		}
		if (prefClientW+20)*n/100+24 > v.w || (prefClientH+48)*n/100+24 > v.h {
			t.Fatal("layout exceeds work area")
		}
	}
}
