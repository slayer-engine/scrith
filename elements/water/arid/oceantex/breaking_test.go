package oceantex

import "testing"

// TestBreakingRatioIsMcCowans
//
//	tests: package
//	behaviour: the ratio of breaking height to depth is McCowan's 0.78
//	added: 2026-12-09
func TestBreakingRatioIsMcCowans(t *testing.T) {
	if BreakingRatio != 0.78 {
		t.Fatalf("the breaking ratio is %g, want McCowan's 0.78",
			BreakingRatio)
	}
}

// TestBreakingRatioIsUnderOne
//
//	tests: package
//	behaviour: a wave never stands taller than the water it breaks in
//	anti-test of: TestBreakingRatioIsMcCowans
//	added: 2026-12-09
func TestBreakingRatioIsUnderOne(t *testing.T) {
	if !(BreakingRatio > 0 && BreakingRatio < 1) {
		t.Fatalf("a wave of %g of the depth stands taller than the water",
			BreakingRatio)
	}
}
