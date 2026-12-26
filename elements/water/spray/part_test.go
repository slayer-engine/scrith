package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestPartsShareACloudAndNoRoom
//
//	tests: Cloud.Parts, Cloud.drawnIn, Cloud.boxOf, block.longest, block.holds, Part.Density, Part.Bounds, inside
//	behaviour: each place in the cloud is in one box alone, as thick there as in the cloud
//	anti-test of: TestAPartOfNothingIsASmallEmptyBox
//	added: 2026-12-24
func TestPartsShareACloudAndNoRoom(t *testing.T) {
	one, _ := ago(t, 0.3)
	other, _ := ago(t, 0.05)
	cloud := NewCloud([]While{one, other}, open(), grain)
	const count = 6
	parts := cloud.Parts(count)
	if len(parts) != count {
		t.Fatalf("there are %d", len(parts))
	}
	var most float64
	cloud.each(func(x, y, z int, thick float64) {
		place := cloud.middle(x, y, z)
		holding, sum := 0, 0.0
		for _, part := range parts {
			if inside(part.Bounds(), place) {
				holding++
			}
			sum += part.Density(place)
		}
		if holding > 1 || (thick >= unseen && holding == 0) {
			t.Fatalf("%v, where it is %.3f thick, is in %d boxes", place,
				thick, holding)
		}
		if holding == 1 && math.Abs(sum-thick) > 1e-5*(thick+unseen) {
			t.Fatalf("%v is %.5g thick in its part, not %.5g", place, sum,
				thick)
		}
		most = max(most, thick)
	})
	if most < 0.1 {
		t.Errorf("the cloud is %.3f thick at the most", most)
	}
	for _, part := range parts {
		if part.Finest() != 2*cloud.step || part.Asymmetry() != Lobe {
			t.Errorf("a part shows %.3f metres, by a lobe of %.2f",
				part.Finest(), part.Asymmetry())
		}
	}
}

// TestAPartOfNothingIsASmallEmptyBox
//
//	tests: Cloud.Parts, Cloud.drawnIn, Part.Bounds, Part.Density, Part.Finest
//	behaviour: a cloud of no drops and one too small to cut give boxes with nothing in them
//	anti-test of: TestPartsShareACloudAndNoRoom
//	added: 2026-12-24
func TestAPartOfNothingIsASmallEmptyBox(t *testing.T) {
	dot := []fleck{{wide: 2, faces: 1}}
	small := over(dot, 1)
	small.lay(dot)
	parts := append(NewCloud(nil, open(), grain).Parts(2),
		small.Parts(3)[1:]...)
	for _, part := range parts {
		box := part.Bounds()
		if part != (Part{}) || box.Max != maths.V(nothing, nothing, nothing) ||
			box.Min != (maths.Vec{}) || part.Finest() != nothing ||
			part.Density(box.Max.Scale(half)) != 0 {
			t.Errorf("%v shows %.3f", box, part.Finest())
		}
	}
}

// skimmed is how thick spray just thrown over steep short waves is so far over
// their surface at the thickest, or so far under it. Its body has gone off and
// turned, as one on a sea has.
func skimmed(t *testing.T, over float64) float64 {
	t.Helper()
	const step = 0.01
	waves := func(east, south float64) float64 {
		return 0.2 * math.Sin(4*east) * math.Cos(3*south)
	}
	one, _ := ago(t, 0.1)
	round := open()
	round.Stands = waves
	round.Level = maths.Subspace{Origin: maths.V(2, 0, -1),
		Orientation: maths.Orientation{X: maths.V(0, 0, -1), Y: maths.Up,
			Z: maths.V(1, 0, 0)}}
	var most float64
	for _, part := range NewCloud([]While{one}, round, grain).Parts(3) {
		box := part.Bounds()
		for ahead := box.Min.X; ahead < box.Max.X; ahead += step {
			for across := box.Min.Z; across < box.Max.Z; across += step {
				on := round.Level.Out(maths.V(ahead, 0, across))
				most = max(most, part.Density(maths.V(ahead,
					waves(on.X, on.Z)+over, across)))
			}
		}
	}
	return most
}

// TestNoneOfACloudIsInTheWater
//
//	tests: Part.Density, Cloud.wet, Cloud.cut
//	behaviour: over steep waves there is none at any place in or under their surface, however near it
//	anti-test of: TestACloudReachesRightDownToTheWater
//	added: 2026-12-24
func TestNoneOfACloudIsInTheWater(t *testing.T) {
	for _, under := range []float64{0, 1e-4, 0.01, 0.03, 0.1} {
		if most := skimmed(t, -under); most > 0 {
			t.Errorf("%v metres under the surface it is %.3f thick", under,
				most)
		}
	}
}

// TestACloudReachesRightDownToTheWater
//
//	tests: Part.Density, Cloud.wet, Cloud.cut
//	behaviour: a tenth of a millimetre over those waves there is as much of it as a spray has near its foot
//	anti-test of: TestNoneOfACloudIsInTheWater
//	added: 2026-12-24
func TestACloudReachesRightDownToTheWater(t *testing.T) {
	if most := skimmed(t, 1e-4); most < 0.1 {
		t.Errorf("right over the surface it is %.3f thick at the most", most)
	}
}

// stacked are a cloud and its two parts, the one over the other, and how high
// the foot of the upper one is.
func stacked() (cloud *Cloud, lower, upper Part, foot float64) {
	tall := []fleck{{other: maths.V(0, 3, 0), wide: 0.2, faces: 3}}
	cloud = over(tall, 0.05)
	cloud.lay(tall)
	cloud.cut(open())
	parts := cloud.Parts(2)
	return cloud, parts[0], parts[1], parts[1].Bounds().Min.Y
}

// TestAPartMayGoFurtherDownThanItsSpray
//
//	tests: Part.Down, Part.Bounds, Part.Density
//	behaviour: its box goes down as far as it is asked to, and there is none in it that another part has
//	anti-test of: TestAPartThatGoesDownFarEnoughStaysAsItIs
//	added: 2026-12-24
func TestAPartMayGoFurtherDownThanItsSpray(t *testing.T) {
	cloud, _, upper, foot := stacked()
	deeper := upper.Down(foot - 1)
	want := upper.Bounds()
	want.Min.Y = foot - 1
	if box := deeper.Bounds(); !box.Min.Near(want.Min, 1e-12) ||
		box.Max != want.Max {
		t.Errorf("it is in %v, and is wanted in %v", box, want)
	}
	if cloud.between(maths.V(0, foot-0.5, 0)) == 0 {
		t.Fatal("under it there is no spray at all")
	}
	for up := foot - 1; up < want.Max.Y; up += 0.01 {
		at := maths.V(0, up, 0)
		if got := deeper.Density(at); got != upper.Density(at) {
			t.Fatalf("%.2f metres up it is %.3f thick, not %.3f", up, got,
				upper.Density(at))
		}
	}
}

// TestAPartThatGoesDownFarEnoughStaysAsItIs
//
//	tests: Part.Down
//	behaviour: asked for a height in its own box it is the same part, and so is a part of nothing asked for any
//	anti-test of: TestAPartMayGoFurtherDownThanItsSpray
//	added: 2026-12-24
func TestAPartThatGoesDownFarEnoughStaysAsItIs(t *testing.T) {
	_, lower, upper, foot := stacked()
	for name, one := range map[string]Part{"the lower": lower,
		"the upper": upper} {
		if one.Down(foot+0.1) != one {
			t.Errorf("%s one is another", name)
		}
	}
	if (Part{}).Down(-3) != (Part{}) {
		t.Error("a part of nothing is something")
	}
}
