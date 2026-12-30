package main

import (
	"sync"
	"time"
)

const recAudioRate = 16000 // mono signed 16-bit PCM
const recAudioLimit = recAudioRate * 2 * 180

// Shared active timeline, independent of slow video encoding. Pauses never
// contribute to the audio or video position.
type recordingClock struct {
	mu               sync.Mutex
	last             time.Time
	elapsed          time.Duration
	paused, finished bool
}

func (c *recordingClock) tick(paused bool) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if !c.finished {
		if !c.last.IsZero() && !c.paused {
			c.elapsed += now.Sub(c.last)
		}
		c.last = now
		c.paused = paused
	}
	return c.elapsed
}
func (c *recordingClock) finish() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.finished && !c.last.IsZero() && !c.paused {
		c.elapsed += time.Since(c.last)
	}
	c.finished = true
	return c.elapsed
}
func audioSampleAt(t time.Duration) int {
	if t <= 0 {
		return 0
	}
	return min(recAudioLimit/2, int(t.Nanoseconds()*recAudioRate/int64(time.Second)))
}

// The zero-filled track leaves silence before enabling, between activations,
// and after disabling the microphone. Reopening never shifts video timing.
type recordingAudio struct {
	pcm  []byte
	used bool
	note string
}

func (a *recordingAudio) put(sample int, pcm []byte, endSample int) {
	if sample < 0 || sample >= recAudioLimit/2 {
		return
	}
	n := min(len(pcm)/2, min(endSample, recAudioLimit/2)-sample) * 2
	if n <= 0 {
		return
	}
	end := sample*2 + n
	if end > len(a.pcm) {
		a.pcm = append(a.pcm, make([]byte, end-len(a.pcm))...)
	}
	copy(a.pcm[sample*2:end], pcm[:n])
}
