package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

const ocrTool = 10
const ocrTimer = 83
const ocrScript = `$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null=[Windows.Media.Ocr.OcrEngine,Windows.Foundation,ContentType=WindowsRuntime]
$null=[Windows.Media.Ocr.OcrResult,Windows.Foundation,ContentType=WindowsRuntime]
$null=[Windows.Graphics.Imaging.BitmapDecoder,Windows.Foundation,ContentType=WindowsRuntime]
$null=[Windows.Graphics.Imaging.SoftwareBitmap,Windows.Foundation,ContentType=WindowsRuntime]
$null=[Windows.Graphics.Imaging.BitmapPixelFormat,Windows.Foundation,ContentType=WindowsRuntime]
$null=[Windows.Graphics.Imaging.BitmapAlphaMode,Windows.Foundation,ContentType=WindowsRuntime]
$await=[System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {$_.Name -eq 'GetAwaiter' -and $_.IsGenericMethodDefinition -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`1" + `'} | Select-Object -First 1
function Wait-Ocr($op,[Type]$type) { $await.MakeGenericMethod($type).Invoke($null,@($op)).GetResult() }
$engine=[Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages()
if ($env:SNIPDESK_OCR_LANG -ne 'auto') {
  $lang=[Windows.Media.Ocr.OcrEngine]::AvailableRecognizerLanguages | Where-Object {$_.LanguageTag -like ($env:SNIPDESK_OCR_LANG+'*')} | Select-Object -First 1
  if ($null -eq $lang) {throw 'OCR_LANGUAGE_MISSING'}
  $engine=[Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage($lang)
}
if ($null -eq $engine) {throw 'OCR_LANGUAGE_MISSING'}
while ($null -ne ($inputLine=[Console]::ReadLine())) {
 $memory=$null; $stream=$null; $bitmap=$null
 try {
  $raw=[Convert]::FromBase64String($inputLine)
  $memory=[System.IO.MemoryStream]::new($raw)
  $stream=[System.IO.WindowsRuntimeStreamExtensions]::AsRandomAccessStream($memory)
  $decoder=Wait-Ocr ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($stream)) ([Windows.Graphics.Imaging.BitmapDecoder])
  if ($decoder.PixelWidth -gt [Windows.Media.Ocr.OcrEngine]::MaxImageDimension -or $decoder.PixelHeight -gt [Windows.Media.Ocr.OcrEngine]::MaxImageDimension) {throw 'OCR_IMAGE_TOO_LARGE'}
  $bitmap=Wait-Ocr ($decoder.GetSoftwareBitmapAsync([Windows.Graphics.Imaging.BitmapPixelFormat]::Bgra8,[Windows.Graphics.Imaging.BitmapAlphaMode]::Ignore)) ([Windows.Graphics.Imaging.SoftwareBitmap])
  $result=Wait-Ocr ($engine.RecognizeAsync($bitmap)) ([Windows.Media.Ocr.OcrResult])
  $words=[System.Collections.Generic.List[object]]::new(); $lineNo=0
  foreach($line in $result.Lines) {foreach($word in $line.Words) {$r=$word.BoundingRect; $words.Add(@{Text=$word.Text;X=$r.X;Y=$r.Y;W=$r.Width;H=$r.Height;Line=$lineNo})};$lineNo++}
  $json=ConvertTo-Json -InputObject @($words.ToArray()) -Compress -Depth 4
  [Console]::WriteLine([Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($json)))
 } catch { [Console]::WriteLine('ERR') }
 finally {if($null -ne $bitmap){$bitmap.Dispose()};if($null -ne $stream){$stream.Dispose()};if($null -ne $memory){$memory.Dispose()}}
}

`

type ocrReply struct {
	words     []ocrWord
	err       error
	sx, sy    float64
	partial   bool
	uncovered int
}

var ocrResults chan ocrReply
var ocrCancel context.CancelFunc
var ocrWords []ocrWord
var ocrBoxes []ocrBox
var ocrSelected []bool
var ocrArea Rect
var ocrDrag bool
var ocrStartX, ocrStartY int
var ocrMarquee Rect
var ocrStatus string
var ocrLanguage = 0
var ocrLangCodes = []string{"auto", "zh", "en"}
var ocrLangLabels = []string{"自动", "中文", "英文"}

func encodedPS(s string) string {
	u := utf16.Encode([]rune(s))
	b := make([]byte, len(u)*2)
	for j, v := range u {
		b[j*2] = byte(v)
		b[j*2+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
func runOCR(ctx context.Context, im *image.NRGBA, lang string) (r ocrReply) {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	r.sx, r.sy = 1, 1
	tiles := ocrPasses(w, h)
	if len(tiles) == 0 {
		r.err = fmt.Errorf("截图区域为空")
		return
	}
	sys := os.Getenv("SystemRoot")
	if sys == "" {
		sys = `C:\Windows`
	}
	cmd := exec.CommandContext(ctx, filepath.Join(sys, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedPS(ocrScript))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = append(os.Environ(), "SNIPDESK_OCR_LANG="+lang)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		r.err = err
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		r.err = err
		return
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err = cmd.Start(); err != nil {
		stdin.Close()
		r.err = err
		return
	}
	reader := bufio.NewReader(stdout)
	successes, attempts := 0, 0
	var fatal error
	recognize := func(src *image.NRGBA) []ocrWord {
		if fatal != nil || ctx.Err() != nil {
			return nil
		}
		attempts++
		var b bytes.Buffer
		enc := base64.NewEncoder(base64.StdEncoding, &b)
		encoder := png.Encoder{CompressionLevel: png.BestSpeed}
		err := encoder.Encode(enc, src)
		closeErr := enc.Close()
		if err != nil || closeErr != nil {
			return nil
		}
		b.WriteByte('\n')
		if _, err = stdin.Write(b.Bytes()); err != nil {
			fatal = err
			return nil
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			fatal = err
			return nil
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(line))
		if err != nil {
			return nil
		}
		var words []ocrWord
		if json.Unmarshal(decoded, &words) != nil {
			return nil
		}
		successes++
		return words
	}
	runTile := func(src *image.NRGBA, tile ocrTile) []ocrWord {
		if fatal != nil || ctx.Err() != nil {
			return nil
		}
		return ocrMapTile(recognize(ocrTileImage(src, tile)), tile, w, h)
	}
	normalized := ocrContrast(im)
	byScale := make(map[int][]ocrWord)
	for _, tile := range tiles {
		if tile.Scale == 1 {
			byScale[1] = append(byScale[1], runTile(im, tile)...)
		}
	}
	regions := ocrLayoutRegions(im)
	missing := ocrUncoveredRegions(im, regions, byScale[1], len(regions))
	var regionWords []ocrWord
	for _, page := range ocrRegionPages(missing, 3000) {
		if fatal != nil || ctx.Err() != nil {
			break
		}
		regionWords = append(regionWords, ocrMapRegionPage(recognize(ocrRegionPageImage(im, page)), page)...)
	}
	for _, tile := range tiles {
		if tile.Scale == 1 {
			continue
		}
		src := im
		if tile.Scale == 2 {
			src = normalized
		}
		byScale[tile.Scale] = append(byScale[tile.Scale], runTile(src, tile)...)
	}
	r.words = ocrMergeRecovery(ocrMergeScales(byScale), regionWords)
	if successes > 0 && fatal == nil && ctx.Err() == nil {
		remaining := ocrUncoveredRegions(im, regions, r.words, len(regions))
		for _, box := range remaining {
			if fatal != nil || ctx.Err() != nil {
				break
			}
			for _, page := range ocrRegionPages([]image.Rectangle{box}, 3000) {
				r.words = ocrMergeRecovery(r.words, ocrMapRegionPage(recognize(ocrRegionPageImage(im, page)), page))
			}
		}
		r.uncovered = len(ocrUncoveredRegions(im, regions, r.words, len(regions)))
	}
	stdin.Close()
	// Drain any trailing stdout before Wait; the helper writes only one line per request.
	if fatal == nil {
		for {
			if _, err = reader.ReadString('\n'); err != nil {
				break
			}
		}
	}
	e := cmd.Wait()
	if successes == 0 {
		switch {
		case strings.Contains(stderr.String(), "OCR_LANGUAGE_MISSING"):
			r.err = fmt.Errorf("未安装相应 OCR 语言，请在 Windows 语言设置中添加文字识别语言包")
		case ctx.Err() != nil:
			r.err = fmt.Errorf("识别超时或已取消")
		default:
			r.err = fmt.Errorf("Windows 本地 OCR 不可用，请检查系统语言包和 PowerShell 策略")
		}
		return
	}
	r.partial = e != nil || fatal != nil || ctx.Err() != nil || successes < attempts

	return
}
func stopOCR() {
	if ocrCancel != nil {
		ocrCancel()
		ocrCancel = nil
	}
	if overlay != 0 {
		call(killTimer, overlay, ocrTimer)
	}
	ocrResults = nil
	ocrWords = nil
	ocrBoxes = nil
	ocrSelected = nil
	ocrDrag = false
	ocrMarquee = Rect{}
	ocrStatus = ""
}
func startOCR() {
	stopOCR()
	if !valid() {
		return
	}
	b := cropWithWatermark(false)
	if b == nil {
		ocrStatus = "无法读取截图"
		return
	}
	im := bitmapImage(b)
	b.free()
	ocrArea = sel
	ocrStatus = "高精度识别中…"
	ch := make(chan ocrReply, 1)
	ocrResults = ch
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	ocrCancel = cancel
	lang := ocrLangCodes[ocrLanguage]
	if call(setTimer, overlay, ocrTimer, 60, 0) == 0 {
		cancel()
		ocrCancel = nil
		ocrResults = nil
		ocrStatus = "无法启动识别状态定时器"
		return
	}
	go func() { defer cancel(); ch <- runOCR(ctx, im, lang) }()
}
func pollOCR() {
	if mode != "ocr" {
		stopOCR()
		return
	}
	if ocrResults == nil {
		call(killTimer, overlay, ocrTimer)
		return
	}
	select {
	case r := <-ocrResults:
		ocrResults = nil
		call(killTimer, overlay, ocrTimer)
		ocrCancel = nil
		if r.err != nil {
			ocrStatus = "识别失败 · 请检查语言包"
			refresh()
			alert(r.err.Error())
			return
		}
		ocrWords = r.words
		ocrBoxes = make([]ocrBox, len(r.words))
		ocrSelected = make([]bool, len(r.words))
		for j, w := range r.words {
			ocrBoxes[j] = wordBox(w, r.sx, r.sy, int(ocrArea.L), int(ocrArea.T))
		}
		if r.partial {
			ocrStatus = "部分结果 · 可缩小选区重试"
		} else if len(r.words) == 0 {
			ocrStatus = "未识别到文字"
		} else {
			if r.uncovered > 0 {
				ocrStatus = fmt.Sprintf("%d 处疑似漏字 · Ctrl+C 复制", r.uncovered)
			} else {
				ocrStatus = "拖选文字 · Ctrl+C 复制"
			}
		}
		refresh()
	default:
	}
}
func ocrSelect(x, y int) {
	x = clamp(x, int(sel.L), int(sel.R)-1)
	y = clamp(y, int(sel.T), int(sel.B)-1)
	r := normalized(ocrStartX, ocrStartY, x, y)
	if r.w() == 0 {
		r.R++
	}
	if r.h() == 0 {
		r.B++
	}
	damage(expanded(ocrMarquee, 2))
	ocrMarquee = r
	damage(expanded(r, 2))
	area := ocrBox{int(r.L), int(r.T), int(r.R), int(r.B)}
	n := 0
	for j, b := range ocrBoxes {
		next := b.overlaps(area)
		if next != ocrSelected[j] {
			damage(expanded(rect(b.X1, b.Y1, b.X2-b.X1, b.Y2-b.Y1), 3))
		}
		ocrSelected[j] = next
		if ocrSelected[j] {
			n++
		}
	}
	ocrStatus = fmt.Sprintf("已选择 %d 个文字块", n)
}
func ocrCopy() {
	if ocrResults != nil {
		return
	}
	s := ocrSelectedText(ocrWords, ocrSelected)
	if s == "" {
		ocrStatus = "请先框选文字，或 Ctrl+A 全选"
	} else if copyText(s) {
		ocrStatus = "已复制文字，可继续选择"
	} else {
		ocrStatus = "剪贴板正忙，请重试"
	}
	refresh()
}
func ocrAll() {
	if ocrResults != nil {
		return
	}
	for j := range ocrSelected {
		ocrSelected[j] = true
	}
	ocrStatus = fmt.Sprintf("已选择全部 %d 个文字块", len(ocrSelected))
	refresh()
}
func drawOCR(dc uintptr) {
	if mode != "ocr" || ocrArea != sel {
		return
	}
	call(saveDC, dc)
	defer call(restoreDC, dc, i(-1))
	call(clipRect, dc, i(int(sel.L)), i(int(sel.T)), i(int(sel.R)), i(int(sel.B)))
	var tint *Bitmap
	for _, selected := range ocrSelected {
		if selected {
			tint = newBitmap(1, 1)
			if tint != nil {
				fill(tint.DC, rect(0, 0, 1, 1), color(35, 135, 235))
				defer tint.free()
			}
			break
		}
	}
	for j, b := range ocrBoxes {
		r := rect(b.X1, b.Y1, b.X2-b.X1, b.Y2-b.Y1)
		if ocrSelected[j] {
			if tint != nil && r.w() > 0 && r.h() > 0 {
				call(alphaBlend, dc, i(int(r.L)), i(int(r.T)), i(r.w()), i(r.h()), tint.DC, 0, 0, 1, 1, uintptr(48)<<16)
			}
			outline(dc, expanded(r, 1), color(35, 135, 235), 2, false)
		} else {
			outline(dc, r, color(134, 184, 228), 1, false)
		}
	}
	if ocrDrag {
		outline(dc, ocrMarquee, cyan, 1, false)
	}
}
func drawOCROptions(dc uintptr, o Rect) {
	optButton(dc, o, 4, 74, ocrLangLabels[ocrLanguage]+" ▾", false)
	optButton(dc, o, 80, 52, "全选", false)
	optButton(dc, o, 136, 52, "复制", true)
	text(dc, uiRect(int(o.L), int(o.T), 194, 0, 252, 32), ocrStatus, prefInk, uiFont(), 4|32|0x8000)
}
func ocrOptionClick(x int) {
	off := uiLogical(x - int(optionsRect().L))
	switch {
	case off < 80:
		items := make([]string, len(ocrLangLabels))
		for j, v := range ocrLangLabels {
			items[j] = checked(j == ocrLanguage, v)
		}
		n := popup(overlay, items, 1800) - 1800
		if n >= 0 && n < len(items) && n != ocrLanguage {
			ocrLanguage = n
			startOCR()
		}
	case off < 136:
		ocrAll()
	case off < 192:
		ocrCopy()
	}
}
