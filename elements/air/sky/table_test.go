package sky

import (
	"bytes"
	"math"
	"sync"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/spectrum"
)

// workedOut is a sky worked out once for the table's tests, since one
// takes seconds: the source low in the east-south-east, from 1222 m, as
// the sky's own test has it.
var workedOut = sync.OnceValues(func() (*Sky, error) {
	source := maths.V(math.Sin(1.8), math.Sin(0.1), -math.Cos(1.8)).Unit()
	return New(measure.Metres(1222), source, spectrum.Sunlight(), 1e5)
})

// tableSky is a copy of the sky worked out for the table's tests.
func tableSky(t *testing.T) *Sky {
	t.Helper()
	sky, err := workedOut()
	if err != nil {
		t.Fatal(err)
	}
	copied := *sky
	return &copied
}

// TestASkyOfTheSameNumbersIsTheSameBytes
//
//	tests: Sky.Bytes
//	behaviour: a copy of a sky, number for number, gives the same bytes
//	anti-test of: TestASkyOfOtherNumbersIsOtherBytes
//	added: 2026-12-10
func TestASkyOfTheSameNumbersIsTheSameBytes(t *testing.T) {
	sky := tableSky(t)
	same := *sky
	if !bytes.Equal(same.Bytes(), sky.Bytes()) {
		t.Fatal("a sky of the same numbers gave other bytes")
	}
	if len(sky.Bytes()) != skyBytes {
		t.Errorf("a sky is %d bytes, wanted %d", len(sky.Bytes()), skyBytes)
	}
}

// TestASkyOfOtherNumbersIsOtherBytes
//
//	tests: Sky.Bytes
//	behaviour: a sky one bit apart in one number gives other bytes
//	anti-test of: TestASkyOfTheSameNumbersIsTheSameBytes
//	added: 2026-12-07
func TestASkyOfOtherNumbersIsOtherBytes(t *testing.T) {
	sky := tableSky(t)
	other := *sky
	other.table[3][4].G = math.Nextafter(other.table[3][4].G, 1)
	if bytes.Equal(other.Bytes(), sky.Bytes()) {
		t.Fatal("a sky one bit apart gave the same bytes")
	}
}

// TestFromBytesRefusesBytesOfAnotherLength
//
//	tests: FromBytes
//	behaviour: bytes one short, none or one over are refused, not read
//	anti-test of: TestASkyReadBackIsTheSameLight
//	added: 2026-12-07
func TestFromBytesRefusesBytesOfAnotherLength(t *testing.T) {
	raw := tableSky(t).Bytes()
	for _, cut := range [][]byte{nil, raw[:len(raw)-1],
		append(raw[:len(raw):len(raw)], 0)} {
		if _, err := FromBytes(cut); err == nil {
			t.Errorf("%d bytes were read as a sky", len(cut))
		}
	}
}
