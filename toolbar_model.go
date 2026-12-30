package main

// Keep existing tool IDs stable; insert recording visually before export actions.
const recordingTool = 18
const scrollTool = 19
const toolbarTools = 20

var captureToolbarIDs = [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, recordingTool, scrollTool, 14, 15, 16, 17}
var pinToolbarIDs = [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17}

func toolbarIDs(pinEdit bool) []int {
	if pinEdit {
		return pinToolbarIDs[:]
	}
	return captureToolbarIDs[:]
}
func toolIDAtSlot(slot int, pinEdit bool) int {
	ids := toolbarIDs(pinEdit)
	if slot < 0 || slot >= len(ids) {
		return -1
	}
	return ids[slot]
}
func slotForTool(id int, pinEdit bool) int {
	for slot, v := range toolbarIDs(pinEdit) {
		if v == id {
			return slot
		}
	}
	return -1
}
