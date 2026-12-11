//go:build darwin

package metal

import (
	"math"
	"testing"
)

// TestRegionOriginFitsTheNativeCoordinates
//
//	tests: regionOriginFits
//	behaviour: an origin and size whose far corner stays in the signed native coordinates fit, up to the last
//	added: 2026-11-22
//
// The cases are at the origin, inside, and at the last coordinate.
func TestRegionOriginFitsTheNativeCoordinates(t *testing.T) {
	for _, check := range [][4]int{
		{0, 0, 1, 1},
		{19, 23, 7, 5},
		{math.MaxInt32 - 1, math.MaxInt32 - 1, 1, 1},
	} {
		if !regionOriginFits(check[0], check[1], check[2], check[3]) {
			t.Errorf("origin (%d,%d), size %dx%d was refused", check[0], check[1], check[2], check[3])
		}
	}
}

// TestRegionOriginRefusesWhatLeavesTheNativeCoordinates
//
//	tests: regionOriginFits
//	behaviour: a negative origin, a far corner out of range or a size of nought or less is refused
//	anti-test of: TestRegionOriginFitsTheNativeCoordinates
//	added: 2026-11-22
//
// The range is the signed native coordinates.
func TestRegionOriginRefusesWhatLeavesTheNativeCoordinates(t *testing.T) {
	for _, check := range [][4]int{
		{-1, 0, 1, 1},
		{0, -1, 1, 1},
		{math.MaxInt32, 0, 2, 1},
		{0, math.MaxInt32, 1, 2},
		{0, 0, 0, 1},
		{0, 0, 1, -1},
	} {
		if regionOriginFits(check[0], check[1], check[2], check[3]) {
			t.Errorf("origin (%d,%d), size %dx%d was accepted", check[0], check[1], check[2], check[3])
		}
	}
}

// TestRegionBandsRefusesInvalidOriginBeforeOpeningAStream
//
//	tests: Kernel.RegionBandsSent
//	behaviour: a negative region origin is refused as a bad grid size before a stream opens; no consumer call
//	anti-test of: TestRegionBandsCarryGlobalCoordinatesIntoCompactRows
//	added: 2026-11-22
func TestRegionBandsRefusesInvalidOriginBeforeOpeningAStream(t *testing.T) {
	kernel := &Kernel{}
	called := false
	err := kernel.RegionBandsSent(-1, 0, 1, 1, 1, 1, nil, nil,
		func(int, int, []float32) error { called = true; return nil })
	if err != errGridSize || called {
		t.Fatalf("invalid origin returned %v, callback called %v", err, called)
	}
}
