package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// curvedPanelCurves builds four compatible crowned automotive panel boundary
// curves over X in [0, 0.8], Z in [0.6 -> 0] so Su (+X) x Sv (-Z) = +Y outward.
func curvedPanelCurves(t *testing.T) (south, north, west, east *Curve) {
	t.Helper()
	var err error
	south, err = NewCurve([]Knot{
		{Point: maths.V(0, 0, 0.6), Tangent: maths.V(0.8, 0.08, 0)},
		{Point: maths.V(0.8, 0, 0.6), Tangent: maths.V(0.8, -0.08, 0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	north, err = NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0.8, 0.12, 0)},
		{Point: maths.V(0.8, 0, 0), Tangent: maths.V(0.8, -0.12, 0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	west, err = NewCurve([]Knot{
		{Point: maths.V(0, 0, 0.6), Tangent: maths.V(0, 0.05, -0.6)},
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, -0.05, -0.6)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	east, err = NewCurve([]Knot{
		{Point: maths.V(0.8, 0, 0.6), Tangent: maths.V(0, 0.05, -0.6)},
		{Point: maths.V(0.8, 0, 0), Tangent: maths.V(0, -0.05, -0.6)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	return south, north, west, east
}

// TestCoonsShellSupportsDirectionsGroovesAndVoxelContour
//
//	tests: NewCoonsShell, SlotArray, CoonsShell.BasePoint, CoonsShell.Distance, CoonsShell.Surface, CoonsShell.Bounds
//	behaviour: Coons shells support thickness directions, UV grooves/gills, and voxel contouring
//	added: 2026-12-12
func TestCoonsShellSupportsDirectionsGroovesAndVoxelContour(t *testing.T) {
	south, north, west, east := curvedPanelCurves(t)

	// Build 3 angled 288-GTO-style cooling gills via SlotArray + 1 bevelled shutline.
	gills, err := SlotArray(SlotArraySpec{
		StartU0: 0.25, StartV0: 0.25,
		StartU1: 0.30, StartV1: 0.75,
		StepU: 0.12, StepV: 0,
		Count:   3,
		Width:   0.03,
		Depth:   0.025, // through-slot (> thickness 0.016)
		Feature: "gill",
	})
	if err != nil {
		t.Fatal(err)
	}
	grooves := append(gills, Groove{
		U0: 0.75, V0: 0.1, U1: 0.75, V1: 0.9,
		Width: 0.008, Depth: 0.004, Bevel: 0.002,
	})

	shell, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.016, Direction: ShellInward,
		Grooves:      grooves,
		OuterFeature: "fender",
		InnerFeature: "inner",
		EdgeFeature:  "hem",
	})
	if err != nil {
		t.Fatal(err)
	}
	if shell.Thickness() != 0.016 {
		t.Fatalf("Thickness = %g, want 0.016", shell.Thickness())
	}
	if shell.Bounds().Max.X < 0.8 {
		t.Fatalf("CoonsShell bounds too small: %+v", shell.Bounds())
	}
	// BasePoint at center sits on exterior skin (Distance ~ 0 outside grooves).
	pBase := shell.BasePoint(0.1, 0.5)
	if math.Abs(shell.Distance(pBase)) > 1e-3 {
		t.Fatalf("exterior skin point Distance = %g, want ~0", shell.Distance(pBase))
	}
	// Inside the first through-gill slot (u=0.275, v=0.5), shell is carved open (Distance > 0).
	pGill := shell.BasePoint(0.275, 0.5)
	if !(shell.Distance(pGill) > 0) {
		t.Fatalf("through-gill center Distance = %g, want > 0 (open slot)", shell.Distance(pGill))
	}
	if s := shell.Surface(pGill); s.Feature != "gill" || !s.HasUV {
		t.Fatalf("gill Surface = %+v, want gill feature with UV", s)
	}
	// Outer skin, inner skin, and edge wall feature checks.
	if s := shell.Surface(pBase.Add(maths.V(0, 0.01, 0))); s.Feature != "fender" {
		t.Fatalf("outer skin feature = %q, want fender", s.Feature)
	}
	if s := shell.Surface(pBase.Add(maths.V(0, -0.02, 0))); s.Feature != "inner" {
		t.Fatalf("inner skin feature = %q, want inner", s.Feature)
	}
	if s := shell.Surface(maths.V(-0.01, 0, 0.3)); s.Feature != "hem" {
		t.Fatalf("edge wall feature = %q, want hem", s.Feature)
	}
	if !shell.Normal(pBase).Near(shell.GeometricNormal(pBase), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on CoonsShell")
	}

	// ShellCentered (thick enough to cross a coarse 0.06 m test lattice) and ShellOutward.
	centered, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.14, Direction: ShellCentered,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !(centered.Distance(centered.BasePoint(0.5, 0.5)) < 0) {
		t.Fatal("centered shell BasePoint should be inside")
	}
	// Directly on mid-surface exercises zero-offset fallback to patch normal.
	if s := centered.Surface(centered.BasePoint(0.5, 0.5)); s.Normal == (maths.Vec{}) {
		t.Fatal("centered shell mid-surface returned zero normal")
	}
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.02, Direction: ShellOutward,
	}); err != nil {
		t.Fatal(err)
	}
	// Nonfinite queries.
	if !math.IsInf(shell.Distance(maths.V(math.NaN(), 0, 0)), 1) {
		t.Fatal("nonfinite CoonsShell Distance should be +Inf")
	}
	if shell.Surface(maths.V(math.NaN(), 0, 0)) != (SurfaceSample{}) {
		t.Fatal("nonfinite CoonsShell Surface should be zero")
	}

	// Verify CoonsShell adapts cleanly to voxel.SurfaceField.
	field, err := SurfaceField(centered, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	grid, err := voxel.New(maths.V(16, 6, 12), 0.06)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grid.FieldSurfaceWith(func(p maths.Vec) (float64, voxel.Voxel) {
		return field(p.Add(maths.V(0.4, 0, 0.3)))
	}, voxel.FieldFinish{}); err != nil {
		t.Fatalf("CoonsShell voxel contouring failed: %v", err)
	}
}

// TestCoonsShellRefusesBadCornersFoldsThicknessAndGrooves
//
//	tests: NewCoonsShell, SlotArray
//	behaviour: mismatched corners, singular or folded patches, excessive thickness, and bad grooves are refused
//	anti-test of: TestCoonsShellSupportsDirectionsGroovesAndVoxelContour
//	added: 2026-12-12
func TestCoonsShellRefusesBadCornersFoldsThicknessAndGrooves(t *testing.T) {
	south, north, west, east := curvedPanelCurves(t)

	// Nil curve, bad thickness, bad direction.
	if _, err := NewCoonsShell(CoonsShellSpec{South: south, Thickness: 0.01}); !errors.Is(err, ErrNilCurve) {
		t.Fatalf("nil curve err = %v", err)
	}
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east, Thickness: 0,
	}); !errors.Is(err, ErrInvalidShell) {
		t.Fatalf("zero thickness err = %v", err)
	}
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.01, Direction: ShellDirection(9),
	}); !errors.Is(err, ErrInvalidShell) {
		t.Fatalf("unknown direction err = %v", err)
	}

	// Mismatched corner.
	badNorth, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0.05, 0), Tangent: maths.V(0.8, 0, 0)},
		{Point: maths.V(0.8, 0, 0), Tangent: maths.V(0.8, 0, 0)},
	}, maths.Up)
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: badNorth, West: west, East: east, Thickness: 0.01,
	}); !errors.Is(err, ErrCornerMismatch) {
		t.Fatalf("corner mismatch err = %v, want ErrCornerMismatch", err)
	}

	// Singular degenerate patch (all four edges lie collinearly on the X axis so Su x Sv == 0).
	flatS, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(1, 0, 0)},
		{Point: maths.V(1, 0, 0), Tangent: maths.V(1, 0, 0)},
	}, maths.Up)
	flatN, _ := NewCurve([]Knot{
		{Point: maths.V(0.5, 0, 0), Tangent: maths.V(1, 0, 0)},
		{Point: maths.V(1.5, 0, 0), Tangent: maths.V(1, 0, 0)},
	}, maths.Up)
	flatW, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0.5, 0, 0)},
		{Point: maths.V(0.5, 0, 0), Tangent: maths.V(0.5, 0, 0)},
	}, maths.Up)
	flatE, _ := NewCurve([]Knot{
		{Point: maths.V(1, 0, 0), Tangent: maths.V(0.5, 0, 0)},
		{Point: maths.V(1.5, 0, 0), Tangent: maths.V(0.5, 0, 0)},
	}, maths.Up)
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: flatS, North: flatN, West: flatW, East: flatE, Thickness: 0.01,
	}); !errors.Is(err, ErrPatchFold) {
		t.Fatalf("singular patch err = %v, want ErrPatchFold", err)
	}

	// Folded U-edge patch: North doubles back in X so Su flips sign and normals invert.
	foldS, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(1, 0, 0)},
		{Point: maths.V(1, 0, 0), Tangent: maths.V(1, 0, 0)},
	}, maths.Up)
	foldN, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 1), Tangent: maths.V(-3, 0.2, 0)},
		{Point: maths.V(1, 0, 1), Tangent: maths.V(-3, -0.2, 0)},
	}, maths.Up)
	foldW, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1)},
		{Point: maths.V(0, 0, 1), Tangent: maths.V(0, 0, 1)},
	}, maths.Up)
	foldE, _ := NewCurve([]Knot{
		{Point: maths.V(1, 0, 0), Tangent: maths.V(0, 0, 1)},
		{Point: maths.V(1, 0, 1), Tangent: maths.V(0, 0, 1)},
	}, maths.Up)
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: foldS, North: foldN, West: foldW, East: foldE, Thickness: 0.01,
	}); !errors.Is(err, ErrPatchFold) {
		t.Fatalf("folded U-edge patch err = %v, want ErrPatchFold", err)
	}
	// Folded V-edge patch: West doubles back in Z so Sv flips sign and normals invert.
	foldSV, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(1, 0, 0)},
		{Point: maths.V(1, 0, 0), Tangent: maths.V(1, 0, 0)},
	}, maths.Up)
	foldNV, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 1), Tangent: maths.V(1, 0, 0)},
		{Point: maths.V(1, 0, 1), Tangent: maths.V(1, 0, 0)},
	}, maths.Up)
	foldWV, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.2, -3)},
		{Point: maths.V(0, 0, 1), Tangent: maths.V(0, -0.2, -3)},
	}, maths.Up)
	foldEV, _ := NewCurve([]Knot{
		{Point: maths.V(1, 0, 0), Tangent: maths.V(0, 0, 1)},
		{Point: maths.V(1, 0, 1), Tangent: maths.V(0, 0, 1)},
	}, maths.Up)
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: foldSV, North: foldNV, West: foldWV, East: foldEV, Thickness: 0.01,
	}); !errors.Is(err, ErrPatchFold) {
		t.Fatalf("folded V-edge patch err = %v, want ErrPatchFold", err)
	}

	// Thickness exceeding curvature radius.
	if _, err := NewCoonsShell(CoonsShellSpec{
		South: south, North: north, West: west, East: east, Thickness: 20.0,
	}); !errors.Is(err, ErrInvalidShell) {
		t.Fatalf("excessive thickness err = %v, want ErrInvalidShell", err)
	}

	// Invalid grooves and SlotArray specs.
	for _, g := range []Groove{
		{U0: -0.1, V0: 0.2, U1: 0.5, V1: 0.5, Width: 0.01, Depth: 0.01},
		{U0: 0.5, V0: 0.5, U1: 0.5, V1: 0.5, Width: 0.01, Depth: 0.01},
		{U0: 0.2, V0: 0.2, U1: 0.8, V1: 0.8, Width: 0, Depth: 0.01},
	} {
		if _, err := NewCoonsShell(CoonsShellSpec{
			South: south, North: north, West: west, East: east,
			Thickness: 0.01, Grooves: []Groove{g},
		}); !errors.Is(err, ErrInvalidGroove) {
			t.Errorf("bad groove %+v err = %v, want ErrInvalidGroove", g, err)
		}
	}
	if _, err := SlotArray(SlotArraySpec{Count: 0}); !errors.Is(err, ErrInvalidGroove) {
		t.Fatalf("zero count SlotArray err = %v", err)
	}
	if _, err := SlotArray(SlotArraySpec{Count: 2, StepU: math.NaN()}); !errors.Is(err, ErrInvalidGroove) {
		t.Fatalf("NaN step SlotArray err = %v", err)
	}
	if _, err := SlotArray(SlotArraySpec{
		StartU0: 0.8, StartV0: 0.2, StartU1: 0.8, StartV1: 0.8,
		StepU: 0.5, Count: 2, Width: 0.01, Depth: 0.01,
	}); !errors.Is(err, ErrInvalidGroove) {
		t.Fatalf("out-of-domain SlotArray err = %v", err)
	}
}

// TestSolidGroupMatesPartsPassesScroogeFrugalAndVerifiesSeats
//
//	tests: NewMateFrame, IdentityMate, NewSolidGroup, SolidGroup.Detail, SolidGroup.Parts, CheckEnvelope, ProbeSeat
//	behaviour: mated groups pass scrooge.Frugal at near and far footprints and verify seats
//	added: 2026-12-12
func TestSolidGroupMatesPartsPassesScroogeFrugalAndVerifiesSeats(t *testing.T) {
	// Build a tail-lamp sub-group (hollow bezel + ruby annulus) and mate it to a quarter group.
	bezel, err := NewTube(TubeSpec{
		Start: maths.V(0, 0, -0.04), End: maths.V(0, 0, 0), Up: maths.Up,
		StartRadius: 0.09, InnerStartRadius: 0.075, Ends: OpenEnds,
		OuterFeature: "bezel",
	})
	if err != nil {
		t.Fatal(err)
	}
	lens, err := NewTube(TubeSpec{
		Start: maths.V(0, 0, -0.03), End: maths.V(0, 0, -0.002), Up: maths.Up,
		StartRadius: 0.074, InnerStartRadius: 0.032, Ends: OpenEnds,
		OuterFeature: "ruby",
	})
	if err != nil {
		t.Fatal(err)
	}
	mBezel, err := IdentityMate("bezel-seat")
	if err != nil {
		t.Fatal(err)
	}
	mLens, err := IdentityMate("lens-seat")
	if err != nil {
		t.Fatal(err)
	}
	// Verify ToWorld/ToLocal round-trip.
	pt := maths.V(0.05, -0.02, -0.01)
	if !mBezel.ToLocal(mBezel.ToWorld(pt)).Near(pt, 1e-12) {
		t.Fatal("MateFrame ToWorld/ToLocal round-trip mismatch")
	}

	lampSub, err := NewSolidGroup(SolidGroupSpec{
		Name: "tail-lamp",
		Parts: []PartSpec{
			{Name: "bezel", Mate: mBezel, Solid: bezel, Albedo: maths.Grey(0.05), Grain: 0.02},
			{Name: "ruby", Mate: mLens, Solid: lens, Albedo: maths.RGB(0.45, 0.01, 0.01), Emission: maths.RGB(0.05, 0, 0)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Mate two tail lamps onto a rear-quarter group at raked fascia normals.
	mOuter, err := NewMateFrame("rear-outer-lamp", maths.V(0.69, 0.68, 2.1),
		maths.V(0.2, 0, 1), maths.Up, 0.002)
	if err != nil {
		t.Fatal(err)
	}
	mInner, err := NewMateFrame("rear-inner-lamp", maths.V(0.48, 0.68, 2.14),
		maths.V(0.2, 0, 1), maths.Up, 0.002)
	if err != nil {
		t.Fatal(err)
	}
	quarter, err := NewSolidGroup(SolidGroupSpec{
		Name: "r32-rear-quarter",
		Parts: []PartSpec{
			{Name: "outer-lamp", Mate: mOuter, Sub: lampSub},
			{Name: "inner-lamp", Mate: mInner, Sub: lampSub},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if quarter.Name() != "r32-rear-quarter" {
		t.Fatalf("Name = %q", quarter.Name())
	}

	// Verify 3-level nesting too so placedGroupNode recursion is covered.
	mRoot, _ := IdentityMate("car-origin")
	car, err := NewSolidGroup(SolidGroupSpec{
		Name: "r32-car",
		Parts: []PartSpec{
			{Name: "rear-quarter", Mate: mRoot, Sub: quarter},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(car.Parts()); got != 4 {
		t.Fatalf("flattened Parts = %d, want 4", got)
	}

	// Check scrooge.Frugal at hero close-up, mid-range, and far footprints!
	for _, fp := range []scrooge.Footprint{
		{From: maths.V(0.6, 0.7, 3.0), Width: 0.001, Spread: 0.001},
		{From: maths.V(0.6, 0.7, 10.0), Width: 0.01, Spread: 0.02},
		{From: maths.V(0.6, 0.7, 500.0), Width: 0.1, Spread: 0.1},
	} {
		if err := scrooge.Frugal(car, fp, 1e-9); err != nil {
			t.Fatalf("car failed scrooge.Frugal at %+v: %v", fp, err)
		}
		for child := range car.Detail(fp) {
			if err := scrooge.Frugal(child, fp, 1e-9); err != nil {
				t.Fatalf("child failed scrooge.Frugal at %+v: %v", fp, err)
			}
			for grand := range child.Detail(fp) {
				if err := scrooge.Frugal(grand, fp, 1e-9); err != nil {
					t.Fatalf("grandchild failed scrooge.Frugal at %+v: %v", fp, err)
				}
				_ = grand.Coverage(0.5)
				_ = grand.Coverage(0.01)
				_ = grand.Coverage(0)
				for leaf := range grand.Detail(fp) {
					_ = leaf.Coverage(0.5)
					_ = leaf.Coverage(0.01)
					_ = leaf.Coverage(0)
					for range leaf.Detail(fp) {
						t.Fatal("leaf yielded detail")
					}
				}
			}
		}
	}
	// Early-stop iterator check (yield returning false at every level) plus distant childDetail prune.
	nearFP := scrooge.Footprint{From: maths.V(0.6, 0.7, 2.5), Width: 0.001, Spread: 0.001}
	farFP := scrooge.Footprint{From: maths.V(0.6, 0.7, 500), Width: 10, Spread: 1}
	for range car.Detail(nearFP) {
		break
	}
	for child := range car.Detail(nearFP) {
		for range child.Detail(farFP) {
			t.Fatal("distant placedGroupNode yielded detail")
		}
		for grand := range child.Detail(nearFP) {
			for range grand.Detail(nearFP) {
				break
			}
			break
		}
	}
	// Coverage edge cases on SolidGroup.
	if car.Coverage(0) != 0 || car.Coverage(0.01) != 0.5 || !(car.Coverage(10) > 0 && car.Coverage(10) < 0.5) {
		t.Fatalf("unexpected Coverage values: 0->%g, 0.01->%g, 10->%g",
			car.Coverage(0), car.Coverage(0.01), car.Coverage(10))
	}

	// Built-in sculpting verification: CheckEnvelope and ProbeSeat.
	if err := CheckEnvelope(bezel, maths.NewBox(maths.V(-0.1, -0.1, -0.05), maths.V(0.1, 0.1, 0.01))); err != nil {
		t.Fatalf("valid bezel failed CheckEnvelope: %v", err)
	}
	report := ProbeSeat(bezel, mBezel, 0.085, 0.04)
	if !report.OK() || report.WallFeature != "bezel" {
		t.Fatalf("valid bezel failed ProbeSeat: %+v", report)
	}
}

// TestSolidGroupAndVerificationRefuseInvalidInputs
//
//	tests: NewMateFrame, NewSolidGroup, CheckEnvelope, ProbeSeat
//	behaviour: invalid mate frames, groups, envelope overshoots, and proud seats fail clearly
//	anti-test of: TestSolidGroupMatesPartsPassesScroogeFrugalAndVerifiesSeats
//	added: 2026-12-12
func TestSolidGroupAndVerificationRefuseInvalidInputs(t *testing.T) {
	if _, err := NewMateFrame("", maths.Vec{}, maths.ZAxis, maths.Up, 0); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("empty name err = %v", err)
	}
	if _, err := NewMateFrame("m", maths.V(math.NaN(), 0, 0), maths.ZAxis, maths.Up, 0); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("nan origin err = %v", err)
	}
	if _, err := NewMateFrame("m", maths.Vec{}, maths.ZAxis, maths.Up, -0.01); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("neg clearance err = %v", err)
	}
	if _, err := NewMateFrame("m", maths.Vec{}, maths.Vec{}, maths.Up, 0); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("zero normal err = %v", err)
	}
	if _, err := NewMateFrame("m", maths.Vec{}, maths.ZAxis, maths.Vec{}, 0); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("zero up err = %v", err)
	}
	if _, err := NewMateFrame("m", maths.Vec{}, maths.Up, maths.Up, 0); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("parallel up err = %v", err)
	}

	bezel, _ := NewTube(TubeSpec{
		Start: maths.V(0, 0, -0.04), End: maths.V(0, 0, 0.01), Up: maths.Up,
		StartRadius: 0.09, InnerStartRadius: 0.075, Ends: OpenEnds,
	})
	m, _ := IdentityMate("seat")
	sub, _ := NewSolidGroup(SolidGroupSpec{
		Name:  "sub",
		Parts: []PartSpec{{Name: "a", Mate: m, Solid: bezel}},
	})

	if _, err := NewSolidGroup(SolidGroupSpec{Parts: []PartSpec{{Name: "a", Mate: m, Solid: bezel}}}); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("empty group name err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "empty"}); !errors.Is(err, ErrEmptyGroup) {
		t.Fatalf("empty parts err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{{Mate: m, Solid: bezel}}}); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("empty part name err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{
		{Name: "dup", Mate: m, Solid: bezel},
		{Name: "dup", Mate: m, Solid: bezel},
	}}); !errors.Is(err, ErrDuplicatePart) {
		t.Fatalf("dup part err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{
		{Name: "both", Mate: m, Solid: bezel, Sub: sub},
	}}); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("both solid and sub err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{
		{Name: "badmate", Mate: MateFrame{Name: "bad"}, Solid: bezel},
	}}); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("invalid mate err = %v", err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{
		{Name: "emptymate", Mate: MateFrame{}, Solid: bezel},
	}}); !errors.Is(err, ErrInvalidMate) {
		t.Fatalf("empty mate err = %v", err)
	}
	// Zero-size child exercises minGrain == +Inf fallback to 0.
	pointSolid, _ := FromShape(shape.Sphere{}, "pt")
	pointAsm, err := NewSolidGroup(SolidGroupSpec{
		Name:  "point-asm",
		Parts: []PartSpec{{Name: "pt", Mate: m, Solid: pointSolid}},
	})
	if err != nil || pointAsm.Aggregate().Grain != 0 {
		t.Fatalf("zero-size group = (%v, %v), want grain 0", pointAsm, err)
	}
	if _, err := NewSolidGroup(SolidGroupSpec{Name: "x", Parts: []PartSpec{
		{Name: "neggrain", Mate: m, Solid: bezel, Grain: -0.1},
	}}); !errors.Is(err, ErrInvalidPart) {
		t.Fatalf("neg grain err = %v", err)
	}
	// Zero-size box exercises zero-size Coverage paths.
	zeroSolid := &SolidGroup{name: "z", aggregate: scrooge.Aggregate{Box: maths.Box{}}}
	if zeroSolid.Coverage(1) != 0 || (leafNode{}).Coverage(1) != 0 {
		t.Fatal("zero-size node Coverage should be 0")
	}

	// CheckEnvelope catches nil and overshoot.
	if err := CheckEnvelope(nil, maths.Box{}); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil CheckEnvelope err = %v", err)
	}
	if err := CheckEnvelope(bezel, maths.NewBox(maths.V(-0.05, -0.1, -0.05), maths.V(0.1, 0.1, 0.02))); !errors.Is(err, ErrEnvelopeExceeded) {
		t.Fatalf("envelope overshoot err = %v, want ErrEnvelopeExceeded", err)
	}
	// ProbeSeat flags proud protrusion (+0.01 past mate plane) and invalid args.
	if report := ProbeSeat(bezel, m, 0.082, 0.04); report.OK() || report.NoProtrusion {
		t.Fatalf("proud bezel should fail NoProtrusion: %+v", report)
	}
	if report := ProbeSeat(nil, m, 0.05, 0.04); report.OK() {
		t.Fatal("nil ProbeSeat should not be OK")
	}
}
