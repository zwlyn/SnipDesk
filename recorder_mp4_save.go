package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Single short recording: normal Save As. Long recording: a folder of numbered
// MP4s. Same-volume move avoids copying gigabytes. Cross-volume copies stage all
// data before committing, so a failure leaves the original recording intact.
func saveMP4Parts(parts []string, sourceDir, path string) (string, error) {
	if rel, e := filepath.Rel(sourceDir, path); e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("请选择录制临时目录以外的位置")
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("没有录制文件")
	}
	if len(parts) == 1 {
		if e := os.Rename(parts[0], path); e == nil {
			return path, nil
		}
		if e := copyCompleteFile(parts[0], path); e != nil {
			return "", e
		}
		return path, nil
	}
	folder := strings.TrimSuffix(path, filepath.Ext(path))
	if _, e := os.Stat(folder); !os.IsNotExist(e) {
		return "", fmt.Errorf("分段文件夹已存在或不可用，请更换文件名：%s", folder)
	}
	if e := os.Rename(sourceDir, folder); e == nil {
		return folder, nil
	}
	stage, e := os.MkdirTemp(filepath.Dir(folder), ".snipdesk-export-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	for i, part := range parts {
		if e = copyCompleteFile(part, filepath.Join(stage, fmt.Sprintf("part_%03d.mp4", i+1))); e != nil {
			return "", e
		}
	}
	if e = os.Rename(stage, folder); e != nil {
		return "", e
	}
	return folder, nil
}
