//go:build draw && darwin

package fuelbed

import (
	"bytes"
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// TestZeroTransportKeepsTheLegacyMetalParameterBlock
//
//	tests: NewMetalAdvected, Device.stepFunction
//	behaviour: a transport of nought encodes the same 32-byte parameter block and entry point the legacy solver had
//	added: 2026-11-09
func TestZeroTransportKeepsTheLegacyMetalParameterBlock(test *testing.T) {
	spec := failureSpec()
	legacy, err := NewMetal(spec)
	if errors.Is(err, metal.ErrNoDevice) {
		test.Skip(err)
	}
	if err != nil {
		test.Fatal(err)
	}
	defer legacy.Close()
	zero, err := NewMetalAdvected(spec, Transport{})
	if err != nil {
		test.Fatal(err)
	}
	defer zero.Close()
	if !bytes.Equal(legacy.params, zero.params) || len(zero.params) != 32 ||
		legacy.stepFunction() != zero.stepFunction() {
		test.Fatal("zero transport changed the legacy Metal ABI or entry point")
	}
}

// TestANonzeroTransportChangesTheMetalParameterBlock
//
//	tests: NewMetalAdvected, Device.stepFunction
//	behaviour: a transport of one east gives a parameter block and an entry point other than the legacy solver's
//	anti-test of: TestZeroTransportKeepsTheLegacyMetalParameterBlock
//	added: 2026-12-10
func TestANonzeroTransportChangesTheMetalParameterBlock(test *testing.T) {
	spec := failureSpec()
	legacy, err := NewMetal(spec)
	if errors.Is(err, metal.ErrNoDevice) {
		test.Skip(err)
	}
	if err != nil {
		test.Fatal(err)
	}
	defer legacy.Close()
	moving, err := NewMetalAdvected(spec, Transport{East: 1})
	if err != nil {
		test.Fatal(err)
	}
	defer moving.Close()
	if bytes.Equal(legacy.params, moving.params) || legacy.stepFunction() == moving.stepFunction() {
		test.Fatal("a moving transport kept the legacy Metal block or entry point")
	}
}

// TestRoundedTransportWithinFloat32IsTaken
//
//	tests: validRoundedTransport
//	behaviour: weights whose thermal sum and each encoded weight fit float32 are taken
//	added: 2026-11-09
func TestRoundedTransportWithinFloat32IsTaken(test *testing.T) {
	if err := validRoundedTransport(advectionWeights{centre: .5, west: .2, north: .3}); err != nil {
		test.Fatal(err)
	}
}

// TestRoundedTransportPastFloat32IsRefused
//
//	tests: validRoundedTransport
//	behaviour: weights that sum past one, or are negative, NaN or infinite, or burn two, are refused after rounding
//	anti-test of: TestRoundedTransportWithinFloat32IsTaken
//	added: 2026-12-10
func TestRoundedTransportPastFloat32IsRefused(test *testing.T) {
	for _, weights := range []advectionWeights{
		{centre: 1, west: .2}, {centre: -1}, {centre: math.NaN()},
		{centre: math.Inf(1)}, {centre: .5, burn: 2},
	} {
		if err := validRoundedTransport(weights); err == nil {
			test.Fatal("invalid encoded weights were accepted", weights)
		}
	}
}
