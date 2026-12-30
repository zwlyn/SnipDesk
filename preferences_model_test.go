package main

import (
	"encoding/json"
	"testing"
)

func TestPreferenceDefaults(t *testing.T) {
	s := defaults()
	if err := validateKeys(s); err != nil {
		t.Fatal(err)
	}
	if hotLabel(s.keys()[0]) != "F1" || hotLabel(s.keys()[1]) != "F3" || s.AutoSave || s.Backup || s.StartWithWindows {
		t.Fatal(s)
	}
}
func TestHotkeyValidation(t *testing.T) {
	s := defaults()
	s.setHot(0, Hotkey{65, 3})
	if validateKeys(s) == nil {
		t.Fatal("duplicate accepted")
	}
	s.setHot(2, Hotkey{})
	if err := validateKeys(s); err != nil {
		t.Fatal(err)
	}
	if validHot(Hotkey{123, 0}) || validHot(Hotkey{65, 0}) || validHot(Hotkey{0, 1}) {
		t.Fatal("invalid hotkey accepted")
	}
	if !validHot(Hotkey{44, 0}) || !validHot(Hotkey{88, 15}) {
		t.Fatal("valid rejected")
	}
	if hotLabel(Hotkey{88, 15}) != "Ctrl+Alt+Shift+Win+X" {
		t.Fatal("label")
	}
}
func TestPreferencesLegacyMigration(t *testing.T) {
	s := defaults()
	if err := json.Unmarshal([]byte(`{"CaptureKey":113,"PinKey":115,"Loupe":false,"ToolbarScale":150}`), &s); err != nil {
		t.Fatal(err)
	}
	normalizeSettings(&s)
	if s.CaptureKey != 113 || s.PinKey != 115 || s.Loupe || s.ToolbarScale != 150 || s.DefaultWidth != 2 || s.MaskOpacity != 54 || !s.DetectControls {
		t.Fatal(s)
	}
}
func TestPreferenceRoundTrip(t *testing.T) {
	s := defaults()
	s.setHot(0, Hotkey{88, 3})
	s.setHot(1, Hotkey{})
	s.SaveDir = `D:\shots`
	s.PinOpacity = 60
	s.StartWithWindows = true
	s.MaskOpacity = 0
	b, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	r := defaults()
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	normalizeSettings(&r)
	if r != s {
		t.Fatal(r, s)
	}
}
func TestPreferenceNormalizeInvalid(t *testing.T) {
	s := defaults()
	s.DefaultWidth = 100
	s.DefaultTextSize = 0
	s.DelaySeconds = -1
	s.PinOpacity = 0
	s.SaveFormat = 8
	s.MaskOpacity = 99
	s.ToolbarScale = 400
	normalizeSettings(&s)
	if s != defaults() {
		t.Fatal(s)
	}
}

func TestPickerPreferenceMigration(t *testing.T) {
	s := defaults()
	if e := json.Unmarshal([]byte(`{"CaptureKey":112,"Loupe":true}`), &s); e != nil {
		t.Fatal(e)
	}
	if s.PickerRGB || !s.PickerHints {
		t.Fatal(s)
	}
	s.PickerRGB = true
	s.PickerHints = false
	b, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	next := defaults()
	if e = json.Unmarshal(b, &next); e != nil || next != s {
		t.Fatal(e, next)
	}
}
