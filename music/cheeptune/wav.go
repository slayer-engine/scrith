package cheeptune

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
)

// The size of a canonical WAV header, and of one stereo sample at sixteen
// bits. Both are the format's own.
const (
	wavHeader = 44
	wavFrame  = 4
)

// WriteWAV writes the piece as 16-bit stereo PCM, the format afplay and
// everything else reads. The file is built whole and written once, so a
// failing writer is met at that one write.
func (p *Piece) WriteWAV(w io.Writer) error {
	_, err := w.Write(p.wav())
	return err
}

// SaveWAV writes the piece to a file, as WriteWAV does to a writer.
func (p *Piece) SaveWAV(path string) error {
	return saveTo(path, p.WriteWAV)
}

// saveTo creates the file at path, writes it with write, and closes it. It
// answers the first error, or both if both fail.
func saveTo(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(write(f), f.Close())
}

// wav is the piece as the bytes of a WAV file.
func (p *Piece) wav() []byte {
	n := len(p.Left)
	data := uint32(n * wavFrame)
	le := binary.LittleEndian
	out := make([]byte, wavHeader+int(data))
	copy(out[0:], "RIFF")
	le.PutUint32(out[4:], 36+data)
	copy(out[8:], "WAVEfmt ")
	le.PutUint32(out[16:], 16)
	le.PutUint16(out[20:], 1) // pcm
	le.PutUint16(out[22:], 2) // channels
	le.PutUint32(out[24:], uint32(p.Rate))
	le.PutUint32(out[28:], uint32(p.Rate*wavFrame))
	le.PutUint16(out[32:], wavFrame)
	le.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	le.PutUint32(out[40:], data)
	for i := range n {
		at := wavHeader + i*wavFrame
		le.PutUint16(out[at:], uint16(pcm16(p.Left[i])))
		le.PutUint16(out[at+2:], uint16(pcm16(p.Right[i])))
	}
	return out
}

// pcm16 is a sample as a signed 16-bit integer, clamped to full scale.
func pcm16(x float32) int16 {
	upper := math.Min(1, float64(x))
	sample := math.Max(-1, upper)
	return int16(math.Round(sample * 32767))
}
