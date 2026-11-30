package pitchdetector

import (
	"bytes"
	"fmt"
	"time"
)

// AnalyzeFile decodes path and runs pitch detection.
func AnalyzeFile(path string, opts Options) (*Result, error) {
	audio, err := DecodeFile(path, FormatAuto)
	if err != nil {
		return nil, err
	}
	return AnalyzeAudio(audio, opts)
}

// AnalyzeBytes decodes an in-memory encoded buffer and runs pitch detection.
func AnalyzeBytes(data []byte, format Format, opts Options) (*Result, error) {
	audio, err := Decode(bytes.NewReader(data), format)
	if err != nil {
		return nil, err
	}
	return AnalyzeAudio(audio, opts)
}

// AnalyzeAudio runs pitch detection on mono PCM.
func AnalyzeAudio(audio *Audio, opts Options) (*Result, error) {
	if audio == nil || len(audio.Samples) == 0 || audio.SampleRate <= 0 {
		return nil, ErrEmptyAudio
	}
	return AnalyzeSamples(audio.Samples, audio.SampleRate, opts)
}

// AnalyzeSamples runs YIN pitch detection over mono float samples in [-1, 1].
func AnalyzeSamples(samples []float64, sampleRate int, opts Options) (*Result, error) {
	if len(samples) == 0 || sampleRate <= 0 {
		return nil, ErrEmptyAudio
	}
	opts = opts.withDefaults(sampleRate)

	truncated := false
	if max := opts.maxSamples(sampleRate); max >= 0 && len(samples) > max {
		samples = samples[:max]
		truncated = true
	}

	if len(samples) < opts.WindowSize {
		return nil, fmt.Errorf("pitchdetector: audio shorter than analysis window (%d samples < %d)", len(samples), opts.WindowSize)
	}

	var contour []Frame
	for start := 0; start+opts.WindowSize <= len(samples); start += opts.HopSize {
		window := samples[start : start+opts.WindowSize]
		freq, conf := yinPitch(window, sampleRate, opts.YINThreshold, opts.MinFrequency, opts.MaxFrequency)
		t := time.Duration(float64(start) / float64(sampleRate) * float64(time.Second))
		f := Frame{
			Time:       t,
			Confidence: conf,
		}
		if freq > 0 {
			name, _, cents := FrequencyToNote(freq, opts.A4Hz)
			f.Frequency = freq
			f.Note = name
			f.Cents = cents
			f.Voiced = true
		}
		contour = append(contour, f)
	}

	dur := time.Duration(float64(len(samples)) / float64(sampleRate) * float64(time.Second))
	return &Result{
		Contour:    contour,
		Summary:    summarize(contour),
		SampleRate: sampleRate,
		Duration:   dur,
		Truncated:  truncated,
	}, nil
}

func summarize(contour []Frame) Summary {
	var s Summary
	counts := map[string]int{}
	var sum float64
	first := true
	for _, f := range contour {
		if !f.Voiced || f.Frequency <= 0 || f.Note == "" {
			continue
		}
		s.VoicedFrames++
		sum += f.Frequency
		counts[f.Note]++
		if first {
			s.MinFrequency = f.Frequency
			s.MaxFrequency = f.Frequency
			first = false
		} else {
			if f.Frequency < s.MinFrequency {
				s.MinFrequency = f.Frequency
			}
			if f.Frequency > s.MaxFrequency {
				s.MaxFrequency = f.Frequency
			}
		}
	}
	if s.VoicedFrames == 0 {
		return s
	}
	s.AverageFrequency = sum / float64(s.VoicedFrames)
	s.UniqueNoteCount = len(counts)
	bestN, bestC := "", 0
	for note, c := range counts {
		if c > bestC || (c == bestC && (bestN == "" || note < bestN)) {
			bestN, bestC = note, c
		}
	}
	s.MostCommonNote = bestN
	return s
}
