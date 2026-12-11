package sky

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A sky's table as bytes, so a run can keep it on disk and the next read
// it back instead of working it out again: every number of the way to
// its light and of its table, each a float64's bits, little-endian. Read
// back, it is the same sky to the bit.

// skyNumbers is how many numbers a sky's bytes hold: the three of its
// light's way, then the three of each point of its table. Defined.
const skyNumbers = 3 + skyRises*skyRounds*3

// float64Bytes is the bytes a float64 takes. Defined.
const float64Bytes = 8

// skyBytes is how many bytes Bytes gives and FromBytes takes.
const skyBytes = skyNumbers * float64Bytes

// Bytes is the sky's way to its light and its table, as bytes.
func (sky *Sky) Bytes() []byte {
	numbers := make([]float64, 0, skyNumbers)
	numbers = append(numbers, sky.source.X, sky.source.Y, sky.source.Z)
	for rise := range skyRises {
		for round := range skyRounds {
			point := sky.table[rise][round]
			numbers = append(numbers, point.R, point.G, point.B)
		}
	}
	made := make([]byte, 0, skyBytes)
	for _, number := range numbers {
		made = binary.LittleEndian.AppendUint64(made,
			math.Float64bits(number))
	}
	return made
}

// FromBytes is the sky Bytes gave, or a refusal of bytes that are not
// a sky's, by their length.
func FromBytes(raw []byte) (*Sky, error) {
	if len(raw) != skyBytes {
		return nil, fmt.Errorf("air/sky: a sky is %d bytes, not %d",
			skyBytes, len(raw))
	}
	next := func() float64 {
		number := math.Float64frombits(binary.LittleEndian.Uint64(raw))
		raw = raw[float64Bytes:]
		return number
	}
	sky := &Sky{source: maths.V(next(), next(), next())}
	for rise := range skyRises {
		for round := range skyRounds {
			sky.table[rise][round] = maths.RGB(next(), next(), next())
		}
	}
	return sky, nil
}
