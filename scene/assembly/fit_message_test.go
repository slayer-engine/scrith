// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assembly

import (
	"testing"
)

// TestAFitRefusalSaysByHowMuch
//
//	tests: CheckReference, FitReport.FirstViolation
//	behaviour: a refused fit gives the value, what was allowed and by how much it misses
//	added: 2026-12-28
//
//	ft:id=scene.assembly.fit.refusal_says_how_much
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFitRefusalSaysByHowMuch(t *testing.T) {
	t.Parallel()
	fixed := Mate{Tolerance: FrameTolerance{MaxPosErrM: .01, MaxAngleRad: .1}}
	says(t, "too far", CheckReference(pair(put(1, 2, 3, 0), put(1, 2.0125, 3, 0), fixed)),
		"root/mate: position-error outside tolerance: 12.5 mm, at most 10 mm, 2.5 mm over")
	says(t, "too turned", CheckReference(pair(put(1, 2, 3, 0), put(1, 2, 3, .125), fixed)),
		"root/mate: rotation-error outside tolerance: 0.125 rad, at most 0.1 rad, 0.025 rad over")
	deep := Mate{Tolerance: fixed.Tolerance, EngagementM: .02}
	tight := CheckReference(pair(round(put(0, 0, 0, 0), Pin, .0101, 0, .05),
		round(put(0, 0, 0, 0), Bore, .01, 0, .05), deep))
	says(t, "tight", tight,
		"root/mate: radial-clearance outside tolerance: -0.1 mm, at least 0 mm, 0.1 mm short")
	out := ExportedMount{Name: "out", Child: MountRef{"leaf", "pin"},
		Expected: round(Mount{}, Pin, 1, 0, 4), Offset: put(0.003, 0.004, 0, 0).Frame}
	aside := &Assembly{Name: "root", Exported: []ExportedMount{out}, Children: []*Assembly{
		{Name: "leaf", Mounts: map[string]Mount{"pin": round(Mount{}, Pin, 1, 0, 4)}}}}
	says(t, "aside", CheckReference(aside), "root/out: cylindrical export offset must "+
		"preserve its axis: 5 mm aside and 0 rad tipped, at most 1e-05 mm and 1e-08 rad")
}
