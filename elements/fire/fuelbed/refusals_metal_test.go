//go:build draw && darwin

package fuelbed

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// TestMetalAdvectionRefusesATransportThatIsNotANumber
//
//	tests: NewMetalAdvected
//	behaviour: a transport of NaN is refused before a device is opened
//	anti-test of: TestMetalAdvectionMatchesTheIndependentTransportWitnesses
//	added: 2026-12-10
func TestMetalAdvectionRefusesATransportThatIsNotANumber(t *testing.T) {
	device, err := NewMetalAdvected(failureSpec(), Transport{East: math.NaN()})
	if device != nil || err == nil {
		t.Errorf("a transport of NaN gave %v, %v", device, err)
	}
}

// TestMetalAdvectionRefusesAHeatYieldPastFloat32
//
//	tests: NewMetalAdvected, validMetalTransport
//	behaviour: a heat yield that float32 cannot hold is refused though each coefficient alone is representable
//	anti-test of: TestMetalAdvectionMatchesTheIndependentTransportWitnesses
//	added: 2026-12-10
func TestMetalAdvectionRefusesAHeatYieldPastFloat32(t *testing.T) {
	spec := failureSpec()
	spec.Heating = 3e38 // picked: float32's own range reaches 3.4e38
	if _, err := NewAdvected(spec, Transport{East: 1}); err != nil {
		t.Fatal("the bed should be valid on the CPU", err)
	}
	device, err := NewMetalAdvected(spec, Transport{East: 1})
	if device != nil || err == nil ||
		!strings.Contains(err.Error(), "thermal yield") {
		t.Errorf("a yield past float32 gave %v, %v", device, err)
	}
}

// TestMetalAdvectionReportsAStencilCompilationFailure
//
//	tests: NewMetalAdvected
//	behaviour: an advection stencil that does not compile is reported
//	anti-test of: TestMetalAdvectionMatchesTheIndependentTransportWitnesses
//	added: 2026-12-10
func TestMetalAdvectionReportsAStencilCompilationFailure(t *testing.T) {
	before := advectionStencil
	t.Cleanup(func() { advectionStencil = before })
	advectionStencil = "this is not Metal source"
	device, err := NewMetalAdvected(failureSpec(), Transport{East: 1})
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if device != nil || err == nil || !strings.Contains(err.Error(), "metal:") {
		t.Fatalf("bad stencil: %v %v", device, err)
	}
}
