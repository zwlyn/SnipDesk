# SnipDesk 19.0 — 取色交互修订

参考 Snipaste 官方基础操作、内置快捷键及更新日志：
- https://github.com/Snipaste/feedback/wiki/基础操作
- https://github.com/Snipaste/feedback/wiki/内置快捷键
- https://github.com/Snipaste/feedback/wiki/更新日志

默认 F1 开始截图，移动鼠标，放大镜自动显示，Shift 切换 HEX/RGB，C 在放大镜可见且未拖动时复制颜色并退出截图。F3 将颜色文本贴为颜色卡片。已有自定义全局快捷键不会被重置。Alt 可在选定区域后临时唤出放大镜；选中支持颜色的标注工具后按住 Alt 并按 C，将截图原始像素颜色应用到当前画笔/下一段文字，不写入剪贴板，不退出截图。正在输入文字时不拦截字符。放大镜在框选和调整选区边界时自动显示；WASD 微调光标。贴图激活后 Alt 唤出放大镜，Shift 切换格式，C 复制颜色，WASD 微调鼠标位置。采样的是贴图原图对应像素，而非桌面透明混合色。

放大镜增加中心辅助线和坐标，首选项→截图支持默认 RGB 格式和操作提示开关；Shift 仅更改本次运行的格式，不在按键时写配置文件。复用贴图放大镜的离屏缓冲，减少重复创建。未对原版程序进行实机对比，当前没有 Windows/Wine 环境；界面为独立实现，非像素级一致。未实现专业版 HSV 等格式。

53 项可移植测试通过（portable-test-result.txt），Windows x64 GUI、Windows 测试程序编译成功，go vet -unsafeptr=false 通过。Windows 测试仅编译未执行，未签名。运行前退出旧版，build.bat 可重建。
