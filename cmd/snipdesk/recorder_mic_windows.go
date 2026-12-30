package main

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var winmm = syscall.NewLazyDLL("winmm.dll")
var waveOpen = p(winmm, "waveInOpen")
var wavePrepare = p(winmm, "waveInPrepareHeader")
var waveAdd = p(winmm, "waveInAddBuffer")
var waveStart = p(winmm, "waveInStart")
var waveReset = p(winmm, "waveInReset")
var waveUnprepare = p(winmm, "waveInUnprepareHeader")
var waveClose = p(winmm, "waveInClose")
var micAlloc = p(k, "VirtualAlloc")
var micFree = p(k, "VirtualFree")

type micFormat struct {
	Tag, Channels      uint16
	Rate, BytesPerSec  uint32
	Align, Bits, Extra uint16
}
type micHeader struct {
	Data             uintptr
	Length, Recorded uint32
	User             uintptr
	Flags, Loops     uint32
	Next, Reserved   uintptr
}
type micBuffer struct {
	mem      uintptr
	prepared bool
}

func (b micBuffer) header() *micHeader { return (*micHeader)(unsafe.Pointer(b.mem)) }

const micChunk = recAudioRate * 2 / 50 // 20ms

type micDevice struct {
	h      uintptr
	buf    []micBuffer
	next   int
	sample int
	gain   voiceGain
	level  int32
}

func openMic() (*micDevice, error) {
	d := &micDevice{}
	f := micFormat{1, 1, recAudioRate, recAudioRate * 2, 2, 16, 0}
	r := call(waveOpen, uintptr(unsafe.Pointer(&d.h)), 0xffffffff, uintptr(unsafe.Pointer(&f)), 0, 0, 0)
	if r != 0 {
		return nil, fmt.Errorf("无法打开默认麦克风（错误 %d），请检查 Windows 麦克风权限或设备", r)
	}
	fail := func(r uintptr) (*micDevice, error) {
		d.close()
		return nil, fmt.Errorf("麦克风初始化失败（错误 %d）", r)
	}
	for i := 0; i < 12; i++ {
		mem := call(micAlloc, 0, unsafe.Sizeof(micHeader{})+micChunk, 0x3000, 4)
		if mem == 0 {
			return fail(8)
		}
		b := micBuffer{mem: mem}
		d.buf = append(d.buf, b)
		h := b.header()
		h.Data = mem + unsafe.Sizeof(micHeader{})
		h.Length = micChunk
		if r = call(wavePrepare, d.h, mem, unsafe.Sizeof(micHeader{})); r != 0 {
			return fail(r)
		}
		d.buf[len(d.buf)-1].prepared = true
		if r = call(waveAdd, d.h, mem, unsafe.Sizeof(micHeader{})); r != 0 {
			return fail(r)
		}
	}
	if r = call(waveStart, d.h); r != 0 {
		return fail(r)
	}
	return d, nil
}

// Drain in submission order. After reset even the partial buffer is returned.
func (d *micDevice) drain(track interface{ put(int, []byte, int) }, end int, requeue bool) error {
	for n := 0; n < len(d.buf); n++ {
		b := d.buf[d.next]
		h := b.header()
		if atomic.LoadUint32(&h.Flags)&1 == 0 {
			break
		}
		size := min(int(h.Recorded), micChunk) &^ 1
		if size > 0 {
			var adjusted [micChunk]byte
			level := d.gain.process(unsafe.Slice((*byte)(unsafe.Pointer(h.Data)), size), adjusted[:size])
			// Short decay makes syllables visible on the meter between UI ticks.
			d.level = int32(max(int(level), int(d.level)-5))
			track.put(d.sample, adjusted[:size], end)
			d.sample += size / 2
		}
		d.next = (d.next + 1) % len(d.buf)
		if requeue {
			h.Recorded = 0
			if r := call(waveAdd, d.h, b.mem, unsafe.Sizeof(micHeader{})); r != 0 {
				return fmt.Errorf("麦克风采集失败（错误 %d）", r)
			}
		}
	}
	return nil
}
func (d *micDevice) close() {
	if d == nil || d.h == 0 {
		return
	}
	call(waveReset, d.h)
	for _, b := range d.buf {
		// Never free a native buffer that the device may still own.
		if !b.prepared || call(waveUnprepare, d.h, b.mem, unsafe.Sizeof(micHeader{})) == 0 {
			call(micFree, b.mem, 0, 0x8000)
		}
	}
	call(waveClose, d.h)
	d.h = 0
}
func runRecordingMic(j *recJob, done <-chan struct{}, result chan<- recordingAudio) {
	var track recordingAudio
	var d *micDevice
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	closeDevice := func(end int) {
		if d != nil {
			call(waveReset, d.h)
			_ = d.drain(&track, end, false)
			if len(track.pcm) > end*2 {
				track.pcm = track.pcm[:end*2]
			}
			d.close()
			d = nil
			j.micLevel.Store(0)
		}
	}
	defer func() {
		closeDevice(audioSampleAt(j.clock.tick(true)))
		j.micState.Store(0)
		j.micLevel.Store(0)
		result <- track
	}()
	for {
		select {
		case <-done:
			return
		default:
		}
		active := j.clock.tick(j.paused.Load())
		if j.micRequested.Load() && !j.paused.Load() {
			if d == nil {
				j.micState.Store(1)
				var e error
				d, e = openMic()
				if e != nil {
					track.note = e.Error()
					j.micError.Store(track.note)
					j.micRequested.Store(false)
					j.micState.Store(3)
				} else {
					d.sample = audioSampleAt(j.clock.tick(j.paused.Load()))
					track.used = true
					j.micState.Store(2)
				}
			}
			if d != nil {
				if e := d.drain(&track, recAudioLimit/2, true); e != nil {
					track.note = e.Error()
					j.micError.Store(track.note)
					j.micRequested.Store(false)
					closeDevice(audioSampleAt(active))
					j.micState.Store(3)
				} else {
					j.micLevel.Store(d.level)
				}
			}
		} else {
			closeDevice(audioSampleAt(active))
			if j.micState.Load() != 3 {
				j.micState.Store(0)
			}
		}
		select {
		case <-done:
			return
		case <-ticker.C:
		}
	}
}
