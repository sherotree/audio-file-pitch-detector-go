package pitchdetector

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
	"github.com/hajimehoshi/go-mp3"
)

// Audio holds mono PCM samples normalized to [-1, 1].
type Audio struct {
	Samples    []float64
	SampleRate int
}

var (
	// ErrUnsupportedFormat indicates the input format cannot be decoded.
	ErrUnsupportedFormat = errors.New("pitchdetector: unsupported audio format")

	// ErrEmptyAudio indicates no PCM samples were produced.
	ErrEmptyAudio = errors.New("pitchdetector: empty audio")

	// ErrFFmpegRequired is returned when M4A/AAC decoding needs ffmpeg
	// and it is not available on PATH.
	ErrFFmpegRequired = errors.New("pitchdetector: ffmpeg is required to decode M4A/AAC (not found on PATH)")
)

// DecodeFile reads and decodes an audio file. Format is inferred from the
// extension and file magic when format is FormatAuto.
func DecodeFile(path string, format Format) (*Audio, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if format == FormatAuto {
		format = detectFormat(path, nil)
		// Peek magic if extension was inconclusive.
		if format == FormatAuto {
			hdr := make([]byte, 16)
			n, _ := io.ReadFull(f, hdr)
			hdr = hdr[:n]
			format = detectMagic(hdr)
			if _, err := f.Seek(0, io.SeekStart); err != nil {
				return nil, err
			}
		}
	}
	return Decode(f, format)
}

// Decode decodes encoded audio from r.
// For FormatM4A and FormatAAC, r must be an *os.File or otherwise rewindable
// is not required; bytes are buffered and decoded via ffmpeg.
func Decode(r io.Reader, format Format) (*Audio, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, ErrEmptyAudio
	}
	if format == FormatAuto {
		format = detectMagic(data)
	}
	switch format {
	case FormatWAV:
		return decodeWAV(bytes.NewReader(data))
	case FormatMP3:
		return decodeMP3(bytes.NewReader(data))
	case FormatM4A, FormatAAC:
		return decodeWithFFmpeg(data, format)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, format)
	}
}

func detectFormat(path string, hdr []byte) Format {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".wav", ".wave":
		return FormatWAV
	case ".mp3":
		return FormatMP3
	case ".m4a", ".mp4":
		return FormatM4A
	case ".aac", ".adts":
		return FormatAAC
	}
	if len(hdr) > 0 {
		return detectMagic(hdr)
	}
	return FormatAuto
}

func detectMagic(b []byte) Format {
	if len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WAVE" {
		return FormatWAV
	}
	if len(b) >= 3 && (b[0] == 0xFF && (b[1]&0xE0) == 0xE0) {
		// Could be MP3 frame sync or AAC ADTS (0xFFF).
		if b[1]&0xF0 == 0xF0 {
			// ADTS sync is 12 bits of 1: 0xFFF
			if b[1]&0xF6 == 0xF0 { // layer bits etc. — prefer AAC when ADTS
				return FormatAAC
			}
		}
		return FormatMP3
	}
	if len(b) >= 3 && string(b[0:3]) == "ID3" {
		return FormatMP3
	}
	if len(b) >= 8 && string(b[4:8]) == "ftyp" {
		return FormatM4A
	}
	if len(b) >= 2 && b[0] == 0xFF && (b[1]&0xF0) == 0xF0 {
		return FormatAAC
	}
	return FormatAuto
}

func decodeWAV(r io.ReadSeeker) (*Audio, error) {
	dec := wav.NewDecoder(r)
	if !dec.IsValidFile() {
		return nil, fmt.Errorf("%w: invalid WAV", ErrUnsupportedFormat)
	}
	buf, err := dec.FullPCMBuffer()
	if err != nil {
		return nil, err
	}
	return pcmBufferToAudio(buf)
}

func decodeMP3(r io.Reader) (*Audio, error) {
	dec, err := mp3.NewDecoder(r)
	if err != nil {
		return nil, err
	}
	sr := dec.SampleRate()
	// go-mp3 always outputs stereo int16 LE interleaved.
	raw, err := io.ReadAll(dec)
	if err != nil {
		return nil, err
	}
	if len(raw) < 4 {
		return nil, ErrEmptyAudio
	}
	nFrames := len(raw) / 4 // 2 channels * 2 bytes
	samples := make([]float64, nFrames)
	for i := 0; i < nFrames; i++ {
		l := int16(binary.LittleEndian.Uint16(raw[i*4:]))
		rch := int16(binary.LittleEndian.Uint16(raw[i*4+2:]))
		samples[i] = (float64(l) + float64(rch)) / 2.0 / 32768.0
	}
	return &Audio{Samples: samples, SampleRate: sr}, nil
}

func decodeWithFFmpeg(data []byte, format Format) (*Audio, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, ErrFFmpegRequired
	}
	ext := format.String()
	in, err := os.CreateTemp("", "pitchdetector-*."+ext)
	if err != nil {
		return nil, err
	}
	inPath := in.Name()
	defer os.Remove(inPath)
	if _, err := in.Write(data); err != nil {
		in.Close()
		return nil, err
	}
	if err := in.Close(); err != nil {
		return nil, err
	}

	out, err := os.CreateTemp("", "pitchdetector-*.wav")
	if err != nil {
		return nil, err
	}
	outPath := out.Name()
	out.Close()
	defer os.Remove(outPath)

	cmd := exec.Command("ffmpeg", "-y", "-i", inPath, "-ac", "1", "-f", "wav", outPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pitchdetector: ffmpeg decode failed: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	f, err := os.Open(outPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decodeWAV(f)
}

func pcmBufferToAudio(buf *audio.IntBuffer) (*Audio, error) {
	if buf == nil || buf.Format == nil || buf.Format.SampleRate <= 0 {
		return nil, ErrEmptyAudio
	}
	ch := buf.Format.NumChannels
	if ch < 1 {
		ch = 1
	}
	n := len(buf.Data) / ch
	if n == 0 {
		return nil, ErrEmptyAudio
	}
	bitDepth := buf.SourceBitDepth
	if bitDepth == 0 {
		bitDepth = 16
	}
	scale := float64(int64(1) << (bitDepth - 1))
	samples := make([]float64, n)
	for i := 0; i < n; i++ {
		var sum float64
		for c := 0; c < ch; c++ {
			sum += float64(buf.Data[i*ch+c])
		}
		samples[i] = (sum / float64(ch)) / scale
	}
	return &Audio{Samples: samples, SampleRate: buf.Format.SampleRate}, nil
}
