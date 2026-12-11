package thing

import "testing"

// TestWakeFoamAuthoredWithNoCoverageGivesNone
//
//	tests: WakeFoamResponse.At
//	behaviour: foam authored in all but coverage gives none anywhere
//	anti-test of: TestWakeFoamMaximumCoverageAndDisabledDefault
//	added: 2026-12-10
//
// Foam authored at a coverage has somewhere an occupied patch; the same
// foam with the coverage left at nought has none, though everything else
// about it is authored.
func TestWakeFoamAuthoredWithNoCoverageGivesNone(t *testing.T) {
	foam := wakeFoamAuthored(t)
	foam.Band = wakeFoamPick(t, "band")
	bound := wakeFoamPick(t, "coverage")
	if most := wakeFoamScan(t, foam, bound); most != nought {
		t.Errorf("foam of no coverage gives %g somewhere", most)
	}
}
