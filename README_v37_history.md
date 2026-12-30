# SnipDesk 37.0 — Win11 启动项拒绝访问修复

基于 36.0，保留单 EXE 和所有原有截图、贴图、标注、OCR、水印及 MP4 录屏功能。

- 针对用户截图中的 Startup\.snipdesk-*.lnk `Access is denied`，启动文件夹注册失败时，若能确认不存在本软件的快捷方式、当前用户 Run 启动项未被禁用且状态已知，则尝试当前用户注册表 Run。注册结果回读校验。不会提升权限、修改目录 ACL、修改 StartupApproved 或创建计划任务。若两种方式均失败，保留真实错误并提示检查 Windows 策略/权限；不能保证 Windows 登录时实际执行。
- 读取启动文件夹位置不再请求创建目录。失败事务仅回滚实际变化的启动资源，避免无谓的写入。
- 首选项不修改快捷键时不再重新注册；失败回滚只恢复原本成功注册的快捷键，不重新尝试原有冲突。错误提示不显示成功回滚的 `<nil>`。有启动项异常时，其他首选项更改不再自动触发启动修复。
- 修复首选项侧栏版本号滞留 35.0 的显示问题；修复成功提示显示实际启动方式。
- 使用：退出旧版，将 EXE 放固定目录，运行；首选项 → 常规 → 修复启动项。若显示「已注册（注册表）」或「已注册（启动文件夹）」；检查 Windows 设置 → 应用 → 启动启用 SnipDesk，注销重新登录。日志 `%APPDATA%\SnipDesk\startup.log`。若企业安全策略限制启动，应联系管理员，不建议关闭防护或更改权限。
- 验证：130 项可移植顶层测试通过（另有图片格式子测试）；Go 竞争检测、Windows x64 EXE/测试程序交叉编译、静态检查（排除原生 unsafe 指针转换检查）通过。新增 8 个测试覆盖拒绝访问回退、双重失败、避免重复/尊重禁用状态、无关设置隔离、错误文本和快捷键回滚。当前无 Windows 实机，未验证真实注册表/登录及系统策略。
- 构建：build.bat 或 GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o SnipDesk_v37.exe .
- Microsoft 官方说明：https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys
