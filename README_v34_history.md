# SnipDesk 34.0 — MP4 长时间录屏

Windows x64 单 EXE。基于 33.0；保留截图、贴图、标注、OCR、水印、首选项、麦克风按钮与可见录屏控制条。

## 操作
F1 → 框选 → 工具栏录屏图标，直接录制。麦克风默认关闭，点击控制条麦克风按钮开启或关闭；暂停时不采集声音。停止并保存：成功后关闭原截图，返回托盘；取消保存对话框保留录制供重试；确认丢弃则回到原截图。托盘独立录屏仍可用。

## 录制格式
- MP4，Windows Media Foundation H.264 + AAC LC；无声录屏也输出 MP4（静音音轨），无需 FFmpeg。
- 默认 10 FPS；分辨率按选区比例限制到 1920×1080（偶数像素，最小16×16）。画面目标码率 0.35–3 Mbps，AAC 96 kbps、48 kHz 单声道（原16 kHz采样转换）。
- 最长 24 小时有效录制时间，暂停不计入。移除旧的3分钟/200MB限制。每约1小时关闭并新建独立MP4。短录制保存成单MP4，长录制保存为用户选定文件名同名的文件夹（part_001.mp4等）。不自动合并24小时长片。
- 录制期间编码直接落盘，应用音频缓存固定为16秒；操作系统编码器内部缓冲仍由系统管理。系统支持时请求保持屏幕和系统唤醒，结束解除。
- 临时片段存放在首选项截图保存目录的 SnipDesk-recording-* 子目录；结束时优先同磁盘移动，跨盘时复制。跨盘大文件保存可能较慢。磁盘空间检测可用时，剩余空间低于512MiB自动停止并尽量封存已有片段。异常退出可在临时目录寻找已封存片段；未完成片段可能不可播放。不要将保存路径指向临时录制目录本身。
- 保留实时桌面、鼠标与标注合成，麦克风关闭区间静音。不录制系统扬声器声音。默认输出不再提供GIF/AVI格式选项；旧编码算法及相关测试仅留在源码中。

## 验证
113个可移植顶层测试通过、1个样本依赖测试跳过；并发竞争检测通过；Windows x64 EXE及Windows测试程序交叉编译通过；go vet -unsafeptr=false通过。无Windows运行环境，尚未执行原生 Media Foundation 编码、麦克风采集、真实桌面交互、手机播放和24小时耐久测试。原生编码测试：Windows上用 Go 执行 `set SNIPDESK_TEST_MP4=1` 后 `go test -run TestWindowsNativeMP4 -v`（GO111MODULE=off）。真实录屏测试须 `SNIPDESK_TEST_RECORDING=1`，麦克风实测须 `SNIPDESK_TEST_MIC=1`。Windows N等缺少系统媒体组件时，需要系统提供的媒体功能包；否则会提示编码初始化失败。

## 构建
运行 build.bat，或 GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o SnipDesk_v34.exe .
