# 测试与验证

## 当前发布 v46.0

- [Windows 手动回归清单](manual-v46.md)
- [v46 原始测试报告](results-v46.txt)
- [通用手动测试清单](manual-general.md)
- [可移植测试日志](portable-test-result.txt)、[竞态测试日志](portable-race-result.txt)

原始发布报告中的 Windows GUI 只完成交叉编译，并未执行 Windows 实机测试；24 小时连续录制也仍需实机验证。

日常执行命令见 [开发指南](../DEVELOPMENT.md)。

## 仓库结构整理后的验证

使用 Go 1.23.2 重新验证：

- 158 项可移植顶层测试和 11 项子测试通过；2 项可选真实截图样本测试因未提供样本而跳过。
- 可移植测试竞态检查通过。
- Windows x64 GUI EXE、Windows 原生测试程序交叉编译及 `go vet -unsafeptr=false` 均通过。
- 117 个 Go 源文件及嵌入资源内容未发生变化；未执行 Windows 实机 GUI 测试。

## 历史

- [旧版手动测试与日志](archive/)
- [首选项审计与 v32 回归资料](../archive/)
- [AVI 媒体测试样本报告](avi-media-test.json)
