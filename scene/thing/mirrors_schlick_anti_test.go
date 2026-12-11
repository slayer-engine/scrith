package thing

import "testing"

// TestSplitsDiffersBetweenTheTwoSides
//
//	tests: Material.SplitsBetween
//	behaviour: past the critical angle inside glass all splits off; from air not
//	anti-test of: TestSplitsIsFresnelBySide
//	added: 2026-12-10
//
// The share of a transmitting surface is Fresnel's by the side the light
// arrives from: at the cosine of a half the light inside the glass is past
// the critical angle and all of it is mirrored, and the light from the
// air at that cosine is not.
func TestSplitsDiffersBetweenTheTwoSides(t *testing.T) {
	glass := mirrorsSchlickGlass(t)
	cosine := picked(t, "mirrors-schlick-half")
	inside := glass.SplitsBetween(cosine, relativeIndex(glass, true))
	outside := glass.SplitsBetween(cosine, relativeIndex(glass, false))
	if inside != unity {
		t.Errorf("from inside past the critical angle: share %v, want 1", inside)
	}
	if !(outside > nought && outside < unity) {
		t.Errorf("from the air at the same cosine: share %v, not partial",
			outside)
	}
}
