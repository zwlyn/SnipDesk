package main

const prefClientW, prefClientH = 760, 600

// Fit the fixed logical layout inside the work area, including non-client chrome.
func prefFit(dpi, workW, workH int) int {
	if dpi < 96 {
		dpi = 96
	}
	v := dpi * 100 / 96
	v = min(v, (workW-24)*100/(prefClientW+20))
	v = min(v, (workH-24)*100/(prefClientH+48))
	return max(40, v)
}
