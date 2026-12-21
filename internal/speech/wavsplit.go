package speech

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// A WAV is already plain sound, so the computer that hosts the workspace
// writes it down itself, with no browser: read a second at a time, made
// one channel at 16 kHz, and cut into chunks the engine takes one by one.
// However long it is, only a second of it is ever held.

// Part is one chunk of plain sound: where it starts, in seconds, and its file.
type Part struct {
	Start float64
	Path  string
}

// SplitWAV writes the WAV at src into dir as 16 kHz mono chunks of every
// seconds each.
func SplitWAV(src, dir string, every float64) ([]Part, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<16)
	info, err := wavFormat(r)
	if err != nil {
		return nil, err
	}
	frame := info.channels * info.bits / 8
	if frame == 0 {
		return nil, fmt.Errorf("this WAV's kind of sound (%d bits) cannot be read here", info.bits)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	w := &partWriter{dir: dir, every: every, perPart: int64(every * Rate)}
	// Straight lines between samples, across the seams between seconds.
	step := float64(info.rate) / Rate
	next, base := 0.0, int64(0) // the next output's place, and the block's first input
	var prev []float32
	block := make([]byte, frame*info.rate)
	left := info.size
	for left > 0 {
		n, err := io.ReadFull(r, block[:min(int64(len(block)), left)/int64(frame)*int64(frame)])
		if n == 0 {
			break
		}
		left -= int64(n)
		in, merr := mono(block[:n], info.format, info.channels, info.bits)
		if merr != nil {
			return nil, merr
		}
		// The last sample of the block before goes first, so a line can
		// run from it into this one.
		all := append(prev, in...)
		from := base - int64(len(prev))
		var outs []float32
		for {
			i := int64(next) - from
			if i+1 >= int64(len(all)) {
				break
			}
			f := float32(next - float64(int64(next)))
			outs = append(outs, all[i]*(1-f)+all[i+1]*f)
			next += step
		}
		if err := w.emit(outs); err != nil {
			return nil, err
		}
		prev = append(prev[:0], all[len(all)-1])
		base += int64(len(in))
		if err != nil {
			break
		}
	}
	if err := w.finish(); err != nil {
		return nil, err
	}
	if len(w.parts) == 0 {
		return nil, fmt.Errorf("the WAV file has no sound in it")
	}
	return w.parts, nil
}

// partWriter writes samples out as chunk files in dir, each every
// seconds long: a new file once the one open is full.
type partWriter struct {
	dir     string
	every   float64
	perPart int64 // samples in a full chunk
	parts   []Part
	out     *os.File // the chunk open now
	written int64    // samples in it
}

// finish writes the open chunk's header, now its length is known, and
// closes it.
func (w *partWriter) finish() error {
	if w.out == nil {
		return nil
	}
	_, err := w.out.WriteAt(wavHead(w.written), 0)
	if cerr := w.out.Close(); err == nil {
		err = cerr
	}
	w.out = nil
	return err
}

// emit writes samples as 16-bit sound, across as many chunks as they fill.
func (w *partWriter) emit(samples []float32) error {
	for len(samples) > 0 {
		if w.out == nil || w.written >= w.perPart {
			if err := w.finish(); err != nil {
				return err
			}
			path := filepath.Join(w.dir, fmt.Sprintf("%d.wav", len(w.parts)))
			o, err := os.Create(path)
			if err != nil {
				return err
			}
			w.out, w.written = o, 0
			o.Write(wavHead(0))
			w.parts = append(w.parts, Part{Start: float64(len(w.parts)) * w.every, Path: path})
		}
		n := min(int64(len(samples)), w.perPart-w.written)
		buf := make([]byte, 2*n)
		for i, s := range samples[:n] {
			v := max(-1, min(1, float64(s)))
			binary.LittleEndian.PutUint16(buf[2*i:], uint16(int16(v*32767)))
		}
		if _, err := w.out.Write(buf); err != nil {
			return err
		}
		w.written += n
		samples = samples[n:]
	}
	return nil
}

// wavHead is the header of a 16 kHz mono 16-bit WAV of n samples.
func wavHead(n int64) []byte {
	var b bytes44
	WriteWAV(&b, nil)
	h := b.b
	binary.LittleEndian.PutUint32(h[4:], uint32(36+2*n))
	binary.LittleEndian.PutUint32(h[40:], uint32(2*n))
	return h
}

type bytes44 struct{ b []byte }

func (w *bytes44) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	return len(p), nil
}
