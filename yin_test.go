package pitchdetector

import (
	"math"
	"testing"
)

func sine(freq float64, sr, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = 0.5 * math.Sin(2*math.Pi*freq*float64(i)/float64(sr))
	}
	return out
}

func TestYINPitchA4(t *testing.T) {
	sr := 44100
	frame := sine(440, sr, 2048)
	freq, conf := yinPitch(frame, sr, 0.15, 60, 1500)
	if conf < 0.8 {
		t.Fatalf("confidence too low: %f", conf)
	}
	if math.Abs(freq-440) > 2 {
		t.Fatalf("freq=%f want ~440", freq)
	}
}

func TestYINPitchC4(t *testing.T) {
	sr := 44100
	target := 261.625565
	frame := sine(target, sr, 2048)
	freq, conf := yinPitch(frame, sr, 0.15, 60, 1500)
	if conf < 0.8 {
		t.Fatalf("confidence too low: %f", conf)
	}
	if math.Abs(freq-target) > 2 {
		t.Fatalf("freq=%f want ~%f", freq, target)
	}
}

func TestYINSilenceUnvoiced(t *testing.T) {
	frame := make([]float64, 2048)
	freq, _ := yinPitch(frame, 44100, 0.15, 60, 1500)
	if freq != 0 {
		t.Fatalf("expected unvoiced, got %f", freq)
	}
}
