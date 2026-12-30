# SnipDesk 38.0 — 启动权限诊断

- 现有 HKCU Run 键使用 RegOpenKeyEx(KEY_SET_VALUE)，只有不存在才调用 RegCreateKeyEx。错误注明打开、创建、写入或删除阶段。
- 常规页新增启动诊断按钮，输出 startup-diagnostic.txt。探测只打开并关闭句柄，不写启动文件、不写注册表、不改变 ACL 或安全策略。权限探测成功也不能证明实际写入不会被终端防护拦截。
- 不再因启动项状态异常而在无设置变更时自动重试注册；显式修复或切换开关才触发注册。
- 保持原有单文件 EXE、启动文件夹与 Run 的正常注册机制。没有加入绕过安全策略的其他自启动路径。
- 构建：build.bat；Windows x64 交叉编译、测试程序编译、go vet -unsafeptr=false 通过。130 项可移植测试通过，未在 Windows 实机运行。
