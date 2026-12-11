//go:build draw

package sky

import (
	"bytes"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestASkyOfOtherBytesReadBackLightsOtherWays
//
//	tests: FromBytes, Sky.Light
//	behaviour: a sky with one number changed reads back and lights unlike the first
//	anti-test of: TestASkyReadBackIsTheSameToTheBit
//	added: 2026-12-10
func TestASkyOfOtherBytesReadBackLightsOtherWays(t *testing.T) {
	sky := tableSky(t)
	other := *sky
	other.table[0][0].R += 1
	read, err := FromBytes(other.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	way := other.look(0, 0)
	if read.Light(way) == sky.Light(way) {
		t.Fatal("a sky of another number lit the way as the first did")
	}
	if read.Light(way) != other.Light(way) {
		t.Fatal("the sky of another number did not read back")
	}
}

// TestASkyReadBackIsTheSameToTheBit
//
//	tests: FromBytes, Sky.Bytes, Sky.Light
//	behaviour: a worked-out sky reads back to the bit and lights every way as it did
//	anti-test of: TestASkyOfOtherBytesReadBackLightsOtherWays
//	added: 2026-12-07
func TestASkyReadBackIsTheSameToTheBit(t *testing.T) {
	sky := tableSky(t)
	read, err := FromBytes(sky.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if *read != *sky || !bytes.Equal(read.Bytes(), sky.Bytes()) {
		t.Fatal("the sky read back is not the sky written")
	}
	for _, way := range []maths.Vec{maths.V(0, 1, 0), maths.V(1, 0.2, 0),
		maths.V(-0.3, 0.05, 0.9)} {
		if read.Light(way) != sky.Light(way) {
			t.Fatalf("toward %v: %v read back, %v worked out", way,
				read.Light(way), sky.Light(way))
		}
	}
}
