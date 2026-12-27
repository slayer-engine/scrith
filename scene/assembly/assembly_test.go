// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assembly

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestRotatingThrowFitFailures
//
//	tests: CheckReference, FitReport.FirstViolation
//	behaviour: a fat pin, reversed axis, short engagement or reused seat is each named as the violation
//	ft:id=scene.assembly.assembly.rotating_throw_fit_failures
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestRotatingThrowFitFailures(t *testing.T) {
	for _, tc := range []struct {
		name          string
		radius        float64
		angle, offset float64
		two           bool
		reason        string
	}{
		{name: "oversized pin", radius: .011, reason: "radial-clearance"},
		{name: "backwards axis", radius: .009, angle: math.Pi, reason: "axis-angle"},
		{name: "short engagement", radius: .009, offset: .009, reason: "axial-engagement"},
		{name: "duplicate seat", radius: .009, two: true, reason: "already assigned"},
		{name: "fits", radius: .009},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pin := Mount{Cylinder: &Cylinder{Role: Pin, RadiusM: tc.radius, SpanM: [2]float64{-.01, .01}},
				Frame: maths.NewSubspace(maths.V(0, 0, tc.offset), maths.Rotation(maths.XAxis, tc.angle), 1)}
			bore := Mount{Cylinder: &Cylinder{Role: Bore, RadiusM: .01, SpanM: [2]float64{-.01, .01}}}
			crank := &Assembly{Name: "crank", Mounts: map[string]Mount{"seat": pin}}
			rod := &Assembly{Name: "rod-a", Mounts: map[string]Mount{"eye": bore}}
			mate := Mate{Name: "primary", A: MountRef{"crank", "seat"}, B: MountRef{"rod-a", "eye"},
				Tolerance: FrameTolerance{.001, .001}, EngagementM: .019}
			root := &Assembly{Name: "throw", Children: []*Assembly{crank, rod}, Mates: []Mate{mate}}
			if tc.two {
				root.Children = append(root.Children, &Assembly{Name: "rod-b", Mounts: rod.Mounts})
				mate.Name, mate.B.Child = "secondary", "rod-b"
				root.Mates = append(root.Mates, mate)
			}
			report := CheckReference(root)
			if got := report.FirstViolation(); (tc.reason == "" && got != "") ||
				(tc.reason != "" && !strings.Contains(got, tc.reason)) {
				t.Fatalf("reason %q, want %q, report %+v", got, tc.reason, report)
			}
		})
	}
}

// TestRotatingThrowExportChecksMeasuredRadius
//
//	tests: CheckReference
//	behaviour: an exported bore 1 mm under its expected radius is a violation, past a 0.1 mm limit
//	ft:id=scene.assembly.assembly.rotating_throw_export_checks_measured_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestRotatingThrowExportChecksMeasuredRadius(t *testing.T) {
	bore := Mount{Cylinder: &Cylinder{Role: Bore, RadiusM: .009, SpanM: [2]float64{-.01, .01}}}
	expected := Mount{Cylinder: &Cylinder{Role: Bore, RadiusM: .010, SpanM: bore.Cylinder.SpanM}}
	node := &Assembly{Name: "assembly", Children: []*Assembly{{Name: "leaf", Mounts: map[string]Mount{"eye": bore}}},
		Exported: []ExportedMount{{Name: "seat", Child: MountRef{"leaf", "eye"}, Expected: expected,
			Tolerance: Tolerance{RadiusTolM: .0001}}}}
	issue := CheckReference(node).Issues[0]
	if issue.Status != FitViolation {
		t.Fatalf("mismatched export passed: %+v", issue)
	}
	var comparison FitComparison
	for _, check := range issue.Comparisons {
		if check.Quantity == "radius-error" {
			comparison = check
		}
	}
	if math.Abs(comparison.Measured-.001) > 1e-12 || comparison.Limit != .0001 || comparison.Minimum {
		t.Fatalf("wrong radius evidence: %+v", comparison)
	}
}
