package pitchdetector

import "time"

const (
	// DefaultA4Hz is the concert pitch reference (A4 = 440 Hz).
	DefaultA4Hz = 440.0

	// DefaultMaxDuration is the default analysis window applied to long
	// inputs (matching the browser tool's first-two-minutes behavior).
	// Override with Options.MaxDuration; set to a negative duration for no cap.
	DefaultMaxDuration = 2 * time.Minute

	// DefaultYINThreshold is the absolute-threshold used by YIN.
	DefaultYINThreshold = 0.15

	// DefaultWindowSeconds is the analysis frame length when WindowSize is 0.
	DefaultWindowSeconds = 0.0464 // ≈2048 samples at 44.1 kHz

	// DefaultHopSeconds is the hop between frames when HopSize is 0.
	DefaultHopSeconds = 0.01 // 10 ms
)

// Options configures pitch analysis.
type Options struct {
	// WindowSize is the YIN analysis window in samples.
	// If 0, it is derived from DefaultWindowSeconds and the sample rate.
	WindowSize int

	// HopSize is the advance between successive windows in samples.
	// If 0, it is derived from DefaultHopSeconds and the sample rate.
	HopSize int

	// MaxDuration limits how much audio is analyzed from the start.
	// The zero value means DefaultMaxDuration (two minutes).
	// A negative duration disables the cap (analyze the whole input).
	MaxDuration time.Duration

	// YINThreshold is the absolute threshold for voiced detection (0–1).
	// If 0, DefaultYINThreshold is used.
	YINThreshold float64

	// A4Hz is the reference frequency for note naming (default 440).
	A4Hz float64

	// MinFrequency / MaxFrequency bound the search range for YIN (Hz).
	// Zero values use 60 Hz and 1500 Hz respectively.
	MinFrequency float64
	MaxFrequency float64
}

func (o Options) withDefaults(sampleRate int) Options {
	if o.A4Hz <= 0 {
		o.A4Hz = DefaultA4Hz
	}
	if o.YINThreshold <= 0 {
		o.YINThreshold = DefaultYINThreshold
	}
	if o.MinFrequency <= 0 {
		o.MinFrequency = 60
	}
	if o.MaxFrequency <= 0 {
		o.MaxFrequency = 1500
	}
	if o.WindowSize <= 0 {
		o.WindowSize = int(float64(sampleRate) * DefaultWindowSeconds)
		if o.WindowSize < 512 {
			o.WindowSize = 512
		}
		// Ensure even length for YIN half-buffer math.
		if o.WindowSize%2 != 0 {
			o.WindowSize++
		}
	}
	if o.HopSize <= 0 {
		o.HopSize = int(float64(sampleRate) * DefaultHopSeconds)
		if o.HopSize < 1 {
			o.HopSize = 1
		}
	}
	if o.MaxDuration == 0 {
		o.MaxDuration = DefaultMaxDuration
	}
	return o
}

func (o Options) maxSamples(sampleRate int) int {
	if o.MaxDuration < 0 {
		return -1 // unlimited
	}
	return int(o.MaxDuration.Seconds() * float64(sampleRate))
}
