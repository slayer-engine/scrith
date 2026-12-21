package assess_test

import (
	"context"
	"errors"
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/assess/mocks"
	"github.com/slayer-engine/scrith/maths"
)

// TestSeverityStringMapsKnownLevels
//
//	tests: Severity.String
//	behaviour: known severity levels format to their canonical lowercase names
//	added: 2026-12-12
func TestSeverityStringMapsKnownLevels(t *testing.T) {
	cases := []struct {
		sev  assess.Severity
		want string
	}{
		{assess.SeverityOK, "ok"},
		{assess.SeverityAdvisory, "advisory"},
		{assess.SeverityWarning, "warning"},
		{assess.SeverityViolation, "violation"},
	}
	for _, tc := range cases {
		if got := tc.sev.String(); got != tc.want {
			t.Fatalf("Severity(%d).String() = %q, want %q", tc.sev, got, tc.want)
		}
	}
}

// TestSeverityStringUnknownFallback
//
//	tests: Severity.String
//	behaviour: an out-of-range severity falls back to unknown instead of panicking
//	anti-test of: TestSeverityStringMapsKnownLevels
//	added: 2026-12-12
func TestSeverityStringUnknownFallback(t *testing.T) {
	if got := assess.Severity(99).String(); got != "unknown" {
		t.Fatalf("Severity(99).String() = %q, want unknown", got)
	}
}

// TestPointRegionBuildsCenteredBoxAndOverlaps
//
//	tests: PointRegion, Region.Overlaps, BoxOverlaps
//	behaviour: a positive half-extent builds a centred box that overlaps an intersecting box
//	added: 2026-12-12
func TestPointRegionBuildsCenteredBoxAndOverlaps(t *testing.T) {
	focus := maths.Vec{X: 1, Y: 2, Z: 3}
	reg := assess.PointRegion(focus, 0.5)
	if reg.Focus != focus {
		t.Fatalf("Focus = %v, want %v", reg.Focus, focus)
	}
	wantMin := maths.Vec{X: 0.5, Y: 1.5, Z: 2.5}
	wantMax := maths.Vec{X: 1.5, Y: 2.5, Z: 3.5}
	if reg.Area.Min != wantMin || reg.Area.Max != wantMax {
		t.Fatalf("Area = %v, want [%v, %v]", reg.Area, wantMin, wantMax)
	}
	touching := maths.Box{
		Min: maths.Vec{X: 1.5, Y: 2.0, Z: 3.0},
		Max: maths.Vec{X: 2.0, Y: 3.0, Z: 4.0},
	}
	if !reg.Overlaps(touching) {
		t.Fatal("expected touching box to overlap region")
	}
}

// TestPointRegionClampsInvalidHalfExtentAndRejectsDisjoint
//
//	tests: PointRegion, Region.Overlaps, BoxOverlaps
//	behaviour: negative or non-finite half-extents clamp to a point box that rejects disjoint areas
//	anti-test of: TestPointRegionBuildsCenteredBoxAndOverlaps
//	added: 2026-12-12
func TestPointRegionClampsInvalidHalfExtentAndRejectsDisjoint(t *testing.T) {
	focus := maths.Vec{X: 1, Y: 2, Z: 3}
	for _, bad := range []float64{-0.2, math.NaN(), math.Inf(1)} {
		reg := assess.PointRegion(focus, bad)
		if reg.Area.Min != focus || reg.Area.Max != focus {
			t.Fatalf("PointRegion(%v) Area = %v, want zero-extent at focus", bad, reg.Area)
		}
		far := maths.Box{
			Min: maths.Vec{X: 5, Y: 5, Z: 5},
			Max: maths.Vec{X: 6, Y: 6, Z: 6},
		}
		if reg.Overlaps(far) {
			t.Fatal("disjoint box should not overlap clamped region")
		}
	}
}

// TestMeasurementViolatedDetectsOutOfBounds
//
//	tests: Measurement.Violated
//	behaviour: measurements below a minimum limit or above a maximum limit report violated
//	added: 2026-12-12
func TestMeasurementViolatedDetectsOutOfBounds(t *testing.T) {
	minBad := assess.Measurement{Quantity: "bend-radius", Unit: "m", Measured: 0.002, Limit: 0.005, Minimum: true}
	maxBad := assess.Measurement{Quantity: "seam-step", Unit: "m", Measured: 0.004, Limit: 0.001, Minimum: false}
	if !minBad.Violated() {
		t.Fatal("expected minimum-limit violation")
	}
	if !maxBad.Violated() {
		t.Fatal("expected maximum-limit violation")
	}
}

// TestMeasurementViolatedAcceptsWithinLimitAndEmpty
//
//	tests: Measurement.Violated
//	behaviour: empty measurements and values within their minimum or maximum bounds are not violated
//	anti-test of: TestMeasurementViolatedDetectsOutOfBounds
//	added: 2026-12-12
func TestMeasurementViolatedAcceptsWithinLimitAndEmpty(t *testing.T) {
	if (assess.Measurement{Measured: 99, Limit: 1}).Violated() {
		t.Fatal("zero-quantity measurement must not report violated")
	}
	minOK := assess.Measurement{Quantity: "bend-radius", Unit: "m", Measured: 0.006, Limit: 0.005, Minimum: true}
	maxOK := assess.Measurement{Quantity: "seam-step", Unit: "m", Measured: 0.001, Limit: 0.002, Minimum: false}
	if minOK.Violated() || maxOK.Violated() {
		t.Fatal("within-limit measurements must not report violated")
	}
}

// TestNewCriterionWrapsFunction
//
//	tests: NewCriterion
//	behaviour: a valid id and callback produce a Criterion that exposes its id and runs on Assess
//	added: 2026-12-12
func TestNewCriterionWrapsFunction(t *testing.T) {
	ctrl := gomock.NewController(t)
	subj := mocks.NewMockSubject(ctrl)

	c, err := assess.NewCriterion("demo.check", func(_ context.Context, s assess.Subject) ([]assess.Finding, error) {
		if s != subj {
			t.Fatal("unexpected subject passed to criterion")
		}
		return []assess.Finding{{Code: "demo.ok", Severity: assess.SeverityOK}}, nil
	})
	if err != nil {
		t.Fatalf("NewCriterion failed: %v", err)
	}
	if c.ID() != "demo.check" {
		t.Fatalf("ID() = %q, want demo.check", c.ID())
	}
	got, err := c.Assess(context.Background(), subj)
	if err != nil || len(got) != 1 || got[0].Code != "demo.ok" {
		t.Fatalf("Assess = (%v, %v), want 1 finding", got, err)
	}
}

// TestNewCriterionRefusesEmptyIDOrNilFunc
//
//	tests: NewCriterion
//	behaviour: empty criterion ids and nil callbacks are refused with ErrInvalidCriterion
//	anti-test of: TestNewCriterionWrapsFunction
//	added: 2026-12-12
func TestNewCriterionRefusesEmptyIDOrNilFunc(t *testing.T) {
	if _, err := assess.NewCriterion("", func(context.Context, assess.Subject) ([]assess.Finding, error) {
		return nil, nil
	}); !errors.Is(err, assess.ErrInvalidCriterion) {
		t.Fatalf("empty id error = %v, want ErrInvalidCriterion", err)
	}
	if _, err := assess.NewCriterion("demo", nil); !errors.Is(err, assess.ErrInvalidCriterion) {
		t.Fatalf("nil fn error = %v, want ErrInvalidCriterion", err)
	}
}

// TestReportOrdersDeterministicallyAndFiltersByRegion
//
//	tests: NewReport, Report.Family, Report.Subject, Report.Pass, Report.Findings, Report.Violations, Report.FindingsIn, Report.HasViolations, Report.HasWarnings, Report.HasAdvisories
//	behaviour: reports sort findings by severity descending then path, code, message and filter by area
//	added: 2026-12-12
func TestReportOrdersDeterministicallyAndFiltersByRegion(t *testing.T) {
	in := []assess.Finding{
		{Code: "b.adv", Severity: assess.SeverityAdvisory, PartPath: "part-b", Region: assess.PointRegion(maths.Vec{X: 10}, 0.1), Message: "m2"},
		{Code: "a.warn", Severity: assess.SeverityWarning, PartPath: "part-a", Region: assess.PointRegion(maths.Vec{X: 0}, 0.2), Message: "m2"},
		{Code: "a.warn", Severity: assess.SeverityWarning, PartPath: "part-a", Region: assess.PointRegion(maths.Vec{X: 0}, 0.2), Message: "m1"},
		{Code: "z.vio", Severity: assess.SeverityViolation, PartPath: "part-z", Region: assess.PointRegion(maths.Vec{X: 1}, 0.2), Message: "z"},
		{Code: "a.vio", Severity: assess.SeverityViolation, PartPath: "part-a", Region: assess.PointRegion(maths.Vec{X: 0}, 0.2), Message: "a"},
		{Code: "b.vio", Severity: assess.SeverityViolation, PartPath: "part-a", Region: assess.PointRegion(maths.Vec{X: 0}, 0.2), Message: "b"},
	}
	rep := assess.NewReport("vehicle-coachwork", "bnr32", 2, in)
	if rep.Family() != "vehicle-coachwork" || rep.Subject() != "bnr32" || rep.Pass() != 2 {
		t.Fatalf("metadata = (%q, %q, %d)", rep.Family(), rep.Subject(), rep.Pass())
	}
	if rep.OK() || !rep.HasViolations() || !rep.HasWarnings() || !rep.HasAdvisories() {
		t.Fatal("expected report to have violations, warnings, and advisories and not be OK")
	}
	all := rep.Findings()
	if len(all) != 6 || all[0].Code != "a.vio" || all[1].Code != "b.vio" || all[2].Code != "z.vio" ||
		all[3].Message != "m1" || all[4].Message != "m2" || all[5].Code != "b.adv" {
		t.Fatalf("unexpected sort order: %+v", all)
	}
	// Mutating returned slice must not mutate report.
	all[0].Code = "mutated"
	if rep.Findings()[0].Code != "a.vio" {
		t.Fatal("Findings must return a defensive copy")
	}
	vios := rep.Violations()
	if len(vios) != 3 {
		t.Fatalf("Violations len = %d, want 3", len(vios))
	}
	nearOrigin := maths.Box{Min: maths.Vec{X: -0.5, Y: -0.5, Z: -0.5}, Max: maths.Vec{X: 0.5, Y: 0.5, Z: 0.5}}
	inArea := rep.FindingsIn(nearOrigin)
	if len(inArea) != 4 {
		t.Fatalf("FindingsIn(nearOrigin) len = %d, want 4", len(inArea))
	}
}

// TestReportOKWithOnlyAdvisoriesAndEmptyArea
//
//	tests: NewReport, Report.OK, Report.HasViolations, Report.HasWarnings, Report.HasAdvisories, Report.Violations, Report.FindingsIn
//	behaviour: a report with only advisory findings is OK and returns empty slices for violations or distant boxes
//	anti-test of: TestReportOrdersDeterministicallyAndFiltersByRegion
//	added: 2026-12-12
func TestReportOKWithOnlyAdvisoriesAndEmptyArea(t *testing.T) {
	rep := assess.NewReport("rig", "arm", 1, []assess.Finding{
		{Code: "hint", Severity: assess.SeverityAdvisory, PartPath: "elbow", Region: assess.PointRegion(maths.Vec{}, 0.1)},
	})
	if !rep.OK() || rep.HasViolations() || rep.HasWarnings() || !rep.HasAdvisories() {
		t.Fatal("advisory-only report must be OK with no violations or warnings")
	}
	if len(rep.Violations()) != 0 {
		t.Fatal("expected zero violations")
	}
	if len(rep.FindingsIn(maths.Box{Min: maths.Vec{X: 50}, Max: maths.Vec{X: 60}})) != 0 {
		t.Fatal("expected zero findings in distant area")
	}
	clean := assess.NewReport("rig", "arm", 2, nil)
	if clean.HasAdvisories() || !clean.OK() {
		t.Fatal("empty report must be OK with no advisories")
	}
}

// TestReportDeltaMeasuresImprovement
//
//	tests: Report.Delta, Progress.Improved
//	behaviour: resolving findings with zero regressions yields Improved true and ignores OK entries
//	added: 2026-12-12
func TestReportDeltaMeasuresImprovement(t *testing.T) {
	prev := assess.NewReport("vehicle", "r32", 1, []assess.Finding{
		{Code: "ok.info", Severity: assess.SeverityOK, PartPath: "body"},
		{Code: "warp.sharp", Severity: assess.SeverityWarning, PartPath: "fender"},
		{Code: "warp.seam", Severity: assess.SeverityViolation, PartPath: "bumper"},
	})
	curr := assess.NewReport("vehicle", "r32", 2, []assess.Finding{
		{Code: "ok.info", Severity: assess.SeverityOK, PartPath: "body"},
		{Code: "warp.sharp", Severity: assess.SeverityWarning, PartPath: "fender"},
	})
	delta := curr.Delta(prev)
	if delta.Resolved != 1 || delta.Remaining != 1 || delta.Regressed != 0 || !delta.Improved() {
		t.Fatalf("Delta = %+v, want Resolved=1 Remaining=1 Regressed=0 Improved=true", delta)
	}
}

// TestReportDeltaFlagsRegressions
//
//	tests: Report.Delta, Progress.Improved
//	behaviour: adding a new finding or duplicating an existing one records regressions and Improved false
//	anti-test of: TestReportDeltaMeasuresImprovement
//	added: 2026-12-12
func TestReportDeltaFlagsRegressions(t *testing.T) {
	prev := assess.NewReport("vehicle", "r32", 1, []assess.Finding{
		{Code: "warp.sharp", Severity: assess.SeverityWarning, PartPath: "fender"},
	})
	curr := assess.NewReport("vehicle", "r32", 2, []assess.Finding{
		{Code: "warp.sharp", Severity: assess.SeverityWarning, PartPath: "fender"},
		{Code: "warp.sharp", Severity: assess.SeverityWarning, PartPath: "fender"},
		{Code: "warp.envelope", Severity: assess.SeverityViolation, PartPath: "wheel"},
	})
	delta := curr.Delta(prev)
	if delta.Resolved != 0 || delta.Remaining != 1 || delta.Regressed != 2 || delta.Improved() {
		t.Fatalf("Delta = %+v, want Resolved=0 Remaining=1 Regressed=2 Improved=false", delta)
	}
}

// TestSuiteRunsMockCriteriaAndExtendsImmutably
//
//	tests: NewSuite, Suite.Family, Suite.Criteria, Suite.With, Suite.Assess, Suite.AssessPass
//	behaviour: a suite runs all criteria against a subject via generated mocks and With returns a new suite
//	added: 2026-12-12
func TestSuiteRunsMockCriteriaAndExtendsImmutably(t *testing.T) {
	ctrl := gomock.NewController(t)
	subj := mocks.NewMockSubject(ctrl)
	c1 := mocks.NewMockCriterion(ctrl)
	c2 := mocks.NewMockCriterion(ctrl)

	subj.EXPECT().Name().Return("bnr32-rear")
	c1.EXPECT().Assess(gomock.Any(), subj).Return([]assess.Finding{
		{Code: "c1.warn", Severity: assess.SeverityWarning, PartPath: "fender"},
	}, nil)
	c2.EXPECT().Assess(gomock.Any(), subj).Return([]assess.Finding{
		{Code: "c2.vio", Severity: assess.SeverityViolation, PartPath: "lamp"},
	}, nil)

	base, err := assess.NewSuite("vehicle-coachwork", c1)
	if err != nil {
		t.Fatalf("NewSuite failed: %v", err)
	}
	extended, err := base.With(c2)
	if err != nil {
		t.Fatalf("With failed: %v", err)
	}
	if base.Family() != "vehicle-coachwork" || len(base.Criteria()) != 1 || len(extended.Criteria()) != 2 {
		t.Fatalf("suite criteria counts = (%d, %d), want (1, 2)", len(base.Criteria()), len(extended.Criteria()))
	}
	// Passing a nil context must default to context.Background().
	var nilCtx context.Context
	rep, err := extended.Assess(nilCtx, subj)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if rep.Pass() != 1 || rep.Subject() != "bnr32-rear" || len(rep.Findings()) != 2 {
		t.Fatalf("unexpected report: pass=%d subject=%q findings=%d", rep.Pass(), rep.Subject(), len(rep.Findings()))
	}
}

// TestSuiteRefusesInvalidInputsCancellationAndErrors
//
//	tests: NewSuite, Suite.With, Suite.AssessPass
//	behaviour: empty family, nil criteria, nil subject, cancelled contexts, and criterion errors are refused
//	anti-test of: TestSuiteRunsMockCriteriaAndExtendsImmutably
//	added: 2026-12-12
func TestSuiteRefusesInvalidInputsCancellationAndErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	subj := mocks.NewMockSubject(ctrl)
	c1 := mocks.NewMockCriterion(ctrl)
	c2 := mocks.NewMockCriterion(ctrl)

	if _, err := assess.NewSuite(""); !errors.Is(err, assess.ErrInvalidSuite) {
		t.Fatalf("empty family error = %v, want ErrInvalidSuite", err)
	}
	if _, err := assess.NewSuite("rig", nil); !errors.Is(err, assess.ErrInvalidSuite) {
		t.Fatalf("nil criterion error = %v, want ErrInvalidSuite", err)
	}
	base, err := assess.NewSuite("rig", c1)
	if err != nil {
		t.Fatalf("NewSuite failed: %v", err)
	}
	if _, err := base.With(nil); !errors.Is(err, assess.ErrInvalidSuite) {
		t.Fatalf("With(nil) error = %v, want ErrInvalidSuite", err)
	}
	if _, err := base.AssessPass(context.Background(), 1, nil); !errors.Is(err, assess.ErrNilSubject) {
		t.Fatalf("nil subject error = %v, want ErrNilSubject", err)
	}

	// Pre-cancelled context.
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := base.AssessPass(cancelled, 1, subj); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-cancelled error = %v, want context.Canceled", err)
	}

	// Mid-loop cancellation between c1 and c2.
	midCtx, midCancel := context.WithCancel(context.Background())
	c1.EXPECT().Assess(midCtx, subj).DoAndReturn(func(context.Context, assess.Subject) ([]assess.Finding, error) {
		midCancel()
		return nil, nil
	})
	two, err := base.With(c2)
	if err != nil {
		t.Fatalf("With(c2) failed: %v", err)
	}
	if _, err := two.AssessPass(midCtx, 2, subj); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-loop cancel error = %v, want context.Canceled", err)
	}

	// Criterion error propagation.
	boom := errors.New("probe boom")
	c1.EXPECT().ID().Return("c1.fail")
	c1.EXPECT().Assess(gomock.Any(), subj).Return(nil, boom)
	if _, err := base.AssessPass(context.Background(), 3, subj); !errors.Is(err, boom) {
		t.Fatalf("criterion error = %v, want wrapped boom", err)
	}
}
