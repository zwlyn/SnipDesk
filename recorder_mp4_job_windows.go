package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Capture the default microphone only while explicitly enabled. PCM is held in
// a bounded ring, and the writer consumes it on the active recording timeline.
func runLongMic(j *recJob, ring *mp4AudioRing, done <-chan struct{}, finished chan<- string) {
	var d *micDevice
	var note string
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	closeDevice := func(end int) {
		if d != nil {
			call(waveReset, d.h)
			_ = d.drain(ring, end, false)
			ring.trim(end)
			d.close()
			d = nil
			j.micLevel.Store(0)
		}
	}
	defer func() {
		closeDevice(longAudioSampleAt(j.clock.tick(true)))
		j.micState.Store(0)
		j.micLevel.Store(0)
		finished <- note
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
					note = e.Error()
					j.micError.Store(note)
					j.micRequested.Store(false)
					j.micState.Store(3)
				} else {
					d.sample = longAudioSampleAt(j.clock.tick(j.paused.Load()))
					j.micState.Store(2)
				}
			}
			if d != nil {
				if e := d.drain(ring, longAudioSampleAt(mp4MaxDuration), true); e != nil {
					note = e.Error()
					j.micError.Store(note)
					j.micRequested.Store(false)
					closeDevice(longAudioSampleAt(active))
					j.micState.Store(3)
				} else {
					j.micLevel.Store(d.level)
				}
			}
		} else {
			closeDevice(longAudioSampleAt(active))
			if j.micState.Load() != 3 {
				j.micState.Store(0)
			}
		}
		select {
		case <-done:
			return
		case <-tick.C:
		}
	}
}
func freeRecordingDisk(path string) bool {
	var avail uint64
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return false
	}
	r, _, _ := p(k, "GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&avail)), 0, 0)
	if r == 0 {
		return true
	}
	return avail >= 512<<20
}

// Encode while recording, not after the user clicks stop. Each hour is a
// standalone, finalized MP4. A failed current segment never deletes older ones.
func runRecJob(j *recJob) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	res := recResult{}
	defer func() { j.result <- res }()
	shutdown, e := mfInit()
	if e != nil {
		res.err = e
		return
	}
	defer shutdown()
	// Request system/display wakefulness while this worker is recording.
	// The request is released on the same OS thread at completion.
	if call(p(k, "SetThreadExecutionState"), 0x80000003) != 0 {
		defer call(p(k, "SetThreadExecutionState"), 0x80000000)
	}
	root := j.outputRoot
	if root == "" {
		root = os.TempDir()
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		res.err = e
		return
	}
	dir, e := os.MkdirTemp(root, "SnipDesk-recording-")
	if e != nil {
		res.err = e
		return
	}
	res.dir = dir
	defer func() {
		if len(res.parts) == 0 {
			_ = os.RemoveAll(dir)
			res.dir = ""
		}
	}()
	if !freeRecordingDisk(dir) {
		res.err = errors.New("磁盘可用空间不足 512 MB")
		return
	}
	w, h := mp4Size(j.width, j.height)
	b := newBitmap(j.region.w(), j.region.h())
	if b == nil {
		res.err = errors.New("录屏缓冲区不足")
		return
	}
	defer b.free()
	out := b
	if b.W != w || b.H != h {
		out = newBitmap(w, h)
		if out == nil {
			res.err = errors.New("输出缓冲区不足")
			return
		}
		defer out.free()
		call(setStretchMode, out.DC, 4)
	}
	dc := call(getDC, 0)
	if dc == 0 {
		res.err = errors.New("无法读取桌面")
		return
	}
	defer call(releaseDC, 0, dc)
	var writer *mp4Writer
	var current string
	segmentStart := time.Duration(0)
	var audioPos int
	var segmentFrames int
	ring := new(mp4AudioRing)
	pcm := make([]byte, recAudioRate/10*6)
	openSegment := func() error {
		current = filepath.Join(dir, fmt.Sprintf("part_%03d.mp4", len(res.parts)+1))
		var err error
		writer, err = openMP4(current, w, h, j.fps)
		segmentFrames = 0
		if err != nil {
			_ = os.Remove(current)
		}
		return err
	}
	writeAudio := func(until time.Duration) error {
		end := longAudioSampleAt(until)
		base := longAudioSampleAt(segmentStart)
		for audioPos < end {
			n := min(recAudioRate/10, end-audioPos)
			data := pcm[:n*6]
			ring.read48(audioPos, audioPos+n, data)
			a := int64(audioPos-base) * 10000000 / recAudioRate
			z := int64(audioPos+n-base) * 10000000 / recAudioRate
			if err := writer.write(writer.audio, data, a, z-a); err != nil {
				return err
			}
			audioPos += n
		}
		return nil
	}
	closeSegment := func() error {
		if writer == nil {
			return nil
		}
		err := writer.close()
		writer = nil
		if err == nil && segmentFrames > 0 {
			res.parts = append(res.parts, current)
			res.path = res.parts[0]
		} else {
			_ = os.Remove(current)
		}
		return err
	}
	defer func() {
		if writer != nil {
			_ = closeSegment()
		}
	}()
	if e = openSegment(); e != nil {
		res.err = e
		return
	}
	// Let desktop compositor update after the editor is hidden.
	time.Sleep(180 * time.Millisecond)
	if j.stop.Load() {
		res.err = errors.New("录制尚未开始")
		return
	}
	j.clock.tick(j.paused.Load())
	done := make(chan struct{})
	micFinished := make(chan string, 1)
	go runLongMic(j, ring, done, micFinished)
	micStopped := false
	finishMic := func() {
		if micStopped {
			return
		}
		micStopped = true
		j.clock.finish()
		close(done)
		if note := <-micFinished; note != "" {
			res.note += " " + note
		}
	}
	defer finishMic()
	interval := time.Second / time.Duration(j.fps)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	nv := make([]byte, w*h*3/2)
	pending := false
	var prev, next, active time.Duration
	diskCheck := time.Duration(0)
	// Timestamp/duration based on the real active timeline, not frame count.
	writeFrame := func(until time.Duration) error {
		if !pending {
			return nil
		}
		start := int64((prev - segmentStart) / 100)
		end := int64((until - segmentStart) / 100)
		if end <= start {
			end = start + 1
		}
		if err := writer.write(writer.video, nv, start, end-start); err != nil {
			return err
		}
		segmentFrames++
		res.frames++
		j.count.Add(1)
		pending = false
		return nil
	}
	var fail error
	for {
		paused := j.paused.Load()
		active = minDuration(j.clock.tick(paused), mp4MaxDuration)
		j.elapsed.Store(int64(active))
		if j.stop.Load() || active >= mp4MaxDuration {
			if active >= mp4MaxDuration {
				res.note += " 已达到24小时录制上限。"
			}
			break
		}
		if active >= diskCheck {
			diskCheck = active + 10*time.Second
			if !freeRecordingDisk(dir) {
				res.note += " 磁盘剩余不足512MB，自动停止。"
				break
			}
		}
		if !paused && active >= next {
			next = active + interval
			if fail = writeFrame(active); fail != nil {
				break
			}
			// Give the microphone's 20ms native buffers time to arrive.
			if fail = writeAudio(maxDuration(segmentStart, active-300*time.Millisecond)); fail != nil {
				break
			}
			if active-segmentStart >= mp4SegmentDuration && segmentFrames > 0 {
				// Allow in-flight microphone buffers at the split boundary to arrive.
				time.Sleep(80 * time.Millisecond)
				if fail = writeAudio(active); fail != nil {
					break
				}
				if fail = closeSegment(); fail != nil {
					break
				}
				segmentStart = active
				if fail = openSegment(); fail != nil {
					break
				}
			}
			if call(bitBlt, b.DC, 0, 0, i(b.W), i(b.H), dc, i(int(j.region.L)), i(int(j.region.T)), SRCCOPY|CAPTUREBLT) == 0 {
				fail = errors.New("屏幕读取失败")
				break
			}
			annotations := j.annotations
			if j.live != nil {
				annotations = j.live.load()
			}
			recDrawAnnotations(b, annotations, j.selection)
			if j.cursor {
				recDrawMouse(b, j.region)
			}
			if out != b && call(stretchBlt, out.DC, 0, 0, i(out.W), i(out.H), b.DC, 0, 0, i(b.W), i(b.H), SRCCOPY) == 0 {
				fail = errors.New("图像缩放失败")
				break
			}
			call(gdiFlush)
			bgraToNV12(out.Data, nv, w, h)
			prev = active
			if segmentFrames == 0 {
				prev = segmentStart
			}
			pending = true
		}
		<-ticker.C
	}
	j.finalizing.Store(true)
	finishMic()
	active = minDuration(j.clock.tick(true), mp4MaxDuration)
	res.duration = active
	if writer != nil && fail == nil {
		if pending {
			fail = writeFrame(maxDuration(active, prev+time.Millisecond))
		}
		if fail == nil {
			fail = writeAudio(active)
		}
	}
	if writer != nil {
		if err := closeSegment(); err != nil && fail == nil {
			fail = err
		}
	}
	if ring.lost() {
		res.note += " 编码阻塞期间部分声音未能保存。"
	}
	if fail != nil {
		if len(res.parts) == 0 {
			res.err = fail
			return
		}
		res.note += " 录制提前结束：" + fail.Error() + "；已保留可用片段。"
	}
	if len(res.parts) == 0 {
		res.err = errors.New("没有录制到可用画面")
		return
	}
}
