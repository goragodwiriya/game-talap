package main

import (
	"encoding/binary"
	"math"
	"testing"
)

// ฟังแทนด้วยตัวเลข: ดังพอ ไม่แตก ไม่มีรอยต่อกระชาก
func TestSoundLevels(t *testing.T) {
	check := func(n string, b []byte, loop bool) {
		peak, clip, sum := 0.0, 0, 0.0
		c := len(b) / 4
		at := func(i int) float64 { return float64(int16(binary.LittleEndian.Uint16(b[i*4:]))) / 32768 }
		for i := 0; i < c; i++ {
			v := math.Abs(at(i))
			peak = math.Max(peak, v)
			sum += v * v
			if v > 0.97 {
				clip++
			}
		}
		rms := math.Sqrt(sum / float64(c))
		t.Logf("%-8s %.1fs พีค %.2f rms %.3f แตก %.3f%%", n, float64(c)/rate, peak, rms, 100*float64(clip)/float64(c))
		if peak < 0.1 || float64(clip)/float64(c) > 0.003 {
			t.Errorf("%s ระดับเสียงผิดปกติ", n)
		}
		if loop && math.Abs(at(0)-at(c-1)) > 0.2 {
			t.Errorf("%s รอยต่อเพลงกระชาก", n)
		}
	}
	for n, f := range sfxDefs {
		check(n, f(), false)
	}
	for n, x := range tunes {
		check(n, x.render(), true)
	}
}
