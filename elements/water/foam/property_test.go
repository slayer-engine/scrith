package foam

import (
	"math"
	"testing"

	"pgregory.net/rapid"
)

// anyFoam draws foam, of either kind no more than the fullest.
func anyFoam(t *rapid.T, name string) Foam {
	layers := rapid.Float64Range(0, Fullest)
	return Foam{Brief: layers.Draw(t, name+", the brief kind"),
		Lasting: layers.Draw(t, name+", the lasting kind")}
}

// TestAnyFoamComesBackOutOfItsWord
//
//	tests: Foam.Word, FromWord
//	behaviour: each channel rounds within half a step and repacking reproduces the word
//	anti-test of: TestAnyTwoLotsLieNoThickerThanTheFullest
//	added: 2026-12-24
func TestAnyFoamComesBackOutOfItsWord(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		lies := anyFoam(t, "foam")
		got := FromWord(lies.Word())
		if !(math.Abs(got.Brief-lies.Brief) <= word/2+1e-12 &&
			math.Abs(got.Lasting-lies.Lasting) <= word/2+1e-12) {
			t.Errorf("%+v comes back as %+v", lies, got)
		}
		if got.Word() != lies.Word() {
			t.Errorf("%+v is held as %x, and then as %x", lies, lies.Word(),
				got.Word())
		}
	})
}

// TestAnyTwoLotsLieNoThickerThanTheFullest
//
//	tests: Foam.Plus
//	behaviour: foam addition saturates symmetrically and excess drains in proportion to each kind
//	anti-test of: TestAnyFoamComesBackOutOfItsWord
//	added: 2026-12-24
func TestAnyTwoLotsLieNoThickerThanTheFullest(t *testing.T) {
	const near = 1e-12
	rapid.Check(t, func(t *rapid.T) {
		one, other := anyFoam(t, "one"), anyFoam(t, "the other")
		both, all := one.Plus(other), one.Layers()+other.Layers()
		if !(math.Abs(both.Layers()-math.Min(all, Fullest)) <= near) ||
			!(math.Abs(both.Brief*all-(one.Brief+other.Brief)*
				both.Layers()) <= near*Fullest*all) {
			t.Errorf("%+v and %+v are %+v", one, other, both)
		}
		if turned := other.Plus(one); turned != both {
			t.Errorf("%+v and %+v are %+v, and the other way about %+v", one,
				other, both, turned)
		}
	})
}
