package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
)

// Write to a sibling temporary file. A failed encode/copy must never truncate
// an existing screenshot, GIF, or settings file. Rename is attempted only once
// the entire file has been written, synced and closed.
func writeCompleteFile(path string, write func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".snipdesk-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	defer f.Close()
	if err = write(f); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func copyCompleteFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeCompleteFile(dst, func(w io.Writer) error { _, err := io.Copy(w, in); return err })
}

func writeImageFile(path string, im *image.NRGBA, ext string) error {
	if im == nil || im.Bounds().Empty() {
		return fmt.Errorf("没有可保存的图像")
	}
	return writeCompleteFile(path, func(w io.Writer) error {
		switch ext {
		case ".jpg", ".jpeg":
			return jpeg.Encode(w, im, &jpeg.Options{Quality: 95})
		case ".bmp":
			return encodeBMP(w, im)
		case ".png":
			enc := png.Encoder{CompressionLevel: png.BestSpeed}
			return enc.Encode(w, im)
		default:
			return fmt.Errorf("不支持的图像格式：%s", ext)
		}
	})
}
