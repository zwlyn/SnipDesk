# SnipDesk 20.0
Windows 10/11 x64，绿色单文件程序。退出旧版后运行。原有配置兼容。

## 新增
- 截图框选后，无标注工具或对象被选中时，鼠标进入选区自动显示取色放大镜。移出选区或进入工具栏时隐藏；选择标注工具后 Alt 手动唤出，Alt+C 应用颜色。Shift 切换 HEX/RGB，C 复制颜色并结束截图。可在首选项→截图关闭自动放大镜。
- 托盘一级菜单五项：截图、贴图、贴图分组、首选项、退出。延迟截图、打开图片、历史记录移至首选项→常规→其他操作；已有延迟截图快捷键保留。贴图右键菜单保留复制、保存、编辑、隐藏、关闭，图像变换和显示交互分组。
- 截图后点击橡皮擦右侧的识别文字图标，或 Ctrl+O。使用本地 Windows.Media.Ocr 识别当前带标注的选区，显示词块轮廓；单击或拖框选择文字，Ctrl+C/Enter 或复制按钮复制，Ctrl+A 全选，Esc/右键退出 OCR 模式保留截图。OCR 轮廓不进入导出图像。可选自动、中文、英文识别语言；需要相应 Windows OCR 语言包。OCR 通过系统 Windows PowerShell 5.1 与内存流执行，图片和结果不联网、不创建临时图片文件。首次识别存在系统进程启动开销；Windows 策略禁止 PowerShell 或缺少 OCR 语言包时无法识别。超大图片缩至最大边 4096 px，识别框映射回原坐标。按词块选择，不是任意字符级选择，不保证复杂表格/旋转文本布局保真。退出或切换工具会取消识别。

## 验证
56 项可移植测试，Windows x64 GUI 及测试程序编译，go vet -unsafeptr=false。没有 Windows 实机环境，实际 OCR/剪贴板/交互未运行。Windows OCR 冒烟测试可在装有英文 OCR 语言包的 Windows 上设置 SNIPDESK_TEST_OCR=1 后运行 `go test -run TestWindowsOCRSmoke`（GO111MODULE=off）。

参考 Microsoft Windows.Media.Ocr API 和 WindowsRuntimeStreamExtensions.AsRandomAccessStream 官方文档。build.bat 重建。
