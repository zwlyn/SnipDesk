package main

// Reconcile only changed or missing registrations. Never drop working,
// unchanged shortcuts just because a different shortcut is occupied.
// A missing unchanged binding is retried but is not a transaction failure.
func reconcileHotkeys(active map[int]Hotkey, desired, previous Settings, strict bool, add func(int, Hotkey) bool, remove func(int)) (failed []int, blocking bool) {
	want, old := desired.keys(), previous.keys()
	for id, h := range active {
		if want[id-1] != h {
			remove(id)
			delete(active, id)
		}
	}
	for n, h := range want {
		if h.Key == 0 || active[n+1] == h {
			continue
		}
		if add(n+1, h) {
			active[n+1] = h
			continue
		}
		failed = append(failed, n)
		if strict && h != old[n] {
			blocking = true
		}
	}
	return
}

func missingHotkeys(s Settings, active map[int]Hotkey) []int {
	var missing []int
	for n, h := range s.keys() {
		if h.Key != 0 && active[n+1] != h {
			missing = append(missing, n)
		}
	}
	return missing
}

// Restore only bindings that were active before a failed preference change.
// Do not re-attempt known occupied shortcuts that were already missing.
func restoreActiveHotkeys(active, saved map[int]Hotkey, add func(int, Hotkey) bool, remove func(int)) (failed []int) {
	for id, h := range active {
		if saved[id] != h {
			remove(id)
			delete(active, id)
		}
	}
	for id := 1; id <= hotCount; id++ {
		h, ok := saved[id]
		if !ok || active[id] == h {
			continue
		}
		if add(id, h) {
			active[id] = h
		} else {
			failed = append(failed, id-1)
		}
	}
	return
}
