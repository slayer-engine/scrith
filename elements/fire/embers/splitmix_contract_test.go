package embers

import "testing"

// TestAnotherAttributeIsNotTheSplitMixSequence
//
//	tests: share
//	behaviour: attribute one of the same births differs from attribute nought's published values
//	anti-test of: TestEmberFinalizerMatchesThePublishedSplitMixSequence
//	added: 2026-12-10
//
// The salt separates the attributes.
func TestAnotherAttributeIsNotTheSplitMixSequence(t *testing.T) {
	for id := int64(1); id <= 8; id++ {
		if share(0, id, 1) == share(0, id, 0) {
			t.Fatalf("birth %d has the same share at attributes one and nought", id)
		}
	}
}

// TestEmberFinalizerMatchesThePublishedSplitMixSequence
//
//	tests: share
//	behaviour: at attribute nought the first eight births are the high 53 bits of SplitMix64's first eight outputs
//	added: 2026-11-09
//
// These are the high 53 bits of the first eight SplitMix64 outputs from
// state zero. At attribute zero, our birth IDs select those same states.
// The independent C producer is testdata/splitmix_reference.c; its source
// is Sebastiano Vigna's public-domain implementation:
// https://prng.di.unimi.it/splitmix.c
// The separate attribute salt is an authored rendering choice.
//
// The outputs are from state zero.
func TestEmberFinalizerMatchesThePublishedSplitMixSequence(t *testing.T) {
	expected := []uint64{
		0x1c4415072f63b9, 0xdcf13cd54372c, 0xd88ba3100128, 0x1f1177150e4990,
		0x367312d4a350e, 0xa7973e18e8fd4, 0x5905357c3e8a6, 0x18b082675922d5,
	}
	for i, want := range expected {
		birth := share(0, int64(i+1), 0)
		got := uint64(birth * (1 << 53))
		if got != want {
			t.Fatalf("birth %d high bits %#x, reference %#x", i+1, got, want)
		}
	}
}
