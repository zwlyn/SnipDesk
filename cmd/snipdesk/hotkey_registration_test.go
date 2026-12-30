package main

import "testing"

func TestStartupConflict(t *testing.T) {
	s := defaults()
	active := map[int]Hotkey{}
	add := func(id int, h Hotkey) bool { return id != 4 }
	remove := func(id int) { t.Fatal("unexpected removal", id) }
	failed, blocking := reconcileHotkeys(active, s, s, false, add, remove)
	if blocking || len(failed) != 1 || failed[0] != 3 || active[1] != s.keys()[0] || active[2] != s.keys()[1] || active[5] != s.keys()[4] {
		t.Fatal(failed, blocking, active)
	}
	next := s
	next.DefaultWidth = 5
	failed, blocking = reconcileHotkeys(active, next, s, true, add, remove)
	if blocking || len(failed) != 1 || len(missingHotkeys(next, active)) != 1 {
		t.Fatal(failed, blocking)
	}
	reconcileHotkeys(active, s, s, false, func(id int, h Hotkey) bool {
		if id != 4 {
			t.Fatal(id)
		}
		return true
	}, remove)
	if len(missingHotkeys(s, active)) != 0 {
		t.Fatal(active)
	}
	next.setHot(3, Hotkey{})
	removed := 0
	reconcileHotkeys(active, next, s, true, func(id int, h Hotkey) bool { t.Fatal(id); return false }, func(id int) { removed = id })
	if removed != 4 || len(missingHotkeys(next, active)) != 0 {
		t.Fatal(removed, active)
	}
}
func TestChangedConflictRollback(t *testing.T) {
	s := defaults()
	next := s
	next.setHot(0, Hotkey{113, 0})
	active := map[int]Hotkey{}
	add := func(id int, h Hotkey) bool { return h.Key != 113 && id != 4 }
	remove := func(id int) {
		if id != 1 {
			t.Fatal("unexpected removal", id)
		}
	}
	reconcileHotkeys(active, s, s, false, add, remove)
	_, blocking := reconcileHotkeys(active, next, s, true, add, remove)
	if !blocking {
		t.Fatal("new conflict accepted")
	}
	reconcileHotkeys(active, s, s, false, add, remove)
	if active[1] != s.keys()[0] || active[2] != s.keys()[1] {
		t.Fatal(active)
	}
}
func TestSwapBindings(t *testing.T) {
	s := defaults()
	next := s
	next.setHot(0, s.keys()[1])
	next.setHot(1, s.keys()[0])
	active := map[int]Hotkey{}
	held := map[int]Hotkey{}
	add := func(id int, h Hotkey) bool {
		for _, v := range held {
			if v == h {
				return false
			}
		}
		held[id] = h
		return true
	}
	remove := func(id int) { delete(held, id) }
	reconcileHotkeys(active, s, s, false, add, remove)
	failed, blocking := reconcileHotkeys(active, next, s, true, add, remove)
	if blocking || len(failed) != 0 || active[1] != s.keys()[1] || active[2] != s.keys()[0] {
		t.Fatal(failed, active)
	}
}

func TestRestoreActiveHotkeysSkipsExistingConflict(t *testing.T) {
	s := defaults()
	saved := map[int]Hotkey{1: s.keys()[0], 2: s.keys()[1]}
	active := map[int]Hotkey{1: {113, 0}, 2: s.keys()[1], 3: s.keys()[2]}
	var added, removed []int
	failed := restoreActiveHotkeys(active, saved, func(id int, h Hotkey) bool { added = append(added, id); return true }, func(id int) { removed = append(removed, id) })
	if len(failed) != 0 || len(added) != 1 || added[0] != 1 || len(removed) != 2 || len(active) != 2 || active[1] != saved[1] || active[2] != saved[2] {
		t.Fatal(failed, added, removed, active)
	}
}
func TestRestoreActiveHotkeysReportsOnlyActualFailure(t *testing.T) {
	s := defaults()
	saved := map[int]Hotkey{1: s.keys()[0]}
	active := map[int]Hotkey{}
	failed := restoreActiveHotkeys(active, saved, func(id int, h Hotkey) bool { return false }, func(id int) { t.Fatal(id) })
	if len(failed) != 1 || failed[0] != 0 {
		t.Fatal(failed)
	}
}
