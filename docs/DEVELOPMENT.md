# 开发指南

## 源码导航

Windows 程序位于 `cmd/snipdesk/`，当前仍为一个 `main` 包。通过文件名前缀区分功能，单包保留 Win32 句柄和内部状态的现有协作方式，避免仅为目录美观引入跨包依赖或行为变更。

| 模块 | 源文件 |
| --- | --- |
| 应用入口、窗口、截图及热键 | `main_windows.go`、`hotkey_registration.go`、`tray_model.go` |
| 截图与标注 | `annotation_windows.go`、`objects_windows.go`、`stroke*`、`text*`、`mosaic*`、`redaction*`、`watermark*`、`color_picker*` |
| 贴图及保存/配置 | `pin_*`、`extra_windows.go`、`safe_output.go` |
| 长截图 | `scroll_*` |
| 录屏、编码、麦克风 | `recorder_*` |
| OCR | `ocr_*` |
| 首选项及开机启动 | `preferences_*`、`pref_theme_*`、`startup_*` |
| 工具栏布局与 UI | `toolbar_model.go`、`ui_*`、`icons.go`、`icon_render.go` |

`*_windows.go` 与 `*_windows_test.go` 仅参与 Windows 构建；不依赖 Win32 的普通 Go 文件和测试可在其他平台运行。`resources_windows_amd64.syso` 为程序内置图标资源，保留在应用包中以便 Go 链接，原始 ICO 位于 `assets/`。

测试与源码放在同一 Go 包内，便于直接验证未导出的函数，不另建无法访问包内逻辑的测试目录。

## 常用命令

在仓库根目录执行，Go 版本 1.23.2 或更新。

```sh
# 本平台测试（非 Windows 平台仅运行可移植测试）
go test ./...
# 测试数据竞争（在支持 -race 的平台使用）
go test -race ./...
# 构建 Windows 64 位程序
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o SnipDesk_v46.exe ./cmd/snipdesk
# 非 Windows 环境编译原生 Windows 测试（不执行）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -o snipdesk.test.exe ./cmd/snipdesk
# Windows 源码静态检查（Win32 直接调用包含有意的 unsafe.Pointer 转换）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -unsafeptr=false ./cmd/snipdesk
```

在 Windows x64 中使用 `build.bat` 生成 EXE。手动验证见 [测试清单](testing/manual-v46.md)。

## 图标资源

通常不需要重新生成图标。`cmd/snipdesk/icons.go` 和 `cmd/snipdesk/ui_icons.go` 已提交到仓库。

如果修改矢量图标，需要安装 Python 的 `Pillow` 和 `CairoSVG`，执行：

```sh
python scripts/generate_icons.py
python scripts/generate_ui_icons.py
```

脚本按自身位置定位源码输出目录，与当前工作目录无关。生成结果需要与既有测试一起验证。

## 历史记录

- [版本说明](changelog/README.md)：保留各次历史更新。
- [测试记录](testing/README.md)：保留 v46 以及历史验证记录；历史报告描述的是当时版本与目录，不代表当前新测试结果。
- [首次公开版本 v46.0](https://github.com/zwlyn/SnipDesk/tree/v46.0)：保留原始发布时的源码布局。
