package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Native Media Foundation sink writer; Windows x64 COM ABI.
var mfplat = syscall.NewLazyDLL("mfplat.dll")
var mfreadwrite = syscall.NewLazyDLL("mfreadwrite.dll")
var mfOle = syscall.NewLazyDLL("ole32.dll")

type mfGUID struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

func mfGuid(a uint32, b, c uint16, d ...byte) mfGUID {
	var g mfGUID
	g.A, g.B, g.C = a, b, c
	copy(g.D[:], d)
	return g
}
func mfFourcc(a uint32) mfGUID { return mfGuid(a, 0, 0x10, 0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71) }

var (
	mfMajor     = mfGuid(0x48eba18e, 0xf8c9, 0x4687, 0xbf, 0x11, 0x0a, 0x74, 0xc9, 0xf9, 0x6a, 0x8f)
	mfSub       = mfGuid(0xf7e34c9a, 0x42e8, 0x4714, 0xb7, 0x4b, 0xcb, 0x29, 0xd7, 0x2c, 0x35, 0xe5)
	mfFrameSize = mfGuid(0x1652c33d, 0xd6b2, 0x4012, 0xb8, 0x34, 0x72, 0x03, 0x08, 0x49, 0xa3, 0x7d)
	mfFrameRate = mfGuid(0xc459a2e8, 0x3d2c, 0x4e44, 0xb1, 0x32, 0xfe, 0xe5, 0x15, 0x6c, 0x7b, 0xb0)
	mfAspect    = mfGuid(0xc6376a1e, 0x8d0a, 0x4027, 0xbe, 0x45, 0x6d, 0x9a, 0x0a, 0xd3, 0x9b, 0xb6)
	mfInterlace = mfGuid(0xe2724bb8, 0xe676, 0x4806, 0xb4, 0xb2, 0xa8, 0xd6, 0xef, 0xb4, 0x4c, 0xcd)
	mfBitrate   = mfGuid(0x20332624, 0xfb0d, 0x4d9e, 0xbd, 0x0d, 0xcb, 0xf6, 0x78, 0x6c, 0x10, 0x2e)
	mfChannels  = mfGuid(0x37e48bf5, 0x645e, 0x4c5b, 0x89, 0xde, 0xad, 0xa9, 0xe2, 0x9b, 0x69, 0x6a)
	mfRate      = mfGuid(0x5faeeae7, 0x0290, 0x4c31, 0x9e, 0x8a, 0xc5, 0x34, 0xf6, 0x8d, 0x9d, 0xba)
	mfBytes     = mfGuid(0x1aab75c8, 0xcfef, 0x451c, 0xab, 0x95, 0xac, 0x03, 0x4b, 0x8e, 0x17, 0x31)
	mfAlign     = mfGuid(0x322de230, 0x9eeb, 0x43bd, 0xab, 0x7a, 0xff, 0x41, 0x22, 0x51, 0x54, 0x1d)
	mfBits      = mfGuid(0xf2deb57f, 0x40fa, 0x4764, 0xaa, 0x33, 0xed, 0x4f, 0x2d, 0x1f, 0xf6, 0x69)
)

func mfHR(r uintptr, what string) error {
	if int32(r) < 0 {
		return fmt.Errorf("%s (HRESULT 0x%08X)", what, uint32(r))
	}
	return nil
}

//go:uintptrescapes
func mfDLL(d *syscall.LazyDLL, name string, args ...uintptr) error {
	p := d.NewProc(name)
	if e := p.Find(); e != nil {
		return fmt.Errorf("Windows 媒体组件不可用: %s: %w", name, e)
	}
	r, _, _ := p.Call(args...)
	return mfHR(r, name)
}

//go:uintptrescapes
func mfCOM(obj uintptr, index int, args ...uintptr) error {
	if obj == 0 {
		return fmt.Errorf("Media Foundation 空对象")
	}
	vt := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(index)*unsafe.Sizeof(uintptr(0))))
	a := append([]uintptr{obj}, args...)
	r, _, _ := syscall.SyscallN(fn, a...)
	return mfHR(r, fmt.Sprintf("MF method %d", index))
}
func mfRelease(obj uintptr) {
	if obj != 0 {
		_ = mfCOM(obj, 2)
	}
}
func mfInit() (func(), error) {
	if e := mfDLL(mfOle, "CoInitializeEx", 0, 0); e != nil {
		return nil, e
	}
	if e := mfDLL(mfplat, "MFStartup", 0x20070, 0); e != nil {
		mfOle.NewProc("CoUninitialize").Call()
		return nil, e
	}
	return func() { _ = mfDLL(mfplat, "MFShutdown"); mfOle.NewProc("CoUninitialize").Call() }, nil
}

type mfAttr struct {
	key   mfGUID
	value uint64
	wide  bool
	guid  *mfGUID
}

func mfU(k mfGUID, v int) mfAttr { return mfAttr{key: k, value: uint64(v)} }
func mfPair(k mfGUID, a, b int) mfAttr {
	return mfAttr{key: k, value: uint64(a)<<32 | uint64(uint32(b)), wide: true}
}
func mfG(k, v mfGUID) mfAttr { return mfAttr{key: k, guid: &v} }
func mfType(attrs []mfAttr) (uintptr, error) {
	var t uintptr
	if e := mfDLL(mfplat, "MFCreateMediaType", uintptr(unsafe.Pointer(&t))); e != nil {
		return 0, e
	}
	for _, a := range attrs {
		var e error
		switch {
		case a.guid != nil:
			e = mfCOM(t, 24, uintptr(unsafe.Pointer(&a.key)), uintptr(unsafe.Pointer(a.guid)))
		case a.wide:
			e = mfCOM(t, 22, uintptr(unsafe.Pointer(&a.key)), uintptr(a.value))
		default:
			e = mfCOM(t, 21, uintptr(unsafe.Pointer(&a.key)), uintptr(a.value))
		}
		if e != nil {
			mfRelease(t)
			return 0, e
		}
	}
	return t, nil
}

type mp4Writer struct {
	h            uintptr
	video, audio uint32
}

func openMP4(path string, w, h, fps int) (*mp4Writer, error) {
	var s mp4Writer
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	if e := mfDLL(mfreadwrite, "MFCreateSinkWriterFromURL", uintptr(unsafe.Pointer(name)), 0, 0, uintptr(unsafe.Pointer(&s.h))); e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			mfRelease(s.h)
		}
	}()
	baseVideo := func(fourcc uint32) []mfAttr {
		return []mfAttr{mfG(mfMajor, mfFourcc(0x73646976)), mfG(mfSub, mfFourcc(fourcc)), mfPair(mfFrameSize, w, h), mfPair(mfFrameRate, fps, 1), mfPair(mfAspect, 1, 1), mfU(mfInterlace, 2)}
	}
	baseAudio := func(fourcc uint32) []mfAttr {
		return []mfAttr{mfG(mfMajor, mfFourcc(0x73647561)), mfG(mfSub, mfFourcc(fourcc)), mfU(mfChannels, 1), mfU(mfRate, 48000), mfU(mfBits, 16)}
	}
	add := func(out, in []mfAttr, index *uint32) error {
		o, e := mfType(out)
		if e != nil {
			return e
		}
		defer mfRelease(o)
		if e = mfCOM(s.h, 3, o, uintptr(unsafe.Pointer(index))); e != nil {
			return e
		}
		i, e := mfType(in)
		if e != nil {
			return e
		}
		defer mfRelease(i)
		return mfCOM(s.h, 4, uintptr(*index), i, 0)
	}
	if e := add(append(baseVideo(0x34363248), mfU(mfBitrate, mp4Bitrate(w, h))), baseVideo(0x3231564e), &s.video); e != nil {
		return nil, fmt.Errorf("H.264 初始化: %w", e)
	}
	if e := add(append(baseAudio(0x1610), mfU(mfBytes, 12000), mfU(mfAlign, 1)), append(baseAudio(1), mfU(mfBytes, 96000), mfU(mfAlign, 2)), &s.audio); e != nil {
		return nil, fmt.Errorf("AAC 初始化: %w", e)
	}
	if e := mfCOM(s.h, 5); e != nil {
		return nil, e
	}
	ok = true
	return &s, nil
}
func (s *mp4Writer) write(index uint32, data []byte, start, duration int64) error {
	if len(data) == 0 || duration <= 0 {
		return nil
	}
	var b, sample, mem uintptr
	if e := mfDLL(mfplat, "MFCreateMemoryBuffer", uintptr(len(data)), uintptr(unsafe.Pointer(&b))); e != nil {
		return e
	}
	defer mfRelease(b)
	if e := mfCOM(b, 3, uintptr(unsafe.Pointer(&mem)), 0, 0); e != nil {
		return e
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(mem)), len(data)), data)
	if e := mfCOM(b, 4); e != nil {
		return e
	}
	if e := mfCOM(b, 6, uintptr(len(data))); e != nil {
		return e
	}
	if e := mfDLL(mfplat, "MFCreateSample", uintptr(unsafe.Pointer(&sample))); e != nil {
		return e
	}
	defer mfRelease(sample)
	for _, v := range []struct {
		idx int
		arg uintptr
	}{{42, b}, {36, uintptr(start)}, {38, uintptr(duration)}} {
		if e := mfCOM(sample, v.idx, v.arg); e != nil {
			return e
		}
	}
	return mfCOM(s.h, 6, uintptr(index), sample)
}
func (s *mp4Writer) close() error {
	if s == nil || s.h == 0 {
		return nil
	}
	e := mfCOM(s.h, 11)
	mfRelease(s.h)
	s.h = 0
	return e
}
