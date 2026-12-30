package main

import (
	"sync"
	"time"
)

const mp4MaxDuration = 24 * time.Hour
const mp4SegmentDuration = time.Hour
const mp4AudioBufferSamples = recAudioRate * 16

// Fit a phone-friendly even-sized H.264 frame. Do not upscale except for rounding.
func mp4Size(w, h int) (int, int) {
	if w > 1920 {
		h = max(2, h*1920/w)
		w = 1920
	}
	if h > 1080 {
		w = max(2, w*1080/h)
		h = 1080
	}
	return max(16, w&^1), max(16, h&^1)
}
func mp4Bitrate(w, h int) int { return mp4Clamp(w*h*2, 350000, 3000000) }
func longAudioSampleAt(t time.Duration) int {
	if t <= 0 {
		return 0
	}
	return int(minDuration(t, mp4MaxDuration).Nanoseconds() * recAudioRate / int64(time.Second))
}

// Ring is indexed by absolute active-time samples. Old data never reappears
// after wraparound. No allocation proportional to recording duration.
type mp4AudioRing struct {
	mu      sync.Mutex
	pcm     [mp4AudioBufferSamples * 2]byte
	tags    [mp4AudioBufferSamples]int64
	cursor  int
	dropped bool
}

func (a *mp4AudioRing) put(sample int, pcm []byte, end int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for n := 0; n < len(pcm)/2 && sample+n < end; n++ {
		p := sample + n
		if p < a.cursor {
			continue
		}
		if p >= a.cursor+mp4AudioBufferSamples {
			a.dropped = true
			continue
		}
		i := p % mp4AudioBufferSamples
		a.pcm[2*i] = pcm[2*n]
		a.pcm[2*i+1] = pcm[2*n+1]
		a.tags[i] = int64(p) + 1
	}
}
func (a *mp4AudioRing) trim(end int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, p := range a.tags {
		if p > int64(end) {
			a.tags[i] = 0
		}
	}
}

// Return 48kHz mono PCM from 16kHz microphone input. Repeat each sample three
// times, maintaining exact integer timing; disabled/missing samples are silence.
func (a *mp4AudioRing) read48(start, end int, dst []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	clear(dst)
	for p := start; p < end; p++ {
		i := p % mp4AudioBufferSamples
		if a.tags[i] == int64(p)+1 {
			n := (p - start) * 6
			for j := 0; j < 3; j++ {
				dst[n+j*2] = a.pcm[i*2]
				dst[n+j*2+1] = a.pcm[i*2+1]
			}
			a.tags[i] = 0
		}
	}
	a.cursor = max(a.cursor, end)
}
func (a *mp4AudioRing) lost() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.dropped }

// Windows DIB is top-down BGRX. Convert to top-down, limited-range NV12
// (Y plane, then interleaved chroma), a native H.264 encoder input type.
func bgraToNV12(src, dst []byte, w, h int) {
	uv := w * h
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			sr, sg, sb := 0, 0, 0
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					p := (y+dy)*w + x + dx
					i := p * 4
					b, g, r := int(src[i]), int(src[i+1]), int(src[i+2])
					sr += r
					sg += g
					sb += b
					dst[p] = byte(mp4Clamp(((66*r+129*g+25*b+128)>>8)+16, 16, 235))
				}
			}
			r, g, b := sr/4, sg/4, sb/4
			i := uv + y/2*w + x
			dst[i] = byte(mp4Clamp(((-38*r-74*g+112*b+128)>>8)+128, 16, 240))
			dst[i+1] = byte(mp4Clamp(((112*r-94*g-18*b+128)>>8)+128, 16, 240))
		}
	}
}
func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
func mp4Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// A successfully saved recording closes only the screenshot that created it.
func closeCaptureAfterRecording(saved bool, owner, suspended, current uintptr) bool {
	return saved && owner != 0 && owner == suspended && owner == current
}
