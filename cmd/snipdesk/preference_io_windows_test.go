package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsPreferencePersistenceOverwrite(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	s := defaults()
	s.StartWithWindows = true
	s.PinOpacity = 70
	s.SaveFormat = 1
	if e := persistSettings(s); e != nil {
		t.Fatal(e)
	}
	s.SaveFormat = 2
	s.StartWithWindows = false
	s.SaveDir = `C:\shots`
	if e := persistSettings(s); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dataDir(), "settings.json"))
	if e != nil {
		t.Fatal(e)
	}
	r := defaults()
	if e = json.Unmarshal(b, &r); e != nil || r != s {
		t.Fatal(e, r, s)
	}
}
func TestWindowsOutputDirectoryProbe(t *testing.T) {
	s := defaults()
	d := t.TempDir()
	s.SaveDir = filepath.Join(d, "new", "shots")
	if e := validateOutputDirectory(s); e != nil {
		t.Fatal(e)
	}
	a, e := os.ReadDir(s.SaveDir)
	if e != nil || len(a) != 0 {
		t.Fatal(e, a)
	}
	s.SaveDir = filepath.Join(d, "file")
	if e = os.WriteFile(s.SaveDir, []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	if validateOutputDirectory(s) == nil {
		t.Fatal("file accepted as directory")
	}
}
