package texture

import (
	"math/rand"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestPictureAtMovesWithItsTurn
//
//	tests: Picture.At
//	behaviour: turning a picture about its pole moves what is read at a point, so it reads from where it is turned
//	anti-test of: TestPictureAtIsTheOldArithmeticBitForBit
//	added: 2026-12-10
//
// Held in full: turning a picture about its pole moves what is read at a point,
// so the picture reads from where it is turned.
func TestPictureAtMovesWithItsTurn(t *testing.T) {
	r := rand.New(rand.NewSource(20261210))
	img := randomImages(r)["RGBA"]
	for n := 0; n < 20; n++ {
		p := maths.V(r.NormFloat64(), r.NormFloat64(), r.NormFloat64())
		if (Picture{Image: img}).At(p) != (Picture{Image: img, Turn: 1}).At(p) {
			return
		}
	}
	t.Error("a picture turned a radian was read the same at twenty points")
}

// TestPictureTablesAreNotALinearRamp
//
//	tests: linearShorts, linearBytes
//	behaviour: the middle of each table is a fifth of the way up, as the sRGB curve has it, and not half
//	anti-test of: TestPictureTablesAreTheCurve
//	added: 2026-12-10
func TestPictureTablesAreNotALinearRamp(t *testing.T) {
	const low, high = 0.2, 0.25
	if got := linear16()[32768]; !(got > low && got < high) {
		t.Errorf("the middle of linear16 is %v, want between %v and %v", got, low, high)
	}
	if got := linear8[128]; !(got > low && got < high) {
		t.Errorf("the middle of linear8 is %v, want between %v and %v", got, low, high)
	}
}

// TestAPictureOfNoImageGivesNoLight
//
//	tests: Picture.At
//	behaviour: a picture with no image gives no light, where a picture of pixels wraps the sphere
//	anti-test of: TestPictureWrapsTheSphere
//	added: 2026-12-10
func TestAPictureOfNoImageGivesNoLight(t *testing.T) {
	if (Picture{}).At(maths.XAxis) != (maths.Light{}) {
		t.Error("no picture gave light")
	}
}
