package foam

import (
	"math"
	"testing"
)

// near fails a test where a number is not within so much of another.
func near(t *testing.T, name string, got, want, within float64) {
	t.Helper()
	if !(math.Abs(got-want) <= within) {
		t.Errorf("%s is %.5g, not %.5g", name, got, want)
	}
}

// TestFreshFoamGoesInSecondsAndSomeOfItStays
//
//	tests: Left, Foam.Times, Foam.Made
//	behaviour: after 3.1 s 1/e of the brief kind is left and most of the lasting
//	anti-test of: TestFoamThatLastsLongerIsYoungerForItsAge
//	added: 2026-12-23
func TestFreshFoamGoesInSecondsAndSomeOfItStays(t *testing.T) {
	fresh := Foam{}.Made(1)
	near(t, "the brief kind", fresh.Brief, 0.86, 1e-12)
	near(t, "the lasting kind", fresh.Lasting, 0.14, 1e-12)
	left := fresh.Times(Left(3.1, 1))
	near(t, "the brief kind later", left.Brief, 0.86/math.E, 1e-12)
	near(t, "the lasting kind later", left.Lasting, 0.14*math.Exp(-3.1/40),
		1e-12)
	if minute := fresh.Times(Left(60, 1)); !(minute.Layers() > 0.03 &&
		minute.Layers() < 0.04) {
		t.Errorf("a minute later %.3g of a layer is left", minute.Layers())
	}
}

// TestFoamThatLastsLongerIsYoungerForItsAge
//
//	tests: Left
//	behaviour: foam that lasts twice as long is left as other foam half as old is
//	anti-test of: TestFreshFoamGoesInSecondsAndSomeOfItStays
//	added: 2026-12-23
func TestFoamThatLastsLongerIsYoungerForItsAge(t *testing.T) {
	long, half := Left(8, 2), Left(4, 1)
	near(t, "the brief kind", long.Brief, half.Brief, 1e-12)
	near(t, "the lasting kind", long.Lasting, half.Lasting, 1e-12)
	if same := Left(8, 1); !(long.Brief > 3*same.Brief) {
		t.Errorf("%v is left of it and %v of other foam", long, same)
	}
}

// TestLayersOfFoamAdd
//
//	tests: Foam.Plus, Foam.Layers, Cover
//	behaviour: two lots cover what the bare share of each leaves bare together
//	anti-test of: TestNoMoreFoamLiesThanTheFullest
//	added: 2026-12-23
func TestLayersOfFoamAdd(t *testing.T) {
	one, other := Foam{Brief: 0.3, Lasting: 0.2}, Foam{Brief: 0.7}
	both := one.Plus(other)
	near(t, "both together", both.Layers(), 1.2, 1e-12)
	near(t, "what they leave bare", 1-Cover(both.Layers()),
		(1-Cover(one.Layers()))*(1-Cover(other.Layers())), 1e-12)
}

// TestNoMoreFoamLiesThanTheFullest
//
//	tests: Foam.Plus, Foam.Made
//	behaviour: foam over the most that lies runs off, each kind by its share
//	anti-test of: TestLayersOfFoamAdd
//	added: 2026-12-23
func TestNoMoreFoamLiesThanTheFullest(t *testing.T) {
	deep := Foam{Brief: 3, Lasting: 1}.Plus(Foam{Brief: 3, Lasting: 1})
	near(t, "the layers", deep.Layers(), Fullest, 1e-12)
	near(t, "the lasting kind", deep.Lasting, 1, 1e-12)
	near(t, "foam made without end", Foam{}.Made(100).Layers(), Fullest,
		1e-12)
}

// TestFreshFoamIsNotOld
//
//	tests: Foam.Old
//	behaviour: fresh foam is of no age, nor is no foam, and it only grows older
//	anti-test of: TestWhatIsLeftAtLastIsOld
//	added: 2026-12-23
func TestFreshFoamIsNotOld(t *testing.T) {
	near(t, "fresh foam", Foam{}.Made(2).Old(), 0, 1e-6)
	near(t, "no foam", Foam{}.Old(), 0, 0)
	before := 0.0
	for seconds := 1.0; seconds < 40; seconds++ {
		old := Foam{}.Made(1).Times(Left(seconds, 1)).Old()
		if !(old > before) {
			t.Fatalf("at %g s it is %g old, and was %g", seconds, old, before)
		}
		before = old
	}
}

// TestWhatIsLeftAtLastIsOld
//
//	tests: Foam.Old
//	behaviour: where only the kind that stays is left the foam is old
//	anti-test of: TestFreshFoamIsNotOld
//	added: 2026-12-23
func TestWhatIsLeftAtLastIsOld(t *testing.T) {
	near(t, "what stays", Foam{Lasting: 0.01}.Old(), 1, 1e-12)
	near(t, "foam a minute old", Foam{}.Made(1).Times(Left(60, 1)).Old(), 1,
		1e-3)
}
