# SnipDesk

轻量便携的 Windows 原生截图、贴图、长截图和录屏工具。使用 Go 和 Win32 API 实现，应用本身无需安装额外运行库。

## 下载

在 [Releases](https://github.com/zwlyn/SnipDesk/releases) 下载最新版 Windows x64 可执行文件（EXE），或下载便携 ZIP 并解压运行。更新前请先退出旧版。发布包未进行代码签名，Windows 可能提示未知发布者；请核对 Release 附带的 SHA-256 校验值。

## 主要功能

- 区域截图、复制、保存、贴图及贴图二次编辑。
- 矩形、椭圆、箭头、画笔、荧光笔、马赛克、模糊、文字、水印等标注工具。
- 手动上下滚动长截图，支持反向滚动、重叠匹配和原截图界面内编辑。
- MP4 屏幕录制（H.264/AAC），支持麦克风开关、暂停、录制时标注和分段写入；代码设定最长 24 小时，尚无连续 24 小时实机验证记录。
- Windows OCR、取色、快捷键配置及开机启动设置。
- v46 起，截图工具栏固定于选区右下角，外部空间不足时优先放在选区内部。

## 快速上手

1. 运行 `SnipDesk_v46.exe`，应用驻留系统托盘。
2. 按 `F1` 截图，拖动选择范围；`Enter` 复制，`Ctrl+S` 保存，`Esc` 退出截图。
3. 按 `F3` 将剪贴板内容贴在屏幕上。
4. 选定截图区域后可通过对应工具按钮进行标注、长截图或录屏；快捷键可在首选项中修改。

## 从源码构建

适用于 Windows 10/11 x64。安装 Go 官方工具链，在源码目录执行 `build.bat`，生成 `SnipDesk_v46.exe`。源代码沿用 v46 的无 Go 模块构建方式和内置资源文件；无需下载第三方 Go 依赖。图标已经生成，普通构建无需运行 Python 脚本。

## 测试与限制

- v46 原始发布记录：160 项可移植顶层测试、11 项子测试通过，覆盖 14,400 种工具栏位置组合；Windows x64 交叉构建及原生测试程序编译成功。
- 原始测试记录未包含 Windows 实机 GUI 测试。请参阅 [手动回归清单](MANUAL_TEST_v46.md) 和 [测试记录](TEST_RESULTS_v46.txt)。

## v46 详细更新说明（English）

### SnipDesk 46.0 — bottom-right toolbar anchoring

Portable Windows x64 application. No new runtime dependency. Existing settings retained.

## Toolbar placement (46.0)
- Always anchor the main annotation strip at the selection's bottom-right edge. Prefer outside below when the reserved toolbar and option-row footprint fits. Otherwise move the main row inside the bottom edge, with the options above it. Never move it to the selection's top edge.
- The main strip stays fixed when switching annotation tools. Very narrow/short selections may require the toolbar to extend beyond the selection to stay accessible on-screen.
- Normal capture, inline long-image review, pin editing and recording annotation share this geometry. The separate recording control strip retains its independent placement.
- Screenshot exports are composed from the source bitmap and annotations, not the UI layer. No change to recording formats or startup behavior.

## Scrolling capture
- F1 → select the scrolling content → click the scrolling icon.
- Manual wheel scrolling works in either direction, including repeated reversals; automatic scrolling and synthetic wheel input have been removed. Control strip aligns to the right edge, prefers outside the selection, and has compact fallback layouts. The preview is shown when space permits.
- Samples changed viewports at a requested 50 ms timer interval, without waiting for two identical frames. Verified overlap moves the anchor, prepends or appends only new rows, and does not duplicate rows when traversing previously captured content; short, unique overlaps can be accepted with stricter evidence. Temporary nonmatches are retried without moving the last successful anchor. A jump back to known content can re-anchor only after unique document-wide row matching and full-body verification. Acquisition undo and its snapshot buffers were removed; the strip has only Done and Cancel. Done waits for a brief stable viewport and checks the last frame; unresolved gaps still require explicit confirmation to keep a partial result.
- Done returns to the original screenshot HWND and selection, without a separate result editor or an extra Edit step. Scroll the long image in place with the wheel in move mode, Shift+wheel when drawing, PgUp/PgDn, Home/End, or click the narrow scroll track. The selection cannot be resized after stitching.
- The original annotation toolbar and undo/redo remain available across viewport changes. Save/copy/pin exports the whole image at native resolution. OCR reads the current viewport; recording and new scrolling capture are disabled while reviewing a stitched image.
- Cancel during acquisition restores the original screenshot. Full-screen acquisition still requires space outside the captured region for the controls, to avoid contaminating the stitch. Existing annotations remain at their original first-viewport document coordinates even when rows are prepended. Done shows the last verified viewport; annotations are not tracked to moving page elements.

## Screen recording
- The normal 20-slot annotation strip remains at the ordinary capture toolbar anchor whenever screen space permits; disabled tools retain their exact slots. Options use the usual side and renderer, without a permanent empty row.
- A separate draggable recorder control window provides microphone, pause, finish, discard, desktop mode, and clear. It is placed outside both the selection and annotation strip where possible. Full-screen recordings may include the controls as previously requested.
- MP4 H.264/AAC, existing 24-hour code limit, segmented recording, microphone AGC and native capture exclusion remain unchanged.
- Save success closes the capture; discard returns to it. No additional runtime dependency.

## Appearance
- Shared native-resolution icons and rounded button surfaces, regular UI font weights, ClearType natural quality for opaque UI, grayscale antialiasing for exported text. Screenshot and recording toolbars retain their original slot order and location. Recorder and preference navigation icons use precomputed vector alpha masters and premultiplied blending. Watermark buttons use the shared style; scroll controls scale with target monitor DPI where space permits.

## Verification
See TEST_RESULTS_v46.txt for actual test output. Windows GUI and native tests have not been executed in this Linux environment.

See MANUAL_TEST_v46.md for interactive regression checklist.
