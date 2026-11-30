package pitchdetector

import (
	"math"
	"testing"
)

func TestFrequencyToNoteA4(t *testing.T) {
	name, midi, cents := FrequencyToNote(440, 440)
	if name != "A4" || midi != 69 || math.Abs(cents) > 0.01 {
		t.Fatalf("got name=%s midi=%d cents=%f", name, midi, cents)
	}
}

func TestFrequencyToNoteCents(t *testing.T) {
	// E4 is MIDI 64; +10 cents
	e4 := NoteFrequency(64, 440)
	sharp := e4 * math.Pow(2, 10.0/1200.0)
	name, midi, cents := FrequencyToNote(sharp, 440)
	if name != "E4" || midi != 64 {
		t.Fatalf("got name=%s midi=%d", name, midi)
	}
	if math.Abs(cents-10) > 0.5 {
		t.Fatalf("cents=%f want ~10", cents)
	}
}

func TestNoteFrequencyRoundTrip(t *testing.T) {
	for _, midi := range []int{60, 69, 72} {
		f := NoteFrequency(midi, 440)
		name, got, cents := FrequencyToNote(f, 440)
		if got != midi || math.Abs(cents) > 0.01 || name == "" {
			t.Fatalf("midi %d: name=%s got=%d cents=%f", midi, name, got, cents)
		}
	}
}
