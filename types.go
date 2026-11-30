package pitchdetector

import "time"

// Format identifies a supported encoded audio container/codec.
type Format int

const (
	FormatAuto Format = iota
	FormatWAV
	FormatMP3
	FormatM4A
	FormatAAC
)

func (f Format) String() string {
	switch f {
	case FormatWAV:
		return "wav"
	case FormatMP3:
		return "mp3"
	case FormatM4A:
		return "m4a"
	case FormatAAC:
		return "aac"
	default:
		return "auto"
	}
}

// Frame is one analysis window in the pitch contour.
type Frame struct {
	// Time is the start time of the window relative to the (possibly
	// truncated) audio start.
	Time time.Duration

	// Frequency is the detected fundamental in Hz. Zero when unvoiced.
	Frequency float64

	// Note is the nearest 12-TET note name (e.g. "A4"). Empty when unvoiced.
	Note string

	// Cents is the signed deviation from Note in cents (positive = sharp).
	Cents float64

	// Confidence is a YIN-derived score in [0,1].
	Confidence float64

	// Voiced is true when a reliable pitch was detected.
	Voiced bool
}

// Summary aggregates voiced frames from a contour.
type Summary struct {
	// MostCommonNote is the modal note name among voiced frames.
	MostCommonNote string

	// AverageFrequency is the arithmetic mean of voiced frequencies (Hz).
	AverageFrequency float64

	// MinFrequency / MaxFrequency are the extrema of voiced frequencies (Hz).
	MinFrequency float64
	MaxFrequency float64

	// UniqueNoteCount is the number of distinct note names observed.
	UniqueNoteCount int

	// VoicedFrames is the count of voiced frames used for the summary.
	VoicedFrames int
}

// Result is the full output of a pitch analysis.
type Result struct {
	// Contour is the time series of pitch estimates.
	Contour []Frame

	// Summary aggregates voiced frames (zero-valued when none are voiced).
	Summary Summary

	// SampleRate is the PCM sample rate used for analysis.
	SampleRate int

	// Duration is the length of audio that was analyzed (after MaxDuration).
	Duration time.Duration

	// Truncated is true when MaxDuration cut the input short.
	Truncated bool
}
