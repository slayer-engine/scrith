package moonlight

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// darkLevel and brightLevel are the levels of the western and eastern
// halves of the mosaic the face is read from, in sixteen-bit samples.
const (
	darkLevel   = 16000
	brightLevel = 48000
)

// TestTheFaceIsTheMosaicsPatternAtTheMoonsGlow
//
//	tests: NewFace, Face.At
//	behaviour: the face's mean is the glow; its east, on the eye's right, is brighter; the eye's own is between
//	anti-test of: TestNewFaceRefusesWhatIsNotAMosaic
//	added: 2026-11-01
//
// the mean is taken over the moon; straight at the eye lies between the
// east and the west halves.
func TestTheFaceIsTheMosaicsPatternAtTheMoonsGlow(t *testing.T) {
	way := maths.V(0, 0, -1)
	glow := maths.RGB(2, 1, 0.5)
	face, err := NewFace(halves(t, darkLevel, brightLevel), way, glow)
	if err != nil {
		t.Fatal(err)
	}
	sum, count := 0.0, 0.0
	for _, b := range face.bright {
		sum += float64(b)
		count++
	}
	if mean := sum / count; !(math.Abs(mean-1) <= 1e-6) {
		t.Errorf("the mosaic's mean is %v, not one", mean)
	}
	right := face.At(maths.V(1, 0, 0.2))
	left := face.At(maths.V(-1, 0, 0.2))
	if !(right.R > left.R) || right.R/right.G != 2 {
		t.Errorf("the eye's right %v, its left %v", right, left)
	}
}
