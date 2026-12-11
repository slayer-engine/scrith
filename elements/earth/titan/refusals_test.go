package titan

import (
	"errors"
	"testing"

	"github.com/janearc/celestial/grissom/mesh"
	"github.com/slayer-engine/scrith/elements/earth/titan/mocks"
	"go.uber.org/mock/gomock"
)

// TestASphereMapIsRefusedARasterThatCannotSayItsSpacing
//
//	tests: NewSphereMap
//	behaviour: a raster with no spacing at the equator is refused, naming the source
//	anti-test of: TestSphereMapAcceptsSpheresAndRefusesNone
//	added: 2026-12-10
//
// the refusal passes the raster's own words on.
func TestASphereMapIsRefusedARasterThatCannotSayItsSpacing(t *testing.T) {
	spacing := errors.New("no rows to measure")
	raster := mocks.NewMockSphere(gomock.NewController(t))
	raster.EXPECT().EquirectangularSphere().Return(6051000.0, true)
	raster.EXPECT().GroundSpacing(0.0).Return(0.0, 0.0, spacing)
	_, err := NewSphereMap(raster, "some-key")
	if !errors.Is(err, spacing) {
		t.Fatalf("got %v", err)
	}
}

// unsure is a flat map that has no height at its n-th reading, not an
// error: the map simply does not reach there.
type unsure struct {
	inner *chart
	at    int
	calls int
}

// Source is the inner map's.
func (u *unsure) Source() string { return u.inner.Source() }

// Finest is the inner map's.
func (u *unsure) Finest(at mesh.Point) float64 { return u.inner.Finest(at) }

// Height is the inner map's but at the chosen reading, where it is not
// known.
func (u *unsure) Height(at mesh.Point) (float64, bool, error) {
	u.calls++
	if u.calls == u.at {
		return 0, false, nil
	}
	return u.inner.Height(at)
}

// TestAMapThatMissesAnyReadingRefusesOrAnswers
//
//	tests: Ground.At
//	behaviour: a reading the map lacks is refused or answered without it, never a wrong height
//	anti-test of: TestAMapThatFailsAtAnyReadingFailsTheGround
//	added: 2026-12-10
func TestAMapThatMissesAnyReadingRefusesOrAnswers(t *testing.T) {
	probe := &unsure{inner: &chart{finest: 100, relief: 300, share: 0.6}}
	at := spot(t, 12.3, 4.5)
	if _, err := ground(t, probe, 1).At(at, 20); err != nil {
		t.Fatal(err)
	}
	refused := 0
	for n := 1; n <= probe.calls; n++ {
		missing := &unsure{inner: &chart{finest: 100, relief: 300,
			share: 0.6}, at: n}
		if _, err := ground(t, missing, 1).At(at, 20); err != nil {
			if !errors.Is(err, errRefused) {
				t.Fatalf("reading %d gave %v", n, err)
			}
			refused++
		}
	}
	if refused == 0 {
		t.Error("no missing reading was refused")
	}
}

// TestNoSpreadIsMadeWhereTheMapShowedNoSpacing
//
//	tests: Ground.spread
//	behaviour: a corner with no spacing is spread by nothing, one with spacing by something
//	anti-test of: TestGroundMadeFromCornersWithNoSpacingAddsNothing
//	added: 2026-12-10
//
// a corner with spacing and a difference is spread by something.
func TestNoSpreadIsMadeWhereTheMapShowedNoSpacing(t *testing.T) {
	world := ground(t, &chart{finest: 100, relief: 300, share: 0.6}, 1)
	if got := world.spread(corner{}, 3); got != 0 {
		t.Errorf("a corner of no spacing spread by %g", got)
	}
	near := corner{spacing: 100, differs: 20, hurst: 0.7}
	if got := world.spread(near, 3); !(got > 0) {
		t.Errorf("a corner of spacing and difference spread by %g", got)
	}
}
