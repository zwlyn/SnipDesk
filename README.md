# SnipDesk

轻量便携的 Windows 原生截图、贴图、长截图与录屏工具。采用 Go 和 Win32 API 实现，应用本身不需要额外运行库。


## 下载与使用

适用于 Windows 10/11 x64，无需安装。更新前请先退出旧版。

- [最新版本 Releases](https://github.com/zwlyn/SnipDesk/releases/latest)
- [下载 v46.0 EXE](https://github.com/zwlyn/SnipDesk/releases/download/v46.0/SnipDesk_v46.exe)
- [下载 v46.0 便携 ZIP](https://github.com/zwlyn/SnipDesk/releases/download/v46.0/SnipDesk_46_portable.zip)

当前发布的 EXE 未签名；可使用 Release 中的 SHA-256 校验文件核对下载完整性。

| 快捷键 | 功能 |
| --- | --- |
| `F1` | 截图 |
| `F3` | 将剪贴板内容贴在屏幕上 |
| `Enter` | 复制截图 |
| `Ctrl+S` | 保存截图 |
| `Esc` | 退出截图 |

快捷键可在首选项中修改。选定截图区域后，工具栏直接提供标注、长截图和录屏操作。

## 主要功能

- **截图与贴图**：区域截图、贴图二次编辑、取色、OCR、文字、水印、马赛克及其他标注工具。
- **长截图**：手动上下滚动，重叠拼接，完成后直接返回原截图编辑界面。
- **录屏**：MP4（H.264/AAC）、麦克风开关、暂停、录制时标注及逐小时分段；代码设置最长 24 小时，尚未连续实机验证。
- **界面**：工具栏固定在选区右下角，外部空间不足时优先显示在选区内部。

## 从源码构建

需要 Go 1.23.2 或更新版本，无第三方 Go 依赖。

Windows 下在仓库根目录双击 `build.bat`，或在终端执行：

```bat
build.bat
```

生成 `SnipDesk_v46.exe`。在 Linux/macOS 中交叉构建 Windows x64 版本：

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o SnipDesk_v46.exe ./cmd/snipdesk
```

运行当前平台可用的测试：

```sh
go test ./...
```

在非 Windows 系统中，此命令仅运行可移植测试；Windows 界面及系统接口仍需实机验证。详细测试方式见[开发指南](docs/DEVELOPMENT.md)。

## 项目结构

```text
SnipDesk/
├── cmd/snipdesk/    Go 应用源码、同包测试与嵌入式 Windows 资源
├── assets/          图标和历史界面素材
├── scripts/         可选的图标资源生成脚本
├── docs/            开发、版本更新与测试文档
├── build.bat        Windows 一键构建
└── go.mod           Go 模块定义
```

- [开发指南与源码导航](docs/DEVELOPMENT.md)
- [版本历史](docs/changelog/README.md)（[v46 更新说明](docs/changelog/v46.md)）
- [测试记录与手动验证](docs/testing/README.md)
