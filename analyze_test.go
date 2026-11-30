package pitchdetector

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAnalyzeFileA4WAV(t *testing.T) {
	res, err := AnalyzeFile(filepath.Join("testdata", "a4_440.wav"), Options{
		MaxDuration: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "A4" {
		t.Fatalf("most common=%q want A4; voiced=%d avg=%.2f", res.Summary.MostCommonNote, res.Summary.VoicedFrames, res.Summary.AverageFrequency)
	}
	if math.Abs(res.Summary.AverageFrequency-440) > 3 {
		t.Fatalf("avg freq=%f", res.Summary.AverageFrequency)
	}
	if res.Summary.UniqueNoteCount < 1 {
		t.Fatal("expected unique notes")
	}
	if res.Summary.MinFrequency <= 0 || res.Summary.MaxFrequency < res.Summary.MinFrequency {
		t.Fatalf("bad range %f–%f", res.Summary.MinFrequency, res.Summary.MaxFrequency)
	}
	voiced := 0
	for _, f := range res.Contour {
		if f.Voiced {
			voiced++
			if f.Note != "A4" && math.Abs(f.Frequency-440) < 5 {
				// still ok if occasional neighbor
			}
			if math.Abs(f.Cents) > 50 && math.Abs(f.Frequency-440) < 5 {
				t.Fatalf("unexpected cents %f at %v", f.Cents, f.Time)
			}
		}
	}
	if voiced == 0 {
		t.Fatal("no voiced frames")
	}
}

func TestAnalyzeFileC4(t *testing.T) {
	res, err := AnalyzeFile(filepath.Join("testdata", "c4_261.wav"), Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "C4" {
		t.Fatalf("got %q avg=%.2f", res.Summary.MostCommonNote, res.Summary.AverageFrequency)
	}
}

func TestAnalyzeFileMP3(t *testing.T) {
	res, err := AnalyzeFile(filepath.Join("testdata", "a4_440.mp3"), Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "A4" {
		t.Fatalf("mp3: got %q avg=%.2f", res.Summary.MostCommonNote, res.Summary.AverageFrequency)
	}
}

func TestAnalyzeFileM4AAndAAC(t *testing.T) {
	for _, name := range []string{"a4_440.m4a", "a4_440.aac"} {
		t.Run(name, func(t *testing.T) {
			res, err := AnalyzeFile(filepath.Join("testdata", name), Options{MaxDuration: -1})
			if err != nil {
				if err == ErrFFmpegRequired {
					t.Skip("ffmpeg not available")
				}
				t.Fatal(err)
			}
			if res.Summary.MostCommonNote != "A4" {
				t.Fatalf("got %q avg=%.2f", res.Summary.MostCommonNote, res.Summary.AverageFrequency)
			}
		})
	}
}

func TestAnalyzeBytesWAV(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "a4_440.wav"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := AnalyzeBytes(data, FormatWAV, Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "A4" {
		t.Fatalf("got %q", res.Summary.MostCommonNote)
	}
}

func TestAnalyzeSamplesDirect(t *testing.T) {
	sr := 44100
	samples := sine(440, sr, sr/2)
	res, err := AnalyzeSamples(samples, sr, Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "A4" {
		t.Fatalf("got %q", res.Summary.MostCommonNote)
	}
}

func TestMaxDurationCap(t *testing.T) {
	sr := 44100
	// 5 seconds of audio, cap at 200ms
	samples := sine(440, sr, sr*5)
	res, err := AnalyzeSamples(samples, sr, Options{
		MaxDuration: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Fatal("expected Truncated")
	}
	if res.Duration > 250*time.Millisecond {
		t.Fatalf("duration %v exceeds cap", res.Duration)
	}
}

func TestMaxDurationUnlimited(t *testing.T) {
	sr := 44100
	samples := sine(440, sr, sr) // 1s
	res, err := AnalyzeSamples(samples, sr, Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Truncated {
		t.Fatal("should not truncate")
	}
	if res.Duration < 900*time.Millisecond {
		t.Fatalf("duration %v", res.Duration)
	}
}

func TestSilenceSummary(t *testing.T) {
	res, err := AnalyzeFile(filepath.Join("testdata", "silence.wav"), Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.VoicedFrames != 0 || res.Summary.MostCommonNote != "" {
		t.Fatalf("expected empty summary, got %+v", res.Summary)
	}
}

func TestConfigurableWindow(t *testing.T) {
	sr := 44100
	samples := sine(440, sr, sr)
	res, err := AnalyzeSamples(samples, sr, Options{
		WindowSize:  1024,
		HopSize:     512,
		MaxDuration: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Contour) < 10 {
		t.Fatalf("expected many frames, got %d", len(res.Contour))
	}
	if res.Summary.MostCommonNote != "A4" {
		t.Fatalf("got %q", res.Summary.MostCommonNote)
	}
}

func TestE4SharpCents(t *testing.T) {
	res, err := AnalyzeFile(filepath.Join("testdata", "e4_sharp_10cents.wav"), Options{MaxDuration: -1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.MostCommonNote != "E4" {
		t.Fatalf("got %q avg=%.2f", res.Summary.MostCommonNote, res.Summary.AverageFrequency)
	}
	var centsSum float64
	var n int
	for _, f := range res.Contour {
		if f.Voiced && f.Note == "E4" {
			centsSum += f.Cents
			n++
		}
	}
	if n == 0 {
		t.Fatal("no E4 frames")
	}
	avgCents := centsSum / float64(n)
	if math.Abs(avgCents-10) > 5 {
		t.Fatalf("avg cents=%f want ~10", avgCents)
	}
}
