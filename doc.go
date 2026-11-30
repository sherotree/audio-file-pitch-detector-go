// Package pitchdetector detects monophonic pitch contours from audio files
// and PCM buffers.
//
// It accepts WAV, MP3, M4A, and AAC input, estimates fundamental frequency
// over time with the YIN algorithm, and reports 12-TET note names
// (A4 = 440 Hz by default), exact frequency in Hz, and cents deviation.
//
// Monophonic, relatively dry recordings work best. This package diagnoses
// pitch; it does not correct, retune, or rewrite audio.
//
// WAV and MP3 decode in pure Go. M4A and AAC decoding requires the ffmpeg
// binary on PATH. There is no hard library file-size limit; long inputs are
// truncated to Options.MaxDuration (default two minutes) unless disabled.
package pitchdetector
