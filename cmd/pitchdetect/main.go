// Command pitchdetect analyzes an audio file and prints a pitch summary
// plus an optional contour.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	pitchdetector "github.com/sherotree/audio-file-pitch-detector-go"
)

func main() {
	window := flag.Int("window", 0, "analysis window size in samples (0 = default)")
	hop := flag.Int("hop", 0, "hop size in samples (0 = default)")
	maxDur := flag.Duration("max-duration", 0, "max audio to analyze (0 = 2m default; negative via -1ns disables cap — use -unlimited)")
	unlimited := flag.Bool("unlimited", false, "analyze the entire file (override default 2-minute cap)")
	contour := flag.Bool("contour", false, "print every voiced frame")
	a4 := flag.Float64("a4", pitchdetector.DefaultA4Hz, "A4 reference frequency in Hz")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "usage: pitchdetect [flags] <audio-file>\n")
		flag.PrintDefaults()
		os.Exit(2)
	}
	path := flag.Arg(0)

	opts := pitchdetector.Options{
		WindowSize: *window,
		HopSize:    *hop,
		A4Hz:       *a4,
	}
	if *unlimited {
		opts.MaxDuration = -1
	} else if *maxDur != 0 {
		opts.MaxDuration = *maxDur
	}

	res, err := pitchdetector.AnalyzeFile(path, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("file:        %s\n", path)
	fmt.Printf("sample rate: %d Hz\n", res.SampleRate)
	fmt.Printf("duration:    %s", res.Duration.Round(time.Millisecond))
	if res.Truncated {
		fmt.Printf(" (truncated)")
	}
	fmt.Println()
	fmt.Printf("frames:      %d (%d voiced)\n", len(res.Contour), res.Summary.VoicedFrames)
	if res.Summary.VoicedFrames == 0 {
		fmt.Println("no pitched frames detected")
		return
	}
	fmt.Printf("most common: %s\n", res.Summary.MostCommonNote)
	fmt.Printf("avg freq:    %.2f Hz\n", res.Summary.AverageFrequency)
	fmt.Printf("range:       %.2f – %.2f Hz\n", res.Summary.MinFrequency, res.Summary.MaxFrequency)
	fmt.Printf("unique notes:%d\n", res.Summary.UniqueNoteCount)

	if *contour {
		fmt.Println()
		fmt.Println("time\tnote\tfreq_hz\tcents\tconfidence")
		for _, f := range res.Contour {
			if !f.Voiced {
				continue
			}
			fmt.Printf("%s\t%s\t%.2f\t%+.1f\t%.3f\n",
				f.Time.Round(time.Millisecond), f.Note, f.Frequency, f.Cents, f.Confidence)
		}
	}
}
