package planet

import (
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// termsRing is a ring of the degenerate tests' numbers with ringlets,
// grains and moonlets, each from the numbers its test names.
func termsRing(t *testing.T) Ring {
	t.Helper()
	seed := pickedSeed(t, "degenerate-seed")
	ring, err := degenerateRing(t).Ringleted(seed, 0.5, 1)
	if err != nil {
		t.Fatal(err)
	}
	ring, err = ring.Grained("smooth", seed,
		picked(t, "degenerate-grain-smallest"),
		picked(t, "degenerate-grain-largest"),
		picked(t, "degenerate-grain-slope"),
		picked(t, "degenerate-grain-shear"),
		picked(t, "degenerate-grain-clumping"))
	if err != nil {
		t.Fatal(err)
	}
	ring, err = ring.Cleared(seed, pickedInt(t, "degenerate-moonlet-count"),
		picked(t, "degenerate-moonlet-smallest"),
		picked(t, "degenerate-moonlet-largest"),
		picked(t, "degenerate-moonlet-slope"),
		picked(t, "degenerate-moonlet-opens"),
		picked(t, "degenerate-planet-mass"))
	if err != nil {
		t.Fatal(err)
	}
	return ring
}

// TestRingTermsReadBackWhatTheRingWasMadeWith
//
//	tests: Ring.Span, Ring.Depth, Ring.RingletTerm, Ring.GrainTerm, Ring.MoonletTerms
//	behaviour: each reader gives the number its ring was made with
//	added: 2026-12-10
func TestRingTermsReadBackWhatTheRingWasMadeWith(t *testing.T) {
	ring := termsRing(t)
	inner, outer := ring.Span()
	if inner != picked(t, "degenerate-ring-inner") ||
		outer != picked(t, "degenerate-ring-outer") ||
		ring.Depth() != picked(t, "degenerate-ring-depth") {
		t.Errorf("span %g to %g, depth %g", inner, outer, ring.Depth())
	}
	ringlet, has := ring.RingletTerm()
	if !has || ringlet.Seed() != pickedSeed(t, "degenerate-seed") ||
		ringlet.Strength() != 0.5 || ringlet.Width() != 1 ||
		ringlet.Layers() != ringletOctaves ||
		ringlet.Finer() != ringletFiner ||
		ringlet.Weaker() != ringletWeaker ||
		ringlet.Across() != ringletAcross {
		t.Errorf("ringlets %+v, %v", ringlet, has)
	}
	checkGrainTerm(t, ring)
	checkMoonletTerms(t, ring)
}

// checkGrainTerm holds the ring's grains to the numbers they were made with.
func checkGrainTerm(t *testing.T, ring Ring) {
	t.Helper()
	grain, has := ring.GrainTerm()
	clumping := picked(t, "degenerate-grain-clumping")
	if !has || grain.Pattern() != "smooth" ||
		grain.Seed() != pickedSeed(t, "degenerate-seed") ||
		grain.Largest() != picked(t, "degenerate-grain-largest") ||
		grain.Shear() != picked(t, "degenerate-grain-shear") ||
		grain.Slope() != picked(t, "degenerate-grain-slope") ||
		grain.Filled() != filled(clumping) ||
		grain.Widths() != hiddenWidths {
		t.Fatalf("grains %+v, %v", grain, has)
	}
	if grain.Threshold() != grain.made.threshold ||
		grain.Softness() != grain.made.softness ||
		grain.Spread() != grain.made.spread {
		t.Errorf("grain edge %+v", grain)
	}
	if layers := grain.Layers(); layers < single || layers > mostLayers ||
		len(grain.Weights()) != layers {
		t.Errorf("%d layers, %d weights", grain.Layers(),
			len(grain.Weights()))
	}
}

// checkMoonletTerms holds the ring's moonlets to the numbers they were made
// with.
func checkMoonletTerms(t *testing.T, ring Ring) {
	t.Helper()
	terms := ring.MoonletTerms()
	if len(terms) != pickedInt(t, "degenerate-moonlet-count") {
		t.Fatalf("%d moonlets", len(terms))
	}
	for k, term := range terms {
		made := ring.moonlets[k]
		if term.Reach() != made.reach || term.Angle() != made.angle ||
			term.Gap() != gapReach*made.hill ||
			term.Length() != wake*made.hill ||
			term.Edge() != edgeWidth || term.Opens() != made.opens {
			t.Errorf("moonlet %d reads %+v, made %+v", k, term, made)
		}
	}
}

// TestARingWithoutTermsGivesNone
//
//	tests: Ring.RingletTerm, Ring.GrainTerm, Ring.StretchTerm, Ring.MoonletTerms
//	behaviour: a plain ring, and one whose grains clump nothing, has no terms
//	anti-test of: TestRingTermsReadBackWhatTheRingWasMadeWith
//	added: 2026-12-10
func TestARingWithoutTermsGivesNone(t *testing.T) {
	ring := degenerateRing(t)
	if _, has := ring.RingletTerm(); has {
		t.Error("a plain ring has ringlets")
	}
	if _, has := ring.StretchTerm(); has {
		t.Error("a plain ring has a stretch")
	}
	if _, has := ring.GrainTerm(); has {
		t.Error("a plain ring has grains")
	}
	if len(ring.MoonletTerms()) != 0 {
		t.Error("a plain ring has moonlets")
	}
	loose, err := ring.Grained("smooth", pickedSeed(t, "degenerate-seed"),
		picked(t, "degenerate-grain-smallest"),
		picked(t, "degenerate-grain-largest"),
		picked(t, "degenerate-grain-slope"),
		picked(t, "degenerate-grain-shear"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, has := loose.GrainTerm(); has {
		t.Error("grains that clump nothing are given")
	}
}

// TestAStretchTermReadsTheMeasuredStretch
//
//	tests: Ring.StretchTerm, Stretch.Baked, Stretch.From, Stretch.Wide
//	behaviour: a measured ring gives its profile, where it begins and its width
//	added: 2026-12-10
func TestAStretchTermReadsTheMeasuredStretch(t *testing.T) {
	profile := profileOf(t, 0.2, 1.5, 0.05, 0.9)
	ring := mustRing(t, 100, 104, 0.3, 0.8, 0)
	ring, err := ring.Measured(profile, 500, 4500)
	if err != nil {
		t.Fatal(err)
	}
	stretch, has := ring.StretchTerm()
	if !has || stretch.From() != 500 || stretch.Wide() != 1000 ||
		!reflect.DeepEqual(stretch.Baked(), profile.Baked()) {
		t.Errorf("stretch from %g, %g wide, %v", stretch.From(),
			stretch.Wide(), has)
	}
}

// TestARingletRingHasNoStretch
//
//	tests: Ring.StretchTerm, Ring.RingletTerm
//	behaviour: a ring of made-up ringlets has no stretch, and a measured one no ringlets
//	anti-test of: TestAStretchTermReadsTheMeasuredStretch
//	added: 2026-12-10
func TestARingletRingHasNoStretch(t *testing.T) {
	ring := mustRing(t, 100, 104, 0.3, 0.8, 0)
	ringleted, err := ring.Ringleted(9, 0.5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, has := ringleted.StretchTerm(); has {
		t.Error("made-up ringlets gave a stretch")
	}
	measured, err := ringleted.Measured(profileOf(t, 0.2, 1.5), 500, 2500)
	if err != nil {
		t.Fatal(err)
	}
	if _, has := measured.RingletTerm(); has {
		t.Error("a measured ring kept made-up ringlets")
	}
}

// TestASeenRingTellsItsEye
//
//	tests: Ring.Eye
//	behaviour: a ring seen from an eye through a ray gives that eye and ray
//	added: 2026-12-10
func TestASeenRingTellsItsEye(t *testing.T) {
	body := bareBody(t, 1, nil)
	body, err := body.Ringed([]Ring{degenerateRing(t)})
	if err != nil {
		t.Fatal(err)
	}
	eye, ray := maths.V(1, 2, 3), 0.25
	if body, err = body.Seen(eye, ray); err != nil {
		t.Fatal(err)
	}
	gotEye, gotRay := body.Rings()[0].Eye()
	if gotEye != eye || gotRay != ray {
		t.Errorf("eye %v ray %g, want %v and %g", gotEye, gotRay, eye, ray)
	}
}

// TestAnUnseenRingHasNoEye
//
//	tests: Ring.Eye
//	behaviour: a ring no eye has been given tells a ray of zero, which is no eye
//	anti-test of: TestASeenRingTellsItsEye
//	added: 2026-12-10
func TestAnUnseenRingHasNoEye(t *testing.T) {
	if _, ray := degenerateRing(t).Eye(); ray != 0 {
		t.Errorf("an unseen ring has a ray of %g", ray)
	}
}
