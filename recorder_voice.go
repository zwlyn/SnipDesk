package main

import (
	"encoding/binary"
	"math"
)

// One instance per microphone activation. Input is 20ms signed PCM blocks.
// Boost soft speech, avoid amplifying very quiet backgrounds, and keep the
// gain continuous between adjacent blocks. No recording-length allocation.
type voiceGain struct{ gain float64 }

func (v *voiceGain) process(src, dst []byte) int32 {
	n := min(len(src), len(dst)) / 2
	if n == 0 {
		return 0
	}
	var squares float64
	for i := 0; i < n; i++ {
		s := float64(int16(binary.LittleEndian.Uint16(src[i*2:])))
		squares += s * s
	}
	rms := math.Sqrt(squares / float64(n))
	target := 1.0
	if rms >= 105 { // about -50 dBFS; don't amplify near silence
		target = math.Min(5, math.Max(1, 5500/rms))
		// gradual transition near the noise floor
		target = 1 + (target-1)*math.Min(1, (rms-105)/210)
	}
	if v.gain == 0 {
		v.gain = target
	}
	from := v.gain
	speed := .12
	if target < from {
		speed = .55
	}
	v.gain += (target - from) * speed
	var peak float64
	for i := 0; i < n; i++ {
		g := from + (v.gain-from)*float64(i+1)/float64(n)
		s := float64(int16(binary.LittleEndian.Uint16(src[i*2:]))) * g
		// Soft limiting above 75% full scale; output stays below clipping.
		a := math.Abs(s)
		if a > 24576 {
			a = 24576 + 6551*(1-math.Exp(-(a-24576)/6551))
		}
		peak = math.Max(peak, a)
		binary.LittleEndian.PutUint16(dst[i*2:], uint16(int16(math.Round(math.Copysign(a, s)))))
	}
	if peak < 100 {
		return 0
	}
	db := 20 * math.Log10(peak/32768)
	return int32(math.Round(math.Max(0, math.Min(100, (db+50)*2))))
}
