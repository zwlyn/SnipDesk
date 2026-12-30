package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var settings = defaults()

func dataDir() string {
	d, e := os.UserConfigDir()
	if e != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "SnipDesk")
}
func loadSettings() {
	b, e := os.ReadFile(filepath.Join(dataDir(), "settings.json"))
	if e == nil {
		candidate := defaults()
		if json.Unmarshal(b, &candidate) == nil {
			settings = candidate
		}
	}
	normalizeSettings(&settings)
	pickerRGB = settings.PickerRGB
	strokeWidth = settings.DefaultWidth
	textSize = settings.DefaultTextSize
	detectElements = settings.DetectControls
}
func persistSettings(s Settings) error {
	if e := os.MkdirAll(dataDir(), 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	return writeCompleteFile(filepath.Join(dataDir(), "settings.json"), func(w io.Writer) error {
		_, e := w.Write(b)
		return e
	})
}
func checked(b bool, s string) string {
	if b {
		return "✓ " + s
	}
	return "    " + s
}

func bitmapImage(b *Bitmap) *image.NRGBA {
	call(gdiFlush)
	im := image.NewNRGBA(image.Rect(0, 0, b.W, b.H))
	for j := 0; j < len(b.Data); j += 4 {
		im.Pix[j] = b.Data[j+2]
		im.Pix[j+1] = b.Data[j+1]
		im.Pix[j+2] = b.Data[j]
		im.Pix[j+3] = 255
	}
	return im
}
func imageBitmap(im image.Image) *Bitmap {
	r := im.Bounds()
	b := newBitmap(r.Dx(), r.Dy())
	if b == nil {
		return nil
	}
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			r1, g1, b1, a := im.At(x+r.Min.X, y+r.Min.Y).RGBA()
			j := (y*b.W + x) * 4 // composite on white (GDI windows are opaque)
			b.Data[j] = byte((b1 + 65535 - a) >> 8)
			b.Data[j+1] = byte((g1 + 65535 - a) >> 8)
			b.Data[j+2] = byte((r1 + 65535 - a) >> 8)
		}
	}
	return b
}
func readImage(path string) *Bitmap {
	if strings.EqualFold(filepath.Ext(path), ".bmp") {
		return readBMP(path)
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 25000000 {
		return nil
	}
	_, e = f.Seek(0, 0)
	if e != nil {
		return nil
	}
	im, _, e := image.Decode(f)
	if e != nil {
		return nil
	}
	return imageBitmap(im)
}
func writeImage(path string, b *Bitmap) error {
	return writeBitmapFile(path, b, ".png")
}
func writeBitmapFile(path string, b *Bitmap, ext string) error {
	if b == nil || len(b.Data) == 0 {
		return fmt.Errorf("没有可保存的图像")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	im := bitmapImage(b)
	return writeImageFile(path, im, ext)
}
func outputDir() string { return outputDirFor(settings) }
func outputDirFor(s Settings) string {
	if s.SaveDir != "" {
		return s.SaveDir
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return filepath.Join(dataDir(), "Pictures")
	}
	return filepath.Join(home, "Pictures", "SnipDesk")
}
func validateOutputDirectory(s Settings) error {
	d := outputDirFor(s)
	if e := os.MkdirAll(d, 0700); e != nil {
		return fmt.Errorf("保存目录不可用：%w", e)
	}
	f, e := os.CreateTemp(d, ".snipdesk-write-test-*")
	if e != nil {
		return fmt.Errorf("保存目录不可写：%w", e)
	}
	name := f.Name()
	defer os.Remove(name)
	return f.Close()
}
func quickPath() string {
	return filepath.Join(outputDir(), "SnipDesk_"+time.Now().Format("20060102_150405.000000")+[]string{".png", ".jpg", ".bmp"}[settings.SaveFormat])
}
func writeConfiguredImage(path string, b *Bitmap) error {
	return writeBitmapFile(path, b, []string{".png", ".jpg", ".bmp"}[clamp(settings.SaveFormat, 0, 2)])
}
func quickSave(b *Bitmap) bool {
	if e := writeConfiguredImage(quickPath(), b); e != nil {
		alert("快速保存失败：" + e.Error())
		return false
	}
	return true
}
func autoSave(b *Bitmap) {
	if e := writeConfiguredImage(quickPath(), b); e != nil {
		alert("自动保存失败：" + e.Error())
	}
}
func copyText(s string) bool {
	v, e := syscall.UTF16FromString(s)
	if e != nil {
		return false
	}
	mem := call(globalAlloc, 2, i(len(v)*2))
	if mem == 0 {
		return false
	}
	a := call(globalLock, mem)
	if a == 0 {
		call(globalFree, mem)
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(a)), len(v)), v)
	call(globalUnlock, mem)
	if !openClipboardRetry() {
		call(globalFree, mem)
		return false
	}
	defer call(closeClipboard)
	if call(emptyClipboard) == 0 {
		call(globalFree, mem)
		return false
	}
	if call(setClipboard, 13, mem) == 0 {
		call(globalFree, mem)
		return false
	}
	return true
}
func pixelHex(b *Bitmap, x, y int) string {
	if b == nil {
		return ""
	}
	x = clamp(x, 0, b.W-1)
	y = clamp(y, 0, b.H-1)
	call(gdiFlush)
	j := (y*b.W + x) * 4
	return fmt.Sprintf("#%02X%02X%02X", b.Data[j+2], b.Data[j+1], b.Data[j])
}
func textBitmap(s string) *Bitmap {
	if len([]rune(s)) > 5000 {
		s = string([]rune(s)[:5000])
	}
	if s == "" {
		return nil
	}
	if c, ok := parsePickedColor(s); ok {
		bm := newBitmap(180, 100)
		if bm != nil {
			fill(bm.DC, rect(0, 0, 180, 70), color(c.R, c.G, c.B))
			fill(bm.DC, rect(0, 70, 180, 30), color(34, 38, 44))
			text(bm.DC, rect(0, 70, 180, 30), s, white, smallFont, 1|4|32)
		}
		return bm
	}
	dc := call(createDC, 0)
	if dc == 0 {
		return nil
	}
	defer call(deleteDC, dc)
	old := call(selectObj, dc, annotFont)
	defer call(selectObj, dc, old)
	v := rect(0, 0, 800, 0)
	call(drawText, dc, str(s), i(-1), uintptr(unsafe.Pointer(&v)), 0x400|0x10|0x800)
	bm := newBitmap(clamp(v.w()+24, 60, 1000), clamp(v.h()+24, 48, 3000))
	if bm != nil {
		fill(bm.DC, rect(0, 0, bm.W, bm.H), white)
		text(bm.DC, rect(12, 12, bm.W-24, bm.H-24), s, 0, annotFont, 0x10|0x800)
	}
	return bm
}

var dragQueryFile = p(sh, "DragQueryFileW")

func dropPaths(handle uintptr) []string {
	n := int(call(dragQueryFile, handle, 0xffffffff, 0, 0))
	out := []string{}
	for j := 0; j < min(n, 30); j++ {
		l := call(dragQueryFile, handle, i(j), 0, 0)
		if l == 0 || l > 32767 {
			continue
		}
		v := make([]uint16, l+1)
		call(dragQueryFile, handle, i(j), uintptr(unsafe.Pointer(&v[0])), l+1)
		out = append(out, syscall.UTF16ToString(v))
	}
	return out
}
func otherClipboard() (*Bitmap, []string) {
	if call(openClipboard, mainH) == 0 {
		return nil, nil
	}
	defer call(closeClipboard)
	if h := call(getClipboard, 15); h != 0 {
		return nil, dropPaths(h)
	}
	h := call(getClipboard, 13)
	if h == 0 {
		return nil, nil
	}
	size := call(globalSize, h)
	if size < 2 {
		return nil, nil
	}
	a := call(globalLock, h)
	if a == 0 {
		return nil, nil
	}
	defer call(globalUnlock, h)
	s := syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(a)), min(int(size/2), 10000)))
	return textBitmap(s), nil
}
func pasteFiles(paths []string, x, y int) {
	count := 0
	for j, f := range paths {
		if b := readImage(f); b != nil {
			if newPin(b, x+j*24, y+j*24) != 0 {
				count++
			}
		}
	}
	if count == 0 && len(paths) > 0 {
		alert("未找到可读取的 PNG、JPEG、BMP 或 GIF 图片。 ")
	}
}

type Shot struct {
	B    *Bitmap
	X, Y int
}

var shots []Shot
var replayIndex = -1
var captureBase *Bitmap
var editingPin uintptr

func clearShots() {
	for _, s := range shots {
		s.B.free()
	}
	shots = nil
	replayIndex = -1
}
func addShot(b *Bitmap) {
	if !settings.History || b == nil || len(b.Data) > 96<<20 {
		return
	}
	c := b.clone()
	if c == nil {
		return
	}
	shots = append(shots, Shot{c, int(sel.L) + screenX, int(sel.T) + screenY})
	size := 0
	for _, s := range shots {
		size += len(s.B.Data)
	}
	for len(shots) > 15 || size > 96<<20 {
		size -= len(shots[0].B.Data)
		shots[0].B.free()
		shots = shots[1:]
	}
}
func restoreBase() {
	if captureBase != nil && original != nil {
		blt(original.DC, 0, 0, sw, screenH, captureBase.DC, 0, 0)
		captureBase.free()
		captureBase = nil
	}
	replayIndex = -1
}
func placeSource(b *Bitmap, x, y int) bool {
	if original == nil || b == nil {
		return false
	}
	if captureBase == nil {
		captureBase = original.clone()
	} else {
		blt(original.DC, 0, 0, sw, screenH, captureBase.DC, 0, 0)
	}
	if captureBase == nil {
		return false
	}
	w, h := b.W, b.H
	if w > sw || h > screenH {
		scale := min(sw*1000/w, screenH*1000/h)
		w = max(1, w*scale/1000)
		h = max(1, h*scale/1000)
	}
	x = clamp(x-screenX, 0, sw-w)
	y = clamp(y-screenY, 0, screenH-h)
	call(setStretchMode, original.DC, 4)
	call(stretchBlt, original.DC, i(x), i(y), i(w), i(h), b.DC, 0, 0, i(b.W), i(b.H), SRCCOPY)
	sel = rect(x, y, w, h)
	shapes = nil
	active = nil
	mode = "move"
	clearHistory()
	refresh()
	return true
}
func replay(step int) {
	if len(shots) == 0 || editingPin != 0 {
		return
	}
	if replayIndex < 0 {
		replayIndex = len(shots) - 1
	} else {
		replayIndex = (replayIndex + step + len(shots)) % len(shots)
	}
	s := shots[replayIndex]
	placeSource(s.B, s.X, s.Y)
}
func historyMenu() {
	if len(shots) == 0 {
		alert("当前没有截图历史。")
		return
	}
	items := []string{}
	for j := len(shots) - 1; j >= 0; j-- {
		s := shots[j]
		items = append(items, fmt.Sprintf("第 %d 张 · %d × %d", j+1, s.B.W, s.B.H))
	}
	items = append(items, "清空历史")
	n := popup(mainH, items, 700) - 700
	if n == len(shots) {
		clearShots()
	} else if n >= 0 && n < len(shots) {
		s := shots[len(shots)-1-n]
		newPin(s.B.clone(), s.X, s.Y)
	}
}

var currentGroup = 1

func setGroup(n int) {
	currentGroup = n
	for h, p := range pins {
		if p.Group == n && !p.Hidden {
			call(showWindow, h, 5)
		} else {
			call(showWindow, h, 0)
		}
	}
}
func showGroup() {
	for h, p := range pins {
		if p.Group == currentGroup {
			p.Hidden = false
			call(showWindow, h, 5)
		}
	}
}
func hideGroup() {
	for h, p := range pins {
		if p.Group == currentGroup {
			p.Hidden = true
			call(showWindow, h, 0)
		}
	}
}
func groupMenu() { groupMenuFor(mainH) }
func groupMenuFor(owner uintptr) {
	n := popup(owner, []string{checked(currentGroup == 1, "第 1 组"), checked(currentGroup == 2, "第 2 组"), checked(currentGroup == 3, "第 3 组"), checked(currentGroup == 4, "第 4 组"), checked(currentGroup == 5, "第 5 组")}, 800)
	if n >= 800 && n <= 804 {
		setGroup(n - 799)
	}
}
func sizePin(h uintptr, p *Pin, w, hg int) {
	p.W, p.H = clamp(w, 1, 16000), clamp(hg, 1, 16000)
	call(setWindowPos, h, 0, 0, 0, i(p.W+2*pinFrame), i(p.H+2*pinFrame), 0x16)
	call(invalidate, h, 0, 0)
}
func transformedBitmap(b *Bitmap, op int) *Bitmap {
	w, hg := b.W, b.H
	if op == 1 || op == 2 {
		w, hg = hg, w
	}
	c := newBitmap(w, hg)
	if c == nil {
		return nil
	}
	call(gdiFlush)
	for y := 0; y < hg; y++ {
		for x := 0; x < w; x++ {
			sx, sy := x, y
			switch op {
			case 1:
				sx, sy = y, b.H-1-x
			case 2:
				sx, sy = b.W-1-y, x
			case 3:
				sx = b.W - 1 - x
			case 4:
				sy = b.H - 1 - y
			}
			copy(c.Data[(y*w+x)*4:(y*w+x)*4+4], b.Data[(sy*b.W+sx)*4:(sy*b.W+sx)*4+4])
		}
	}
	return c
}
func transformPin(h uintptr, p *Pin, op int) {
	c := transformedBitmap(p.B, op)
	if c == nil {
		return
	}
	var backup *Bitmap
	if p.GrayOriginal != nil {
		backup = transformedBitmap(p.GrayOriginal, op)
		if backup == nil {
			c.free()
			return
		}
		p.GrayOriginal.free()
	}
	p.GrayOriginal = backup
	p.B.free()
	p.B = c
	if op == 1 || op == 2 {
		sizePin(h, p, p.H, p.W)
	} else {
		call(invalidate, h, 0, 0)
	}
}
func thumbPin(h uintptr, p *Pin) {
	if p.Thumb {
		p.Thumb = false
		sizePin(h, p, p.OldW, p.OldH)
		return
	}
	p.Thumb = true
	p.OldW, p.OldH = p.W, p.H
	sizePin(h, p, 120, max(1, p.H*120/max(1, p.W)))
}

var getWndLong = p(u, "GetWindowLongPtrW")

func clickThrough(h uintptr, p *Pin, on bool) {
	style := call(getWndLong, h, i(-20))
	if on {
		style |= 0x20
	} else {
		style &^= 0x20
	}
	call(setWndLong, h, i(-20), style)
	p.Through = on
	call(setWindowPos, h, 0, 0, 0, 0, 0, 0x237)
	call(invalidate, h, 0, 0)
}
func editPin(h uintptr, p *Pin) {
	startPinEdit(h, p)
}
func pinKey(h uintptr, p *Pin, w uintptr) bool {
	ctrl := call(getKeyState, 17)&0x8000 != 0
	shift := call(getKeyState, 16)&0x8000 != 0
	switch w {
	case 27:
		if shift {
			call(destroyWindow, h)
			return true
		}
		p.Hidden = true
		call(showWindow, h, 0)
	case 46:
		call(destroyWindow, h)
	case 87:
		if !ctrl {
			return false
		}
		p.Hidden = true
		call(showWindow, h, 0)
	case 86:
		if !ctrl {
			return false
		}
		b := fromClipboard()
		if b == nil {
			var paths []string
			b, paths = otherClipboard()
			if b == nil && len(paths) > 0 {
				b = readImage(paths[0])
			}
		}
		if b != nil {
			p.GrayOriginal.free()
			p.GrayOriginal = nil
			p.B.free()
			p.B = b
			p.Thumb = false
			sizePin(h, p, b.W, b.H)
		} else {
			alert("剪贴板没有可替换的内容。")
		}
	case 32:
		editPin(h, p)
	case 49, 50, 51, 52:
		transformPin(h, p, int(w)-48)
	case 53:
		if p.GrayOriginal != nil {
			p.B.free()
			p.B = p.GrayOriginal
			p.GrayOriginal = nil
		} else {
			p.GrayOriginal = p.B.clone()
			if p.GrayOriginal == nil {
				return true
			}
			call(gdiFlush)
			for j := 0; j < len(p.B.Data); j += 4 {
				v := byte((29*uint32(p.B.Data[j]) + 150*uint32(p.B.Data[j+1]) + 77*uint32(p.B.Data[j+2])) >> 8)
				p.B.Data[j], p.B.Data[j+1], p.B.Data[j+2] = v, v, v
			}
		}
		call(invalidate, h, 0, 0)
	case 54:
		for _, b := range []*Bitmap{p.B, p.GrayOriginal} {
			if b == nil {
				continue
			}
			call(gdiFlush)
			for j := 0; j < len(b.Data); j += 4 {
				b.Data[j] = 255 - b.Data[j]
				b.Data[j+1] = 255 - b.Data[j+1]
				b.Data[j+2] = 255 - b.Data[j+2]
			}
		}
		call(invalidate, h, 0, 0)
	case 107, 109, 187, 189:
		up := w == 107 || w == 187
		if ctrl {
			d := -15
			if up {
				d = 15
			}
			p.Alpha = clamp(p.Alpha+d, 30, 255)
			call(setLayered, h, 0, i(p.Alpha), 2)
		} else {
			scale := 85
			if up {
				scale = 115
			}
			sizePin(h, p, max(1, p.W*scale/100), max(1, p.H*scale/100))
		}
	case 67:
		if ctrl {
			clipboard(p.B)
		} else {
			return false
		}
	case 83:
		if !ctrl {
			return false
		}
		if shift {
			quickSave(p.B)
		} else {
			savePNG(p.B)
		}
	case 84:
		if !ctrl {
			return false
		}
		clickThrough(h, p, !p.Through)
	case 72:
		if shift {
			thumbPin(h, p)
		} else {
			p.Hidden = true
			call(showWindow, h, 0)
		}
	default:
		return false
	}
	return true
}

type PinRecord struct {
	File                     string
	X, Y, W, H, Alpha, Group int
	Hidden                   bool
}

var pinRestoreWarning string

func backupPins() error {
	d := filepath.Join(dataDir(), "pins")
	tmp := d + ".tmp"
	old := d + ".old"
	// Recover interrupted previous replacement before touching the backup.
	if _, e := os.Stat(d); os.IsNotExist(e) {
		if _, e = os.Stat(old); e == nil {
			if e = os.Rename(old, d); e != nil {
				return e
			}
		}
	}
	if e := os.RemoveAll(tmp); e != nil {
		return e
	}
	if e := os.MkdirAll(tmp, 0700); e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	records := []PinRecord{}
	for h, p := range pins {
		var r Rect
		if call(getWindowRect, h, uintptr(unsafe.Pointer(&r))) == 0 {
			return fmt.Errorf("无法读取贴图位置")
		}
		name := fmt.Sprintf("%03d.png", len(records))
		if e := writeImage(filepath.Join(tmp, name), p.B); e != nil {
			return fmt.Errorf("备份失败：%w", e)
		}
		x, y := pinInner(int(r.L), int(r.T))
		records = append(records, PinRecord{name, x, y, p.W, p.H, p.Alpha, p.Group, p.Hidden})
	}
	b, e := json.Marshal(records)
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(tmp, "index.json"), b, 0600); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(tmp, "group.json"), []byte(fmt.Sprintf("%d", currentGroup)), 0600); e != nil {
		return e
	}
	if e = os.RemoveAll(old); e != nil {
		return e
	}
	if e = os.Rename(d, old); e != nil && !os.IsNotExist(e) {
		return e
	}
	if e = os.Rename(tmp, d); e != nil {
		if re := os.Rename(old, d); re != nil && !os.IsNotExist(re) {
			return fmt.Errorf("备份失败：%v；恢复原备份失败：%v", e, re)
		}
		return e
	}
	_ = os.RemoveAll(old)
	pinRestoreWarning = ""
	return nil
}
func restorePins() error {
	d := filepath.Join(dataDir(), "pins")
	if _, e := os.Stat(d); os.IsNotExist(e) {
		if _, e = os.Stat(d + ".old"); e == nil {
			d += ".old"
		}
	}
	b, e := os.ReadFile(filepath.Join(d, "index.json"))
	if e != nil {
		return fmt.Errorf("无法读取贴图备份：%w", e)
	}
	var records []PinRecord
	if e = json.Unmarshal(b, &records); e != nil {
		return fmt.Errorf("贴图备份损坏：%w", e)
	}
	if len(records) == 0 {
		pinRestoreWarning = ""
		return nil
	}
	restored := 0
	for _, r := range records {
		if filepath.Base(r.File) != r.File || r.W < 1 || r.H < 1 {
			continue
		}
		im := readImage(filepath.Join(d, r.File))
		if im == nil {
			continue
		}
		h := newPin(im, r.X, r.Y)
		if p := pins[h]; p != nil {
			p.Group = clamp(r.Group, 1, 5)
			p.Alpha = clamp(r.Alpha, 25, 255)
			p.Hidden = r.Hidden
			sizePin(h, p, r.W, r.H)
			call(setLayered, h, 0, i(p.Alpha), 2)
			restored++
		}
	}
	group := currentGroup
	if b, e := os.ReadFile(filepath.Join(d, "group.json")); e == nil {
		var n int
		if json.Unmarshal(b, &n) == nil && n >= 1 && n <= 5 {
			group = n
		}
	}
	setGroup(group)
	if restored != len(records) {
		return fmt.Errorf("已恢复 %d/%d 张贴图，部分备份不可读取。", restored, len(records))
	}
	pinRestoreWarning = ""
	return nil
}

func autoRestorePins() {
	d := filepath.Join(dataDir(), "pins")
	_, e := os.Stat(d)
	_, oe := os.Stat(d + ".old")
	if os.IsNotExist(e) && os.IsNotExist(oe) {
		return
	}
	if e := restorePins(); e != nil {
		pinRestoreWarning = e.Error() + "；已暂停自动覆盖备份，请在首选项检查。"
	}
}
func autoBackupPins() error {
	if pinRestoreWarning != "" {
		return nil
	}
	return backupPins()
}

// Three box passes approximate a Gaussian kernel; use a bounded downsample for very large areas.
func blurRegion(dc uintptr, r Rect, radius int) {
	if r.w() < 1 || r.h() < 1 {
		return
	}
	factor := 1
	for int64(r.w()/factor)*int64(r.h()/factor) > 1200000 {
		factor++
	}
	b := newBitmap(max(1, r.w()/factor), max(1, r.h()/factor))
	if b == nil {
		return
	}
	defer b.free()
	call(setStretchMode, b.DC, 4)
	call(stretchBlt, b.DC, 0, 0, i(b.W), i(b.H), dc, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h()), SRCCOPY)
	call(gdiFlush)
	radius = max(1, radius/factor)
	tmp := make([]byte, len(b.Data))
	for pass := 0; pass < 3; pass++ {
		boxPass(b.Data, tmp, b.W, b.H, radius, true)
		boxPass(tmp, b.Data, b.W, b.H, radius, false)
	}
	call(setStretchMode, dc, 4)
	call(stretchBlt, dc, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h()), b.DC, 0, 0, i(b.W), i(b.H), SRCCOPY)
}
func openImageFile() {
	name := make([]uint16, 32768)
	filter := syscall.StringToUTF16("Images|*.png;*.jpg;*.jpeg;*.gif;*.bmp|")
	for j, v := range filter {
		if v == '|' {
			filter[j] = 0
		}
	}
	var pinned runtime.Pinner
	pinned.Pin(&name[0])
	pinned.Pin(&filter[0])
	defer pinned.Unpin()
	of := OFN{Size: uint32(unsafe.Sizeof(OFN{})), Owner: mainH, Filter: uintptr(unsafe.Pointer(&filter[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&name[0])), MaxFile: uint32(len(name)), Title: str("打开图片"), Flags: 0x1000 | 0x800 | 0x80000}
	if call(p(cd, "GetOpenFileNameW"), uintptr(unsafe.Pointer(&of))) != 0 {
		var q Point
		call(getCursorPos, uintptr(unsafe.Pointer(&q)))
		if b := readImage(syscall.UTF16ToString(name)); b != nil {
			newPin(b, int(q.X), int(q.Y))
		} else {
			alert("不支持或无法读取该图片。")
		}
	}
}

func drawBlurIcon(dc uintptr, x, y int, c uintptr) {
	for j := 0; j < 5; j++ {
		for k := 0; k < 5; k++ {
			if (j+k)%2 == 0 {
				fill(dc, rect(x-9+j*4, y-9+k*4, 2, 2), c)
			}
		}
	}
	outline(dc, rect(x-10, y-10, 20, 20), c, 1, false)
}

var windowHandles []uintptr
var childRects = map[uintptr][]Rect{}
var childResult []Rect
var childRoot Rect
var childCallback = syscall.NewCallback(func(h, l uintptr) uintptr {
	if len(childResult) >= 250 {
		return 0
	}
	if call(isVisible, h) == 0 {
		return 1
	}
	var r Rect
	if call(getWindowRect, h, uintptr(unsafe.Pointer(&r))) == 0 {
		return 1
	}
	r.L = int32(clamp(int(r.L)-screenX, int(childRoot.L), int(childRoot.R)))
	r.R = int32(clamp(int(r.R)-screenX, int(childRoot.L), int(childRoot.R)))
	r.T = int32(clamp(int(r.T)-screenY, int(childRoot.T), int(childRoot.B)))
	r.B = int32(clamp(int(r.B)-screenY, int(childRoot.T), int(childRoot.B)))
	if r.w() > 15 && r.h() > 15 {
		childResult = append(childResult, r)
	}
	return 1
})

func detectChild(h uintptr, r Rect, x, y int) Rect {
	children, ok := childRects[h]
	if !ok {
		childResult = nil
		childRoot = r
		call(p(u, "EnumChildWindows"), h, childCallback, 0)
		children = childResult
		childRects[h] = children
	}
	best := r
	for _, c := range children {
		if c.has(x, y) && int64(c.w())*int64(c.h()) < int64(best.w())*int64(best.h()) {
			best = c
		}
	}
	return best
}
func readBMP(path string) *Bitmap {
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	header := make([]byte, 54)
	if _, e = io.ReadFull(f, header); e != nil || string(header[:2]) != "BM" {
		return nil
	}
	u32 := binary.LittleEndian.Uint32
	u16 := binary.LittleEndian.Uint16
	off, sz := int64(u32(header[10:])), u32(header[14:])
	w, h := int(int32(u32(header[18:]))), int(int32(u32(header[22:])))
	bits := int(u16(header[28:]))
	if sz < 40 || off < 14+int64(sz) || w < 1 || h == 0 || h == -2147483648 || u16(header[26:]) != 1 || u32(header[30:]) != 0 || (bits != 24 && bits != 32) {
		return nil
	}
	top := h < 0
	if top {
		h = -h
	}
	if int64(w)*int64(h) > 25000000 {
		return nil
	}
	stride := (w*bits + 31) / 32 * 4
	stat, e := f.Stat()
	if e != nil || off+int64(stride)*int64(h) > stat.Size() {
		return nil
	}
	if _, e = f.Seek(off, 0); e != nil {
		return nil
	}
	b := newBitmap(w, h)
	if b == nil {
		return nil
	}
	row := make([]byte, stride)
	for y := 0; y < h; y++ {
		if _, e = io.ReadFull(f, row); e != nil {
			b.free()
			return nil
		}
		dy := h - 1 - y
		if top {
			dy = y
		}
		for x := 0; x < w; x++ {
			a := x * bits / 8
			d := (dy*w + x) * 4
			copy(b.Data[d:d+3], row[a:a+3])
		}
	}
	return b
}
