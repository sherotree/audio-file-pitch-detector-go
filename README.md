# audio-file-pitch-detector-go

[Audio File Pitch Detector](https://www.uwarp.design/audio-file-pitch-detector)

Go library that estimates monophonic pitch from audio files and buffers. This is the portable library extract of the linked web tool: no browser UI, no microphone, and no network I/O.

## Features

- Decode **WAV**, **MP3**, **M4A**, and **AAC**
- Time-domain **YIN** pitch detection over a configurable analysis window
- For voiced frames: **note name** (12-TET, A4 = 440 Hz), **frequency (Hz)**, and **cents** deviation
- Pitch **contour** (time series) plus summary stats: most common note, average frequency, detected range, unique note count
- Optional default **two-minute** analysis cap (overridable; no hard file-size limit)

Monophonic, relatively dry recordings work best. This diagnoses pitch; it does not correct, retune, or rewrite audio.

## Install

```bash
go get github.com/sherotree/audio-file-pitch-detector-go@main
```

Library version **0.1.0** (tag not published yet). Requires Go 1.22+. WAV and MP3 decode in pure Go. **M4A** and **AAC** decoding shells out to [`ffmpeg`](https://ffmpeg.org/) on `PATH`.

## Library usage

```go
package main

import (
	"fmt"
	"time"

	pitchdetector "github.com/sherotree/audio-file-pitch-detector-go"
)

func main() {
	res, err := pitchdetector.AnalyzeFile("take.wav", pitchdetector.Options{
		// Zero MaxDuration keeps the default two-minute cap.
		// Set MaxDuration: -1 to analyze the entire file.
		MaxDuration: -1,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Summary.MostCommonNote, res.Summary.AverageFrequency)
	for _, f := range res.Contour {
		if f.Voiced {
			fmt.Printf("%s %s %.2f Hz (%+.1f cents)\n",
				f.Time.Round(time.Millisecond), f.Note, f.Frequency, f.Cents)
		}
	}
}
```

### Public API

| Function | Purpose |
|----------|---------|
| `AnalyzeFile(path, opts)` | Decode a file and detect pitch |
| `AnalyzeBytes(data, format, opts)` | Decode an in-memory buffer |
| `AnalyzeAudio(audio, opts)` | Detect pitch from decoded PCM |
| `AnalyzeSamples(samples, sampleRate, opts)` | Detect pitch from mono float samples |
| `DecodeFile` / `Decode` | Decode to mono PCM only |
| `FrequencyToNote` / `NoteFrequency` | 12-TET helpers |

### Options

| Field | Default | Notes |
|-------|---------|-------|
| `WindowSize` | ≈46.4 ms | YIN frame length in samples |
| `HopSize` | 10 ms | Advance between frames |
| `MaxDuration` | 2 minutes | Negative disables the cap |
| `YINThreshold` | 0.15 | Lower = stricter voiced detection |
| `A4Hz` | 440 | Concert pitch reference |
| `MinFrequency` / `MaxFrequency` | 60–1500 Hz | YIN search bounds |

## CLI

```bash
go run ./cmd/pitchdetect -unlimited -contour path/to/audio.wav
```

Flags: `-window`, `-hop`, `-max-duration`, `-unlimited`, `-contour`, `-a4`.

## License

MIT © Sherotree
