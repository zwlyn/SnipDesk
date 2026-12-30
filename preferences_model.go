package main

import "fmt"

type Hotkey struct{ Key, Mod int }

const hotCount = 7

var hotNames = [hotCount]string{"截图", "贴图", "备用截图", "备用贴图", "显示/隐藏当前组贴图", "切换鼠标穿透", "延迟截图"}

type Settings struct {
	AutoDetect, Loupe, History, AutoSave, Backup                          bool
	CaptureKey, PinKey, CaptureMod, PinMod                                int
	ExtraHot                                                              [5]Hotkey
	ToolbarScale, DefaultWidth, DefaultTextSize, PinOpacity, DelaySeconds int
	SaveDir                                                               string
	SaveFormat                                                            int // 0 PNG, 1 JPEG, 2 BMP
	TrayClick, StartWithWindows, DetectControls                           bool
	MaskOpacity                                                           int
	PickerRGB, PickerHints                                                bool
	Watermark                                                             WatermarkSpec
}

func defaults() Settings {
	return Settings{AutoDetect: true, Loupe: true, History: true, CaptureKey: 112, PinKey: 114, ExtraHot: [5]Hotkey{{65, 3}, {80, 3}, {114, 4}, {0, 0}, {0, 0}}, DefaultWidth: 2, DefaultTextSize: 24, PinOpacity: 100, DelaySeconds: 3, TrayClick: true, DetectControls: true, MaskOpacity: 54, PickerHints: true, Watermark: defaultWatermark()}
}
func (s Settings) keys() [hotCount]Hotkey {
	return [hotCount]Hotkey{{s.CaptureKey, s.CaptureMod}, {s.PinKey, s.PinMod}, s.ExtraHot[0], s.ExtraHot[1], s.ExtraHot[2], s.ExtraHot[3], s.ExtraHot[4]}
}
func (s *Settings) setHot(n int, h Hotkey) {
	switch n {
	case 0:
		s.CaptureKey, s.CaptureMod = h.Key, h.Mod
	case 1:
		s.PinKey, s.PinMod = h.Key, h.Mod
	default:
		s.ExtraHot[n-2] = h
	}
}
func validHot(h Hotkey) bool {
	if h.Key == 0 {
		return h.Mod == 0
	}
	if h.Mod < 0 || h.Mod > 15 || h.Key == 123 {
		return false
	}
	if h.Key == 44 || h.Key >= 112 && h.Key <= 135 {
		return true
	}
	if h.Mod&11 == 0 {
		return false
	}
	return h.Key >= 48 && h.Key <= 57 || h.Key >= 65 && h.Key <= 90 || h.Key >= 33 && h.Key <= 40 || h.Key == 32 || h.Key == 45 || h.Key == 46 || h.Key == 44 || h.Key >= 96 && h.Key <= 111 || h.Key >= 186 && h.Key <= 192 || h.Key >= 219 && h.Key <= 222
}
func validateKeys(s Settings) error {
	seen := map[Hotkey]int{}
	for n, h := range s.keys() {
		if !validHot(h) {
			return fmt.Errorf("%s：无效或保留的快捷键（F12 由系统保留）", hotNames[n])
		}
		if h.Key == 0 {
			continue
		}
		if prev, ok := seen[h]; ok {
			return fmt.Errorf("%s与%s快捷键重复", hotNames[prev], hotNames[n])
		}
		seen[h] = n
	}
	return nil
}
func hotLabel(h Hotkey) string {
	if h.Key == 0 {
		return "未设置"
	}
	s := ""
	for _, m := range []struct {
		bit  int
		name string
	}{{2, "Ctrl+"}, {1, "Alt+"}, {4, "Shift+"}, {8, "Win+"}} {
		if h.Mod&m.bit != 0 {
			s += m.name
		}
	}
	switch {
	case h.Key >= 112 && h.Key <= 135:
		return s + fmt.Sprintf("F%d", h.Key-111)
	case h.Key >= 48 && h.Key <= 57 || h.Key >= 65 && h.Key <= 90:
		return s + string(rune(h.Key))
	case h.Key >= 96 && h.Key <= 105:
		return s + fmt.Sprintf("Num%d", h.Key-96)
	}
	names := map[int]string{32: "Space", 33: "PageUp", 34: "PageDown", 35: "End", 36: "Home", 37: "Left", 38: "Up", 39: "Right", 40: "Down", 44: "PrintScreen", 45: "Insert", 46: "Delete", 106: "Num*", 107: "Num+", 109: "Num-", 110: "Num.", 111: "Num/", 186: ";", 187: "=", 188: ",", 189: "-", 190: ".", 191: "/", 192: "`", 219: "[", 220: "\\", 221: "]", 222: "'"}
	if n, ok := names[h.Key]; ok {
		return s + n
	}
	return s + fmt.Sprintf("VK %d", h.Key)
}
func normalizeSettings(s *Settings) {
	d := defaults()
	if s.Watermark.Size == 0 {
		s.Watermark = defaultWatermark()
	}
	s.Watermark = normalizedWatermark(s.Watermark)
	if s.MaskOpacity < 0 || s.MaskOpacity > 90 {
		s.MaskOpacity = d.MaskOpacity
	}
	if validateKeys(*s) != nil {
		for n, h := range d.keys() {
			s.setHot(n, h)
		}
	}
	if s.ToolbarScale != 0 && (s.ToolbarScale < 100 || s.ToolbarScale > 200) {
		s.ToolbarScale = 0
	}
	if s.DefaultWidth < 1 || s.DefaultWidth > 30 {
		s.DefaultWidth = 2
	}
	if s.DefaultTextSize < 8 || s.DefaultTextSize > 96 {
		s.DefaultTextSize = 24
	}
	if s.PinOpacity < 10 || s.PinOpacity > 100 {
		s.PinOpacity = 100
	}
	if s.DelaySeconds < 1 || s.DelaySeconds > 60 {
		s.DelaySeconds = 3
	}
	if s.SaveFormat < 0 || s.SaveFormat > 2 {
		s.SaveFormat = 0
	}
}

// Only display real errors, never a nil recovery result. Pairs are labels
// followed by errors. Used for startup and settings transactions.
func preferenceFailure(primary error, label1 string, err1 error, label2 string, err2 error) error {
	var text string
	if primary != nil {
		text = primary.Error()
	}
	for _, item := range []struct {
		label string
		err   error
	}{{label1, err1}, {label2, err2}} {
		if item.err == nil {
			continue
		}
		if text != "" {
			text += "\n"
		}
		text += item.label + "：" + item.err.Error()
	}
	if text == "" {
		return nil
	}
	return fmt.Errorf("%s", text)
}
