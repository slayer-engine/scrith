package medium

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// clearCloudOrigin is the middle of space.
func clearCloudOrigin() maths.Vec { return maths.V(nought, nought, nought) }

// TestClearCloudRequiresFiniteBoundedDensityField
//
//	tests: NewClearCloud
//	behaviour: a missing field, one of no finite bounds and one too wide are refused
//	anti-test of: TestAMadeClearCloudIsNotRefused
//	added: 2026-11-18
//
// A missing field, a field of no finite bounds and one wider than the
// explicit maximum are refused, and a field it takes leaves the density as
// it was.
func TestClearCloudRequiresFiniteBoundedDensityField(t *testing.T) {
	if _, err := NewClearCloud(nil); err == nil {
		t.Fatal("nil field accepted")
	}
	endless := Puff{Radius: math.Inf(unity), Thick: unity}
	if _, err := NewClearCloud(endless); err == nil {
		t.Fatal("nonfinite bounds accepted")
	}
	wide := Puff{Radius: chosen.clearCloudWidth, Thick: unity}
	if _, err := NewClearCloud(wide); err == nil {
		t.Fatal("field wider than the explicit maximum accepted")
	}
	field := Puff{Radius: picked(t, "clear-cloud-field-radius"),
		Thick: picked(t, "clear-cloud-field-thick")}
	cloud, err := NewClearCloud(field)
	if err != nil {
		t.Fatal(err)
	}
	outside := maths.V(picked(t, "clear-cloud-outside-reach"), nought, nought)
	if cloud.Density(clearCloudOrigin()) != field.Thick ||
		cloud.Density(outside) != nought {
		t.Fatal("wrapper changed the density field")
	}
}

// overlaid is what the CPU's mixed transport asks a medium: whether it opts
// in to being clear, by carrying the marker.
type overlaid interface{ ClearMediumOverlay() }

// TestClearCloudCarriesTheMixedMediumMarker
//
//	tests: ClearCloud.ClearMediumOverlay
//	behaviour: a clear cloud carries the opt-in marker, and calling it leaves its density the same
//	anti-test of: TestClearCloudRequiresFiniteBoundedDensityField
//	added: 2026-12-10
//
// Calling the marker changes nothing: the cloud's density is the same after.
func TestClearCloudCarriesTheMixedMediumMarker(t *testing.T) {
	field := Puff{Radius: picked(t, "clear-cloud-field-radius"),
		Thick: picked(t, "clear-cloud-field-thick")}
	cloud, err := NewClearCloud(field)
	if err != nil {
		t.Fatal(err)
	}
	marked, ok := any(cloud).(overlaid)
	if !ok {
		t.Fatal("cloud did not carry explicit mixed-medium opt-in")
	}
	before := cloud.Density(clearCloudOrigin())
	marked.ClearMediumOverlay()
	cloud.ClearMediumOverlay()
	if after := cloud.Density(clearCloudOrigin()); after != before {
		t.Errorf("the marker changed the density from %g to %g", before,
			after)
	}
}

// TestAPlainMediumDoesNotCarryTheMixedMediumMarker
//
//	tests: ClearCloud.ClearMediumOverlay
//	behaviour: a puff, not wrapped in a clear cloud, does not opt in to the mixed transport
//	anti-test of: TestClearCloudCarriesTheMixedMediumMarker
//	added: 2026-12-10
//
// A puff opts in to nothing: it is not the CPU's mixed transport.
func TestAPlainMediumDoesNotCarryTheMixedMediumMarker(t *testing.T) {
	puff := Puff{Radius: picked(t, "clear-cloud-field-radius"),
		Thick: picked(t, "clear-cloud-field-thick")}
	if _, ok := any(puff).(overlaid); ok {
		t.Fatal("a plain puff opts in to mixed transport")
	}
}
