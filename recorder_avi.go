package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"io"
	"os"
	"time"
)

// The recorder produces opaque, disposal-1 delta GIF frames. Decode one frame
// at a time instead of allocating all frames for a potentially long recording.
type recordedGIFReader struct {
	r      *bufio.Reader
	header []byte
	canvas *image.RGBA
	delay  int
}

func newRecordedGIFReader(r io.Reader) (*recordedGIFReader, error) {
	b := bufio.NewReader(r)
	h := make([]byte, 13)
	if _, e := io.ReadFull(b, h); e != nil {
		return nil, e
	}
	if string(h[:3]) != "GIF" {
		return nil, errors.New("invalid GIF")
	}
	w, hh := int(binary.LittleEndian.Uint16(h[6:])), int(binary.LittleEndian.Uint16(h[8:]))
	if w < 1 || hh < 1 || int64(w)*int64(hh) > 4000000 {
		return nil, errors.New("invalid recording dimensions")
	}
	if h[10]&128 != 0 {
		p := make([]byte, 3*(1<<((h[10]&7)+1)))
		if _, e := io.ReadFull(b, p); e != nil {
			return nil, e
		}
		h = append(h, p...)
	}
	return &recordedGIFReader{r: b, header: h, canvas: image.NewRGBA(image.Rect(0, 0, w, hh)), delay: 1}, nil
}
func readGIFBlocks(r *bufio.Reader, dst *bytes.Buffer) error {
	for {
		n, e := r.ReadByte()
		if e != nil {
			return e
		}
		if dst != nil {
			dst.WriteByte(n)
		}
		if n == 0 {
			return nil
		}
		var b [255]byte
		if _, e = io.ReadFull(r, b[:int(n)]); e != nil {
			return e
		}
		if dst != nil {
			dst.Write(b[:int(n)])
		}
	}
}
func (g *recordedGIFReader) next() (int, error) {
	for {
		tag, e := g.r.ReadByte()
		if e != nil {
			return 0, e
		}
		switch tag {
		case 0x3b:
			return 0, io.EOF
		case 0x21:
			kind, e := g.r.ReadByte()
			if e != nil {
				return 0, e
			}
			if kind == 0xf9 {
				var b [6]byte
				if _, e = io.ReadFull(g.r, b[:]); e != nil {
					return 0, e
				}
				if b[0] != 4 || b[5] != 0 {
					return 0, errors.New("invalid GIF control")
				}
				g.delay = max(1, int(binary.LittleEndian.Uint16(b[2:4])))
			} else if e = readGIFBlocks(g.r, nil); e != nil {
				return 0, e
			}
		case 0x2c:
			var d [9]byte
			if _, e = io.ReadFull(g.r, d[:]); e != nil {
				return 0, e
			}
			var b bytes.Buffer
			b.Write(g.header)
			b.WriteByte(tag)
			b.Write(d[:])
			if d[8]&128 != 0 {
				p := make([]byte, 3*(1<<((d[8]&7)+1)))
				if _, e = io.ReadFull(g.r, p); e != nil {
					return 0, e
				}
				b.Write(p)
			}
			n, e := g.r.ReadByte()
			if e != nil {
				return 0, e
			}
			b.WriteByte(n)
			if e = readGIFBlocks(g.r, &b); e != nil {
				return 0, e
			}
			b.WriteByte(0x3b)
			im, e := gif.Decode(&b)
			if e != nil {
				return 0, e
			}
			if !im.Bounds().In(g.canvas.Bounds()) {
				return 0, errors.New("GIF frame outside canvas")
			}
			draw.Draw(g.canvas, im.Bounds(), im, im.Bounds().Min, draw.Src)
			delay := g.delay
			g.delay = 1
			return delay, nil
		default:
			return 0, fmt.Errorf("unexpected GIF block %x", tag)
		}
	}
}

func le32(v uint32) []byte { var b [4]byte; binary.LittleEndian.PutUint32(b[:], v); return b[:] }
func le16(v uint16) []byte { var b [2]byte; binary.LittleEndian.PutUint16(b[:], v); return b[:] }
func aviWords(v ...uint32) []byte {
	var b bytes.Buffer
	for _, n := range v {
		b.Write(le32(n))
	}
	return b.Bytes()
}
func riffChunk(tag string, data []byte) []byte {
	var b bytes.Buffer
	b.WriteString(tag)
	b.Write(le32(uint32(len(data))))
	b.Write(data)
	if len(data)%2 != 0 {
		b.WriteByte(0)
	}
	return b.Bytes()
}
func riffList(tag string, chunks ...[]byte) []byte {
	var b bytes.Buffer
	b.WriteString(tag)
	for _, c := range chunks {
		b.Write(c)
	}
	return riffChunk("LIST", b.Bytes())
}
func streamHeader(kind, codec string, scale, rate, length, suggest, sampleSize uint32, w, h int) []byte {
	var b bytes.Buffer
	b.WriteString(kind)
	b.WriteString(codec)
	b.Write(aviWords(0, 0, 0, scale, rate, 0, length, suggest, 0xffffffff, sampleSize))
	b.Write(le16(0))
	b.Write(le16(0))
	b.Write(le16(uint16(w)))
	b.Write(le16(uint16(h)))
	return b.Bytes()
}
func aviHeader(w, h, fps, frames, maxJPEG int, moviSize, fileSize uint32) []byte {
	samples := frames * recAudioRate / fps
	avih := aviWords(uint32(1000000/fps), uint32(maxJPEG*fps+recAudioRate*2), 0, 0x110, uint32(frames), 0, 2, uint32(maxJPEG), uint32(w), uint32(h), 0, 0, 0, 0)
	vh := streamHeader("vids", "MJPG", 1, uint32(fps), uint32(frames), uint32(maxJPEG), 0, w, h)
	var vf bytes.Buffer
	vf.Write(aviWords(40, uint32(w), uint32(h)))
	vf.Write(le16(1))
	vf.Write(le16(24))
	vf.WriteString("MJPG")
	vf.Write(aviWords(uint32(w*h*3), 0, 0, 0, 0))
	ah := streamHeader("auds", "\x00\x00\x00\x00", 2, recAudioRate*2, uint32(samples), uint32((recAudioRate/fps+1)*2), 2, 0, 0)
	var af bytes.Buffer
	af.Write(le16(1))
	af.Write(le16(1))
	af.Write(aviWords(recAudioRate, recAudioRate*2))
	af.Write(le16(2))
	af.Write(le16(16))
	hdrl := riffList("hdrl", riffChunk("avih", avih), riffList("strl", riffChunk("strh", vh), riffChunk("strf", vf.Bytes())), riffList("strl", riffChunk("strh", ah), riffChunk("strf", af.Bytes())))
	var b bytes.Buffer
	b.WriteString("RIFF")
	b.Write(le32(fileSize))
	b.WriteString("AVI ")
	b.Write(hdrl)
	b.WriteString("LIST")
	b.Write(le32(moviSize))
	b.WriteString("movi")
	return b.Bytes()
}

const maxRecordingAVI = 1800 << 20

func gifAudioAVI(src io.Reader, dst io.WriteSeeker, pcm []byte, fps int, duration time.Duration) (int, error) {
	if fps < 1 || fps > 30 {
		return 0, errors.New("invalid AVI fps")
	}
	gr, e := newRecordedGIFReader(src)
	if e != nil {
		return 0, e
	}
	w, h := gr.canvas.Bounds().Dx(), gr.canvas.Bounds().Dy()
	head := aviHeader(w, h, fps, 0, 0, 0, 0)
	if _, e = dst.Write(head); e != nil {
		return 0, e
	}
	offset := int64(len(head))
	movi := offset - 4
	var index bytes.Buffer
	frames, maxJPEG := 0, 0
	write := func(tag string, p []byte, flag uint32) error {
		if offset+int64(len(p))+int64(index.Len())+64 > maxRecordingAVI {
			return errors.New("AVI 超过安全文件大小限制")
		}
		c := riffChunk(tag, p)
		if _, e := dst.Write(c); e != nil {
			return e
		}
		index.WriteString(tag)
		index.Write(aviWords(flag, uint32(offset-movi), uint32(len(p))))
		offset += int64(len(c))
		return nil
	}
	var jpegData bytes.Buffer
	slots := max(1, int((duration*time.Duration(fps)+time.Second/2)/time.Second))
	emit := func(target int) error {
		target = min(target, slots)
		for frames < target {
			if e := write("00dc", jpegData.Bytes(), 0x10); e != nil {
				return e
			}
			start, end := frames*recAudioRate/fps*2, (frames+1)*recAudioRate/fps*2
			audio := make([]byte, end-start)
			if start < len(pcm) {
				copy(audio, pcm[start:min(end, len(pcm))])
			}
			if e := write("01wb", audio, 0); e != nil {
				return e
			}
			frames++
		}
		return nil
	}
	cs := 0
	have := false
	for {
		d, e := gr.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return 0, e
		}
		have = true
		cs += d
		jpegData.Reset()
		if e = jpeg.Encode(&jpegData, gr.canvas, &jpeg.Options{Quality: 90}); e != nil {
			return 0, e
		}
		maxJPEG = max(maxJPEG, jpegData.Len())
		if e = emit((cs*fps + 50) / 100); e != nil {
			return 0, e
		}
		if frames >= slots {
			break
		}
	}
	if !have {
		return 0, errors.New("no video frames")
	}
	if e = emit(slots); e != nil {
		return 0, e
	}
	moviSize := uint32(offset - movi)
	ix := riffChunk("idx1", index.Bytes())
	if _, e = dst.Write(ix); e != nil {
		return 0, e
	}
	offset += int64(len(ix))
	if _, e = dst.Seek(0, io.SeekStart); e != nil {
		return 0, e
	}
	if _, e = dst.Write(aviHeader(w, h, fps, frames, maxJPEG, moviSize, uint32(offset-8))); e != nil {
		return 0, e
	}
	return frames, nil
}
func makeRecordingAVI(gifPath string, pcm []byte, fps int, duration time.Duration) (string, int, error) {
	in, e := os.Open(gifPath)
	if e != nil {
		return "", 0, e
	}
	defer in.Close()
	f, e := os.CreateTemp("", "SnipDesk-recording-*.avi")
	if e != nil {
		return "", 0, e
	}
	name := f.Name()
	defer f.Close()
	frames, e := gifAudioAVI(in, f, pcm, fps, duration)
	if e == nil {
		e = f.Sync()
	}
	if e == nil {
		e = f.Close()
	}
	if e != nil {
		os.Remove(name)
		return "", 0, e
	}
	return name, frames, nil
}
func makeRecordingWAV(pcm []byte, duration time.Duration) (string, error) {
	n := audioSampleAt(duration) * 2
	data := make([]byte, n)
	copy(data, pcm)
	var fmtPCM bytes.Buffer
	fmtPCM.Write(le16(1))
	fmtPCM.Write(le16(1))
	fmtPCM.Write(aviWords(recAudioRate, recAudioRate*2))
	fmtPCM.Write(le16(2))
	fmtPCM.Write(le16(16))
	payload := append([]byte("WAVE"), riffChunk("fmt ", fmtPCM.Bytes())...)
	payload = append(payload, riffChunk("data", data)...)
	f, e := os.CreateTemp("", "SnipDesk-recording-*.wav")
	if e != nil {
		return "", e
	}
	name := f.Name()
	_, e = f.Write(riffChunk("RIFF", payload))
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(name)
		return "", e
	}
	return name, nil
}
