package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// spans is the area of a skin's patches, and how many of them have the middle
// of a punt before them and not behind.
func spans(skin *Skin) (area float64, inward int) {
	for _, each := range skin.patches {
		area += each.area
		if each.out.Dot(each.at.Sub(maths.V(0, 0.25, 0))) < 0 {
			inward++
		}
	}
	return area, inward
}

// TestASkinIsABodysOutside
//
//	tests: NewSkin, cut, facing, lying.on, roomOf, gathered.take, gathered.settled, Skin.Grain
//	behaviour: whichever way its faces run, a box is its sides and its bottom, facing out
//	anti-test of: TestInsidesAndLooseSheetsAreNoSkin
//	added: 2026-12-24
func TestASkinIsABodysOutside(t *testing.T) {
	faces := punt()
	for index := range faces {
		if index%2 == 0 {
			faces[index][1], faces[index][2] = faces[index][2],
				faces[index][1]
		}
	}
	skin := skinOf(t, faces)
	area, inward := spans(skin)
	// a berth has a level every twenty centimetres at the rail, and the skin
	// over the last of them is left out
	const rail = 0.2 * 2 * (4 + 2)
	if whole := 2*4*1.5 + 2*2*1.5 + 4*2.0; area > whole*1.001 ||
		area < whole-rail {
		t.Errorf("its area is %.2f square metres, of %.2f", area, whole)
	}
	if inward > 0 {
		t.Errorf("%d of its patches face in", inward)
	}
	if apart := skin.Grain(); apart < 0.02 || apart > 0.2 {
		t.Errorf("its patches are %.3f metres apart", apart)
	}
	// a coat of paint a hair outside is the same side to the water
	painted := append(faces, punt()...)
	for index := range faces {
		for corner, place := range painted[index] {
			painted[index][corner] = maths.V(place.X*1.0005, place.Y,
				place.Z*1.001)
		}
	}
	for _, each := range skinOf(t, painted).patches {
		if each.area > math.Sqrt2*skin.grain*skin.grain*1.01 {
			t.Fatalf("a patch of the painted hull has %.4f square metres",
				each.area)
		}
	}
}

// TestInsidesAndLooseSheetsAreNoSkin
//
//	tests: gathered.take, cut, facing, length
//	behaviour: a bulkhead, a flag over the hull and a face of no size add nothing to it
//	anti-test of: TestASkinIsABodysOutside
//	added: 2026-12-24
func TestInsidesAndLooseSheetsAreNoSkin(t *testing.T) {
	want, _ := spans(skinOf(t, punt()))
	line := maths.V(0.5, 0, 0)
	more := append(punt(),
		wake.Face{maths.V(0, -0.4, -0.9), maths.V(0, 0.9, -0.9),
			maths.V(0, 0.9, 0.9)},
		wake.Face{maths.V(-1, 1.6, 0), maths.V(1, 1.6, 0),
			maths.V(0, 1.9, 0)},
		wake.Face{line, line, line})
	got, _ := spans(skinOf(t, more))
	if math.Abs(got-want) > 0.02 {
		t.Errorf("with them its skin is %.3f square metres, not %.3f", got,
			want)
	}
}
