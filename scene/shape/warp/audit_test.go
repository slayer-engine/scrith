package warp_test

import (
	"context"
	"errors"
	"iter"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/assess"
	assessmocks "github.com/slayer-engine/scrith/assess/mocks"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/shape/warp/mocks"
)

func mockSphereSolid(ctrl *gomock.Controller, center maths.Vec, radius float64) warp.Solid {
	s := mocks.NewMockSolid(ctrl)
	box := maths.Box{
		Min: center.Sub(maths.V(radius, radius, radius)),
		Max: center.Add(maths.V(radius, radius, radius)),
	}
	s.EXPECT().Bounds().Return(box).AnyTimes()
	s.EXPECT().Distance(gomock.Any()).DoAndReturn(func(p maths.Vec) float64 {
		return p.Sub(center).Len() - radius
	}).AnyTimes()
	s.EXPECT().Surface(gomock.Any()).DoAndReturn(func(p maths.Vec) warp.SurfaceSample {
		v := p.Sub(center)
		if v.Len() < 1e-9 {
			return warp.SurfaceSample{Normal: maths.ZAxis, Feature: "outer"}
		}
		return warp.SurfaceSample{Normal: v.Scale(1 / v.Len()), Feature: "outer"}
	}).AnyTimes()
	return s
}

func mockNonConvergingSolid(ctrl *gomock.Controller) warp.Solid {
	s := mocks.NewMockSolid(ctrl)
	s.EXPECT().Bounds().Return(maths.Box{
		Min: maths.V(-0.05, -0.05, -0.05),
		Max: maths.V(0.05, 0.05, 0.05),
	}).AnyTimes()
	s.EXPECT().Distance(gomock.Any()).Return(10.0).AnyTimes()
	s.EXPECT().Surface(gomock.Any()).Return(warp.SurfaceSample{Normal: maths.Vec{}, Feature: "outer"}).AnyTimes()
	return s
}

type brokenScroogeSubject struct {
	assess.Subject
}

func (b brokenScroogeSubject) Aggregate() scrooge.Aggregate {
	return scrooge.Aggregate{
		Box:   maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(1, 1, 1)},
		Grain: 0.1,
	}
}
func (brokenScroogeSubject) Coverage(float64) float64 { return 0.5 }
func (b brokenScroogeSubject) Detail(scrooge.Footprint) iter.Seq[scrooge.Node] {
	// Always yields a child even at huge footprint width, violating scrooge.Frugal.
	return func(yield func(scrooge.Node) bool) {
		yield(b)
	}
}

// TestSolidGroupSpatialLookupFindsImplicatedPart
//
//	tests: SolidGroup.Bounds, SolidGroup.PartsIn, SolidGroup.Part, SolidGroup.Subject, SolidGroup.Assess
//	behaviour: PartsIn returns only parts overlapping a finding region and Part looks up exact paths
//	added: 2026-12-12
func TestSolidGroupSpatialLookupFindsImplicatedPart(t *testing.T) {
	ctrl := gomock.NewController(t)
	left := mockSphereSolid(ctrl, maths.V(-1, 0, 0), 0.1)
	right := mockSphereSolid(ctrl, maths.V(1, 0, 0), 0.1)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "pair",
		Parts: []warp.PartSpec{
			{Name: "left", Mate: mate, Solid: left},
			{Name: "right", Mate: mate, Solid: right},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	if asm.Bounds().Min.X > -1.0 || asm.Bounds().Max.X < 1.0 {
		t.Fatalf("unexpected group bounds %v", asm.Bounds())
	}
	leftRegion := assess.PointRegion(maths.V(-1, 0, 0), 0.05).Area
	hits := asm.PartsIn(leftRegion)
	if len(hits) != 1 || hits[0].Path != "left" {
		t.Fatalf("PartsIn(left) = %+v, want [left]", hits)
	}
	sub := asm.Subject()
	if sub.Name() != "pair" || len(sub.PartsIn(leftRegion)) != 1 {
		t.Fatalf("Subject mismatch: name=%q partsIn=%d", sub.Name(), len(sub.PartsIn(leftRegion)))
	}
	p, ok := asm.Part("right")
	if !ok || p.Path != "right" {
		t.Fatalf("Part(right) = (%+v, %t), want found", p, ok)
	}
	ref, okRef := sub.Part("right")
	if !okRef || ref.Path != "right" {
		t.Fatalf("Subject.Part(right) = (%+v, %t), want found", ref, okRef)
	}
}

// TestSolidGroupSpatialLookupReturnsEmptyForDistantAreaAndMissingPath
//
//	tests: SolidGroup.PartsIn, SolidGroup.Part, SolidGroup.Subject
//	behaviour: distant bounding boxes return zero parts and unknown paths return not found
//	anti-test of: TestSolidGroupSpatialLookupFindsImplicatedPart
//	added: 2026-12-12
func TestSolidGroupSpatialLookupReturnsEmptyForDistantAreaAndMissingPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name:  "single",
		Parts: []warp.PartSpec{{Name: "ball", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.1)}},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	far := maths.Box{Min: maths.V(10, 10, 10), Max: maths.V(11, 11, 11)}
	if got := asm.PartsIn(far); len(got) != 0 {
		t.Fatalf("expected zero hits in far box, got %d", len(got))
	}
	if _, ok := asm.Part("missing"); ok {
		t.Fatal("expected missing part lookup to return false")
	}
	if _, ok := asm.Subject().Part("missing"); ok {
		t.Fatal("expected Subject.Part(missing) to return false")
	}
}

// TestSharpExteriorEdgeCriterionPassesSmoothSurface
//
//	tests: SharpExteriorEdgeCriterion, SolidGroup.Assess
//	behaviour: a curved exterior surface with bend radius above the minimum reports zero findings
//	added: 2026-12-12
func TestSharpExteriorEdgeCriterionPassesSmoothSurface(t *testing.T) {
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "smooth-body",
		Parts: []warp.PartSpec{
			{Name: "dome", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.08)},
			{Name: "distant", Mate: mate, Solid: mockNonConvergingSolid(ctrl)},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SharpExteriorEdgeCriterion(0.005, assess.SeverityWarning)
	if err != nil {
		t.Fatalf("SharpExteriorEdgeCriterion failed: %v", err)
	}
	suite, err := assess.NewSuite("vehicle-coachwork", crit)
	if err != nil {
		t.Fatalf("NewSuite failed: %v", err)
	}
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if !rep.OK() {
		t.Fatalf("expected smooth surface to pass, got %+v", rep.Findings())
	}

	// Non-warp parts in a generic Subject are cleanly ignored.
	generic := assessmocks.NewMockSubject(ctrl)
	generic.EXPECT().Parts().Return([]assess.PartRef{{Path: "other", Value: "not-a-placed-part"}})
	if f, err := crit.Assess(context.Background(), generic); err != nil || len(f) != 0 {
		t.Fatalf("expected non-warp part to be skipped cleanly, got (%v, %v)", f, err)
	}
}

// TestSharpExteriorEdgeCriterionFlagsSharpCreaseAndRefusesInvalidRadius
//
//	tests: SharpExteriorEdgeCriterion
//	behaviour: a sharp 90-degree exterior edge is flagged with its spatial region and invalid radii are refused
//	anti-test of: TestSharpExteriorEdgeCriterionPassesSmoothSurface
//	added: 2026-12-12
func TestSharpExteriorEdgeCriterionFlagsSharpCreaseAndRefusesInvalidRadius(t *testing.T) {
	if _, err := warp.SharpExteriorEdgeCriterion(0, assess.SeverityWarning); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("zero minRadiusM error = %v, want ErrInvalidAuditConfig", err)
	}
	sharpTube, err := warp.NewTube(warp.TubeSpec{
		Start:       maths.V(0, 0, -0.05),
		End:         maths.V(0, 0, 0.05),
		Up:          maths.Up,
		StartRadius: 0.04,
		EndRadius:   0.04,
		Ends:        warp.ClosedEnds,
	})
	if err != nil {
		t.Fatalf("NewTube failed: %v", err)
	}
	// Also exercise a solid whose tangent step fails to re-project cleanly.
	ctrl := gomock.NewController(t)
	halfSolid := mocks.NewMockSolid(ctrl)
	halfSolid.EXPECT().Bounds().Return(maths.Box{Min: maths.V(-0.02, -0.02, -0.02), Max: maths.V(0.02, 0.02, 0.02)}).AnyTimes()
	calls := 0
	halfSolid.EXPECT().Distance(gomock.Any()).DoAndReturn(func(p maths.Vec) float64 {
		calls++
		if calls == 1 {
			return 0 // first seed converges; tangent steps fail to converge
		}
		return 5
	}).AnyTimes()
	halfSolid.EXPECT().Surface(gomock.Any()).Return(warp.SurfaceSample{Normal: maths.Up}).AnyTimes()

	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "boxy-car",
		Parts: []warp.PartSpec{
			{Name: "sharp-fender", Mate: mate, Solid: sharpTube},
			{Name: "flaky-seed", Mate: mate, Solid: halfSolid},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SharpExteriorEdgeCriterion(0.01, assess.SeverityWarning)
	if err != nil {
		t.Fatalf("SharpExteriorEdgeCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if !rep.HasWarnings() {
		t.Fatalf("expected sharp edge warning, got %+v", rep.Findings())
	}
	f := rep.Findings()[0]
	if f.Code != "warp.sharp-exterior-edge" || f.PartPath != "sharp-fender" {
		t.Fatalf("unexpected finding %+v", f)
	}
	implicated := asm.PartsIn(f.Region.Area)
	if len(implicated) == 0 {
		t.Fatal("expected PartsIn(finding.Region.Area) to locate the sharp part")
	}
}

// TestSeamOverlapCriterionPassesSeparatedParts
//
//	tests: SeamOverlapCriterion
//	behaviour: disjoint or non-interpenetrating parts produce zero seam-overlap findings
//	added: 2026-12-12
func TestSeamOverlapCriterionPassesSeparatedParts(t *testing.T) {
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	// Two spheres whose AABBs overlap slightly at corners but solids do not intersect, plus one far sphere.
	sA := mockSphereSolid(ctrl, maths.V(0, 0, 0), 0.1)
	sB := mockSphereSolid(ctrl, maths.V(0.18, 0.18, 0), 0.1)
	sC := mockSphereSolid(ctrl, maths.V(2, 0, 0), 0.1)
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "clean-seams",
		Parts: []warp.PartSpec{
			{Name: "a", Mate: mate, Solid: sA},
			{Name: "b", Mate: mate, Solid: sB},
			{Name: "c", Mate: mate, Solid: sC},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SeamOverlapCriterion(0.002, assess.SeverityWarning)
	if err != nil {
		t.Fatalf("SeamOverlapCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil || !rep.OK() {
		t.Fatalf("expected zero seam overlaps, got (%+v, %v)", rep.Findings(), err)
	}

	// Non-warp PartRef entries are cleanly skipped in both outer and inner loops.
	generic := assessmocks.NewMockSubject(ctrl)
	generic.EXPECT().Parts().Return([]assess.PartRef{
		{Path: "nonwarp-1", Value: "plain"},
		{Path: "warp-1", Value: asm.Parts()[0]},
		{Path: "nonwarp-2", Value: 42},
	})
	if f, err := crit.Assess(context.Background(), generic); err != nil || len(f) != 0 {
		t.Fatalf("expected non-warp parts skipped cleanly, got (%v, %v)", f, err)
	}
}

// TestSeamOverlapCriterionFlagsInterpenetrationAndRefusesNegativeLimit
//
//	tests: SeamOverlapCriterion
//	behaviour: interpenetrating adjacent parts are flagged with overlap depth and negative limits are refused
//	anti-test of: TestSeamOverlapCriterionPassesSeparatedParts
//	added: 2026-12-12
func TestSeamOverlapCriterionFlagsInterpenetrationAndRefusesNegativeLimit(t *testing.T) {
	if _, err := warp.SeamOverlapCriterion(-0.001, assess.SeverityWarning); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("negative maxOverlapM error = %v, want ErrInvalidAuditConfig", err)
	}
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "clashing",
		Parts: []warp.PartSpec{
			{Name: "panel-a", Mate: mate, Solid: mockSphereSolid(ctrl, maths.V(0, 0, 0), 0.1)},
			{Name: "panel-b", Mate: mate, Solid: mockSphereSolid(ctrl, maths.V(0.05, 0, 0), 0.1)},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SeamOverlapCriterion(0.002, assess.SeverityViolation)
	if err != nil {
		t.Fatalf("SeamOverlapCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if !rep.HasViolations() || rep.Violations()[0].Code != "warp.seam-overlap" {
		t.Fatalf("expected warp.seam-overlap violation, got %+v", rep.Findings())
	}
	hits := asm.PartsIn(rep.Violations()[0].Region.Area)
	if len(hits) != 2 {
		t.Fatalf("expected both overlapping parts in problem area, got %d", len(hits))
	}
}

// TestEnvelopeCriterionPassesContainedPart
//
//	tests: EnvelopeCriterion
//	behaviour: a child part strictly within its container bounds plus margin yields zero findings
//	added: 2026-12-12
func TestEnvelopeCriterionPassesContainedPart(t *testing.T) {
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "wheel",
		Parts: []warp.PartSpec{
			{Name: "tire", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.3)},
			{Name: "spoke", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.2)},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.EnvelopeCriterion("tire", "spoke", 0.001)
	if err != nil {
		t.Fatalf("EnvelopeCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil || !rep.OK() {
		t.Fatalf("expected contained spoke to pass, got (%+v, %v)", rep.Findings(), err)
	}
}

// TestEnvelopeCriterionFlagsProtrusionMissingPartsAndBadConfig
//
//	tests: EnvelopeCriterion
//	behaviour: protruding or missing parts report violations and invalid envelope configs are refused
//	anti-test of: TestEnvelopeCriterionPassesContainedPart
//	added: 2026-12-12
func TestEnvelopeCriterionFlagsProtrusionMissingPartsAndBadConfig(t *testing.T) {
	if _, err := warp.EnvelopeCriterion("", "spoke", 0); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("empty container error = %v, want ErrInvalidAuditConfig", err)
	}
	if _, err := warp.EnvelopeCriterion("tire", "spoke", -0.1); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("negative margin error = %v, want ErrInvalidAuditConfig", err)
	}
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name: "proud-wheel",
		Parts: []warp.PartSpec{
			{Name: "tire", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.2)},
			{Name: "spoke", Mate: mate, Solid: mockSphereSolid(ctrl, maths.V(0, 0, 0.15), 0.15)},
		},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, _ := warp.EnvelopeCriterion("tire", "spoke", 0)
	missingContainer, _ := warp.EnvelopeCriterion("no-tire", "spoke", 0)
	missingTarget, _ := warp.EnvelopeCriterion("tire", "no-spoke", 0)
	suite, _ := assess.NewSuite("vehicle-coachwork", crit, missingContainer, missingTarget)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if len(rep.Violations()) != 3 {
		t.Fatalf("expected 3 violations (exceeded + 2 missing), got %+v", rep.Violations())
	}
}

// TestSeatOpennessCriterionPassesOpenSocket
//
//	tests: SeatOpennessCriterion
//	behaviour: an open hollow tube socket with solid walls and clear front passes SeatOpennessCriterion
//	added: 2026-12-12
func TestSeatOpennessCriterionPassesOpenSocket(t *testing.T) {
	socket, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(0, 0, -0.05),
		End:              maths.V(0, 0, 0),
		Up:               maths.Up,
		StartRadius:      0.04,
		EndRadius:        0.04,
		InnerStartRadius: 0.025,
		InnerEndRadius:   0.025,
		Ends:             warp.OpenEnds,
	})
	if err != nil {
		t.Fatalf("NewTube failed: %v", err)
	}
	mate, _ := warp.IdentityMate("lamp-seat")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name:  "rear-lamp",
		Parts: []warp.PartSpec{{Name: "housing", Mate: mate, Solid: socket}},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SeatOpennessCriterion([]warp.SeatProbeSpec{{
		Name:       "tail-lens",
		PartPath:   "housing",
		Frame:      mate,
		WallRadius: 0.032,
		Depth:      0.04,
	}})
	if err != nil {
		t.Fatalf("SeatOpennessCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil || !rep.OK() {
		t.Fatalf("expected open socket to pass, got (%+v, %v)", rep.Findings(), err)
	}

	// Non-warp part value is skipped cleanly.
	ctrl := gomock.NewController(t)
	generic := assessmocks.NewMockSubject(ctrl)
	generic.EXPECT().Part("housing").Return(assess.PartRef{Path: "housing", Value: "plain"}, true)
	if f, err := crit.Assess(context.Background(), generic); err != nil || len(f) != 0 {
		t.Fatalf("expected non-warp seat part skipped, got (%v, %v)", f, err)
	}
}

// TestSeatOpennessCriterionFlagsBlockedSocketMissingPartAndBadSpec
//
//	tests: SeatOpennessCriterion
//	behaviour: plugged sockets report seat-blocked, missing parts report part-missing, and invalid specs fail
//	anti-test of: TestSeatOpennessCriterionPassesOpenSocket
//	added: 2026-12-12
func TestSeatOpennessCriterionFlagsBlockedSocketMissingPartAndBadSpec(t *testing.T) {
	if _, err := warp.SeatOpennessCriterion(nil); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("empty probes error = %v, want ErrInvalidAuditConfig", err)
	}
	if _, err := warp.SeatOpennessCriterion([]warp.SeatProbeSpec{{Name: "bad"}}); !errors.Is(err, warp.ErrInvalidAuditConfig) {
		t.Fatalf("invalid probe error = %v, want ErrInvalidAuditConfig", err)
	}
	plugged, err := warp.NewTube(warp.TubeSpec{
		Start:       maths.V(0, 0, -0.05),
		End:         maths.V(0, 0, 0),
		Up:          maths.Up,
		StartRadius: 0.04,
		EndRadius:   0.04,
		Ends:        warp.ClosedEnds,
	})
	if err != nil {
		t.Fatalf("NewTube failed: %v", err)
	}
	mate, _ := warp.IdentityMate("lamp-seat")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name:  "rear-lamp",
		Parts: []warp.PartSpec{{Name: "housing", Mate: mate, Solid: plugged}},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	crit, err := warp.SeatOpennessCriterion([]warp.SeatProbeSpec{
		{Name: "plugged", PartPath: "housing", Frame: mate, WallRadius: 0.032, Depth: 0.04},
		{Name: "ghost", PartPath: "missing", Frame: mate, WallRadius: 0.032, Depth: 0.04},
	})
	if err != nil {
		t.Fatalf("SeatOpennessCriterion failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", crit)
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if len(rep.Violations()) != 2 {
		t.Fatalf("expected 2 violations (blocked + missing), got %+v", rep.Violations())
	}
}

// TestFrugalLODCriterionPassesCheckedSolidGroup
//
//	tests: FrugalLODCriterion, SolidGroup.Subject
//	behaviour: a valid warp.SolidGroup passes Scrooge LOD verification with zero findings
//	added: 2026-12-12
func TestFrugalLODCriterionPassesCheckedSolidGroup(t *testing.T) {
	ctrl := gomock.NewController(t)
	mate, _ := warp.IdentityMate("root")
	asm, err := warp.NewSolidGroup(warp.SolidGroupSpec{
		Name:  "frugal-asm",
		Parts: []warp.PartSpec{{Name: "core", Mate: mate, Solid: mockSphereSolid(ctrl, maths.Vec{}, 0.2)}},
	})
	if err != nil {
		t.Fatalf("NewSolidGroup failed: %v", err)
	}
	suite, _ := assess.NewSuite("vehicle-coachwork", warp.FrugalLODCriterion())
	rep, err := asm.Assess(context.Background(), suite)
	if err != nil || !rep.OK() {
		t.Fatalf("expected valid group to pass FrugalLODCriterion, got (%+v, %v)", rep.Findings(), err)
	}
	if cov := asm.Subject().(scrooge.Node).Coverage(0.1); cov <= 0 {
		t.Fatalf("expected positive Coverage on SolidGroup.Subject(), got %g", cov)
	}
	// Non-scrooge Subject is skipped cleanly.
	plain := assessmocks.NewMockSubject(ctrl)
	plain.EXPECT().Name().Return("plain")
	repPlain, err := suite.Assess(context.Background(), plain)
	if err != nil || !repPlain.OK() {
		t.Fatalf("expected non-scrooge subject to pass cleanly, got (%+v, %v)", repPlain.Findings(), err)
	}
}

// TestFrugalLODCriterionFlagsBrokenScroogeNode
//
//	tests: FrugalLODCriterion
//	behaviour: a Subject whose scrooge.Node violates Frugal invariants reports a warp.lod-not-frugal violation
//	anti-test of: TestFrugalLODCriterionPassesCheckedSolidGroup
//	added: 2026-12-12
func TestFrugalLODCriterionFlagsBrokenScroogeNode(t *testing.T) {
	ctrl := gomock.NewController(t)
	inner := assessmocks.NewMockSubject(ctrl)
	inner.EXPECT().Name().Return("broken-lod").AnyTimes()
	inner.EXPECT().Bounds().Return(maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(1, 1, 1)}).AnyTimes()
	suite, _ := assess.NewSuite("vehicle-coachwork", warp.FrugalLODCriterion())
	rep, err := suite.Assess(context.Background(), brokenScroogeSubject{Subject: inner})
	if err != nil {
		t.Fatalf("Assess failed: %v", err)
	}
	if !rep.HasViolations() || rep.Violations()[0].Code != "warp.lod-not-frugal" {
		t.Fatalf("expected warp.lod-not-frugal violation, got %+v", rep.Findings())
	}
}
