# SnipDesk 36.0 — Windows 启动项兼容修复

基于35.0，不改变截图、贴图、标注、OCR、水印和MP4录屏功能。Windows x64 单 EXE，无需安装。

- 新启用的开机启动采用当前用户启动文件夹（shell:startup）的 SnipDesk.lnk，通过 Windows 原生 Shell Link COM API 写入，验证目标及 --startup 参数。
- 已有 Run 注册表项继续有效；点击「首选项 → 常规 → 修复启动项」会尝试迁移到启动文件夹并清除旧 Run 项。若已有启动项被 Windows 禁用，先提示用户在系统启动设置中启用，不修改 StartupApproved，不创建计划任务、不提权。若文件夹启动项以前被禁用，保留原注册表方式；修复会重写相应注册。
- 关闭开机启动时移除本软件的 Run 项和 SnipDesk.lnk。注册与配置写入失败时尝试恢复旧状态。手动运行新版本时刷新现有单一启动项的目标路径。
- 登录启动诊断记录：%APPDATA%\SnipDesk\startup.log，记录收到启动请求、托盘注册、重复实例、部分初始化失败及注册结果，超过128KiB时轮换（删除旧日志）。托盘注册重试最长约5分钟。
- 使用：退出旧版，将 EXE 放固定位置，运行新版，打开首选项 → 常规 → 修复启动项。确认 Windows 设置 → 应用 → 启动中启用 SnipDesk，注销重新登录。若仍未启动，查看 startup.log。若没有本次登录的启动请求记录，优先排查系统启动设置、策略或启动项路径；若有启动请求但无托盘成功记录，排查程序初始化或 Explorer。托盘成功但图标不可见时查看折叠图标和任务管理器。
- 验证：122项可移植顶层测试通过，图片格式子测试通过；Windows x64 EXE/测试程序交叉编译及静态检查通过。Windows 原生快捷方式回环测试已编译，未实机执行，不能保证实际 Win11 登录已修复。参考 Microsoft 官方启动应用说明 https://support.microsoft.com/zh-cn/windows/experience/startup-boot/configure-startup-applications-in-windows 。
- 构建：build.bat 或 GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o SnipDesk_v36.exe .
- 35.0的录屏参数和使用说明见 README_v35_history.md。
