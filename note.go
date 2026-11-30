package pitchdetector

import (
	"fmt"
	"math"
)

var noteNames = [...]string{
	"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B",
}

// FrequencyToNote converts a frequency in Hz to a 12-TET note name
// (A4 = a4Hz), the nearest MIDI note number, and signed cents deviation
// from that note.
func FrequencyToNote(freqHz, a4Hz float64) (name string, midi int, cents float64) {
	if freqHz <= 0 || a4Hz <= 0 || math.IsNaN(freqHz) || math.IsInf(freqHz, 0) {
		return "", 0, 0
	}
	midiFloat := 69.0 + 12.0*math.Log2(freqHz/a4Hz)
	midi = int(math.Round(midiFloat))
	cents = (midiFloat - float64(midi)) * 100.0
	pc := midi % 12
	if pc < 0 {
		pc += 12
	}
	octave := midi/12 - 1
	name = fmt.Sprintf("%s%d", noteNames[pc], octave)
	return name, midi, cents
}

// NoteFrequency returns the exact 12-TET frequency of a MIDI note number
// for the given A4 reference.
func NoteFrequency(midi int, a4Hz float64) float64 {
	if a4Hz <= 0 {
		a4Hz = DefaultA4Hz
	}
	return a4Hz * math.Pow(2, float64(midi-69)/12.0)
}
