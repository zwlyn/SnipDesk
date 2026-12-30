package main

import "unsafe"

func pinContextMenu(h uintptr) int {
	m := call(createMenu)
	if m == 0 {
		return 0
	}
	defer call(destroyMenu, m)
	menuItem(m, 200, "复制图片")
	menuItem(m, 201, "保存图片…")
	menuItem(m, 204, "显示工具条 (Space)")
	call(appendMenu, m, 0x800, 0, 0)
	sub := func(title string, items []trayEntry) {
		sm := call(createMenu)
		if sm == 0 {
			return
		}
		for _, v := range items {
			if v.ID == 0 {
				call(appendMenu, sm, 0x800, 0, 0)
			} else {
				menuItem(sm, v.ID, v.Label)
			}
		}
		if call(appendMenu, m, 0x10, sm, str(title)) == 0 {
			call(destroyMenu, sm)
		}
	}
	sub("图像变换", []trayEntry{{202, "恢复原始尺寸"}, {0, ""}, {205, "顺时针旋转"}, {206, "逆时针旋转"}, {207, "水平镜像"}, {208, "垂直镜像"}})
	sub("显示与交互", []trayEntry{{203, "恢复不透明"}, {209, "切换缩略图"}, {210, "鼠标穿透"}, {211, "取色放大镜 (Alt)"}, {212, "移动到分组"}})
	call(appendMenu, m, 0x800, 0, 0)
	menuItem(m, 213, "隐藏贴图")
	menuItem(m, 214, "关闭贴图")
	var q Point
	call(getCursorPos, uintptr(unsafe.Pointer(&q)))
	call(setForeground, h)
	r := call(trackMenu, m, 0x102, i(int(q.X)), i(int(q.Y)), 0, h, 0)
	call(postMessage, h, 0, 0, 0)
	return int(r)
}
