package plume

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/elements/fire/flame"
	"github.com/slayer-engine/scrith/maths"
)

// TestNoSmokeIsOutsideTheColumnsHeights
//
//	tests: Column.Density
//	behaviour: a point below where the soot rises or above the top has no soot
//	added: 2026-12-10
func TestNoSmokeIsOutsideTheColumnsHeights(t *testing.T) {
	column := megawattPlume(t)
	if got := column.Density(maths.V(0, column.rises-1, 0)); got != 0 {
		t.Errorf("below the rise: %g", got)
	}
	if got := column.Density(maths.V(0, column.fire.Top+1, 0)); got != 0 {
		t.Errorf("above the top: %g", got)
	}
}

// TestSmokeInsideTheColumnHasSoot
//
//	tests: Column.Density
//	behaviour: a point in the middle of the column has soot
//	anti-test of: TestNoSmokeIsOutsideTheColumnsHeights
//	added: 2026-12-10
func TestSmokeInsideTheColumnHasSoot(t *testing.T) {
	column := megawattPlume(t)
	middle := (column.rises + column.fire.Top) / 2
	if got := column.Density(maths.V(0, middle, 0)); !(got > 0) {
		t.Errorf("in the middle of the column: %g", got)
	}
}

// TestTheSmokesTintIsTheFlamesTilt
//
//	tests: Column.Tint
//	behaviour: the smoke is tinted as the flame's soot is
//	added: 2026-12-10
func TestTheSmokesTintIsTheFlamesTilt(t *testing.T) {
	if got := megawattPlume(t).Tint(); got != flame.Tilt() {
		t.Errorf("tint %v, tilt %v", got, flame.Tilt())
	}
}

// TestTheSmokesTintIsNotGrey
//
//	tests: Column.Tint
//	behaviour: soot meets blue more than red, so the smoke's tint is not flat grey
//	anti-test of: TestTheSmokesTintIsTheFlamesTilt
//	added: 2026-12-10
func TestTheSmokesTintIsNotGrey(t *testing.T) {
	if got := megawattPlume(t).Tint(); !(got.B > got.R) {
		t.Errorf("soot meets blue %g no more than red %g", got.B, got.R)
	}
}

// TestNoEddyCarriesSmokeOutsideTheColumnsHeights
//
//	tests: Column.Density, Column.Tick
//	behaviour: at a later time too, a point below the soot's rise or above the top has none, whatever the eddies
//	anti-test of: TestTheEddiesRollAboutTheMean
//	added: 2026-12-10
func TestNoEddyCarriesSmokeOutsideTheColumnsHeights(t *testing.T) {
	column := megawattPlume(t).Tick(7 * time.Second).(*Column)
	if got := column.Density(maths.V(0.4, column.rises-1, -0.3)); got != 0 {
		t.Errorf("below the rise at a later time: %g", got)
	}
	if got := column.Density(maths.V(0.4, column.fire.Top+1, -0.3)); got != 0 {
		t.Errorf("above the top at a later time: %g", got)
	}
}
