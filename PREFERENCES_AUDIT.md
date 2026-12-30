# 首选项功能核查（31.0）

按 30.0 源码的控件 ID → readPage → commitPrefs / persistSettings → 功能调用点进行追踪。下表是源码审查，不是 Windows 实机验收。

| 页面 | 设置或操作 | 运行时路径及本次处理 |
|---|---|---|
| 常规 | 开机启动 | HKCU Run，路径校验、缺失键创建、写后读回、旧版路径迁移、禁用状态提示；真实登录待测 |
| 常规 | 托盘单击截图 | mainProc WM_TRAY / settings.TrayClick，已有绑定 |
| 常规 | 打开配置目录 | ShellExecuteW 增加错误反馈 |
| 常规 | 打开图片、截图历史、延迟截图 | openImageFile、historyMenu、WM_TIMER，已有调用 |
| 截图 | 自动识别窗口、传统控件 | collectWindows、detectElements，已有绑定；控件识别依赖窗口自动识别开启 |
| 截图 | 自动取色、RGB、操作提示 | captureLensVisible、pickerRGB、drawLens，修复控件与底部按钮重叠；应用设置后同步运行时属性 |
| 截图 | 截图历史 | addShot / clearShots，关闭后清理内存历史（最近截图仍用于贴图） |
| 截图 | 工具栏缩放 | ui_windows.go，已有绑定 |
| 截图 | 默认线宽、字号 | loadSettings、commitPrefs，应用时同步属性 |
| 截图 | 延迟时间、遮罩不透明度 | WM_TIMER、captureStart，已有绑定 |
| 贴图 | 新贴图不透明度 | newPin / SetLayeredWindowAttributes，已有绑定 |
| 贴图 | 自动备份、启动恢复 | 启动与正常退出、WM_ENDSESSION；失败保护原备份，保留当前分组 |
| 贴图 | 手动备份、恢复 | 返回成功/失败与部分恢复信息，目录替换失败回滚；恢复时原图尺寸/位置等依旧按现有逻辑 |
| 贴图 | 分组、解除穿透、关闭贴图 | groupMenuFor、clickThrough、DestroyWindow，已有绑定 |
| 控制 | 七项全局快捷键 | RegisterHotKey、reconcileHotkeys；保留冲突回滚和重试，真实注册待测 |
| 输出 | 自动保存、快速保存 | rememberResult、autoSave、quickSave；快速保存不再触发重复自动保存 |
| 输出 | 保存目录 | 修改保存路径或启用自动保存时试写临时文件，失败不提交；打开目录反馈错误 |
| 输出 | PNG/JPEG/BMP | writeConfiguredImage；手动保存对话框默认格式同步设置 |
| 关于 | 版本、帮助 | 统一 31.0 |
| 共通 | 确定、应用、取消、恢复默认 | 草稿与配置事务保留，启动项失败恢复旧值，配置文件替换持久化；Windows 配置覆盖测试仅编译 |

实机建议：先关闭旧版，将 EXE 放到固定目录，启动后勾选开机启动并应用，确认 Windows 启动应用为启用，注销再登录检查托盘和 F1；之后检查快捷键、切页、关闭重开程序后的配置、输出目录三种格式、贴图备份恢复。系统策略或软件防护可能阻止登录启动；本版不会绕过它们。
