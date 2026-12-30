// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// everySolid returns one or more of each kind of solid in the package, under its type's name.
func everySolid(t testing.TB) map[string][]Solid {
	t.Helper()
	all := map[string][]Solid{}
	add := func(kind string, solid Solid, err error) {
		if err != nil {
			t.Fatal(kind, err)
		}
		all[kind] = append(all[kind], solid)
	}
	stick := walkingStick(t)
	sweep, err := NewSweep(SweepSpec{Curve: stick, OuterRadius: 0.02, InnerRadius: 0.012,
		Ends: ClosedEnds})
	add("Sweep", sweep, err)
	for _, spec := range []ProfileSweepSpec{
		{Curve: stick, StartProfile: round(0.02)},
		{Curve: stick, StartProfile: round(0.02), EndProfile: round(0.006)},
		{Curve: lineThrough(t, maths.Up,
			Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.4)},
			Knot{Point: maths.V(0, 0, 0.4), Tangent: maths.V(0, 0, 0.4)}),
			StartProfile: RoundedRect{HalfWidth: 0.12, HalfHeight: 0.06, CornerRadius: 0.02},
			EndProfile:   RoundedRect{HalfWidth: 0.08, HalfHeight: 0.04, CornerRadius: 0.015},
			Twist:        0.35},
	} {
		swept, err := NewProfileSweep(spec)
		add("ProfileSweep", swept, err)
	}
	steep, _ := taperedRods["60 to 5 over 40"].bent(t, 0.1)
	add("ProfileSweep", steep, nil)
	volute, err := NewVolute(VoluteSpec{InnerRadius: 0.045, TongueRadius: 0.012,
		InletRadius: 0.032, ExitLength: 0.07})
	add("Volute", volute, err)
	tube, err := NewTube(TubeSpec{Start: maths.V(0, 0, 0), End: maths.V(0.1, 0.2, 0.3),
		Up: maths.Up, StartRadius: 0.05, EndRadius: 0.02, InnerStartRadius: 0.02,
		InnerEndRadius: 0.01, Ends: ClosedEnds})
	add("Tube", tube, err)
	add("Impeller", bladedWheel(t), nil)
	few, err := NewImpeller(ImpellerSpec{HubRadius: 0.03, TipRadius: 0.04, AxialWidth: 0.01,
		BladeCount: 3, BladeThickness: 0.004, SweepAngle: -2})
	add("Impeller", few, err)
	rotary, err := NewRotaryBlock(RotaryBlockSpec{RotorCount: 2, GeneratingRadM: 0.105,
		EccentricityM: 0.015, ChamberWidthM: 0.08, IronThicknessM: 0.02, WallThicknessM: 0.02})
	add("RotaryBlock", rotary, err)
	deep, err := NewRotaryBlock(RotaryBlockSpec{RotorCount: 1, GeneratingRadM: 0.1,
		EccentricityM: 0.049, ChamberWidthM: 0.05, IronThicknessM: 0.01, WallThicknessM: 0.005})
	add("RotaryBlock", deep, err)
	radial, err := NewRadialBlock(2, 5, 0.1, 0.08, 0.08, 0.14, 0.2, 0.006)
	add("PistonBlock", radial, err)
	line := func(a, b maths.Vec) *Curve {
		return lineThrough(t, maths.Up, Knot{a, b.Sub(a)}, Knot{b, b.Sub(a)})
	}
	shell, err := NewCoonsShell(CoonsShellSpec{
		South:     line(maths.V(0, 0, 0), maths.V(1, 0, 0)),
		North:     line(maths.V(0, 0, 1), maths.V(1, 0.2, 1)),
		West:      line(maths.V(0, 0, 0), maths.V(0, 0, 1)),
		East:      line(maths.V(1, 0, 0), maths.V(1, 0.2, 1)),
		Thickness: 0.05,
		Grooves:   []Groove{{U0: 0.2, V0: 0.5, U1: 0.8, V1: 0.5, Width: 0.05, Depth: 0.1}},
	})
	add("CoonsShell", shell, err)
	// A patch narrowing to one side, grooved where its sides are changing fastest.
	narrowing, err := NewCoonsShell(CoonsShellSpec{
		South:     line(maths.V(0, 0, 0), maths.V(1, 0, 0)),
		North:     line(maths.V(0, 0, 1), maths.V(0.4, 0, 1)),
		West:      line(maths.V(0, 0, 0), maths.V(0, 0, 1)),
		East:      line(maths.V(1, 0, 0), maths.V(0.4, 0, 1)),
		Thickness: 0.05,
		Grooves:   []Groove{{U0: 0.9, V0: 0.1, U1: 0.9, V1: 0.9, Width: 0.05, Depth: 0.1}},
	})
	add("CoonsShell", narrowing, err)
	ball, err := FromShape(shape.Sphere{Radius: 0.15}, "ball")
	add("ShapeSolid", ball, err)
	union, err := NewUnion(ball, tube)
	add("Union", union, err)
	cut, err := NewDifference(ball, tube, "bore")
	add("Difference", cut, err)
	both, err := NewIntersection(ball, tube)
	add("Intersection", both, err)
	melted, err := NewSmoothUnion(ball, tube, 0.03)
	add("SmoothUnion", melted, err)
	scooped, err := NewSmoothDifference(ball, tube, 0.03, "bore")
	add("SmoothDifference", scooped, err)
	kept, err := NewSmoothIntersection(ball, tube, 0.03)
	add("SmoothIntersection", kept, err)
	return all
}

// solidTypes returns the names of the types in this package's source that have a Surface
// method, which is what sets a Solid apart from any other shape.
func solidTypes(t testing.TB) []string {
	t.Helper()
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Name.Name != "Surface" || method.Recv == nil {
				continue
			}
			if star, ok := method.Recv.List[0].Type.(*ast.StarExpr); ok {
				names = append(names, star.X.(*ast.Ident).Name)
			}
		}
	}
	return names
}

// steepest asks solid at pairs of places, near and far, and returns the most its distance
// changed per metre between the two of a pair, with the pair.
func steepest(solid Solid, pairs int) (most float64, from, to maths.Vec) {
	random := rand.New(rand.NewPCG(5, 6))
	box := solid.Bounds()
	span := box.Max.Sub(box.Min)
	place := func() maths.Vec {
		return box.Min.Add(maths.V(span.X*(random.Float64()*1.4-0.2),
			span.Y*(random.Float64()*1.4-0.2), span.Z*(random.Float64()*1.4-0.2)))
	}
	steps := []float64{1e-5, 1e-3, 0.02}
	for i := range pairs {
		a, b := place(), place()
		if i%4 != 0 {
			toward := maths.V(random.Float64()-0.5, random.Float64()-0.5, random.Float64()-0.5)
			b = a.Add(toward.Unit().Scale(steps[i%4-1]))
		}
		apart := a.Sub(b).Len()
		if slope := math.Abs(solid.Distance(a)-solid.Distance(b)) / apart; slope > most {
			most, from, to = slope, a, b
		}
	}
	return most, from, to
}

// TestNoSolidSteepensPastOne
//
//	tests: Impeller.Distance, Volute.Distance, RotaryBlock.Distance, ProfileSweep.Distance
//	behaviour: over random pairs of places no solid's distance changes faster than the places part
//	added: 2026-12-28
//
//	ft:id=warp.solids.one_lipschitz
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoSolidSteepensPastOne(t *testing.T) {
	t.Parallel()
	all := everySolid(t)
	for _, kind := range solidTypes(t) {
		if len(all[kind]) == 0 {
			t.Errorf("%s is a solid that everySolid does not build", kind)
		}
	}
	for kind, solids := range all {
		for i, solid := range solids {
			t.Run(kind+"/"+string(rune('a'+i)), func(t *testing.T) {
				t.Parallel()
				if most, from, to := steepest(solid, 40000); most > 1+1e-6 {
					t.Errorf("%g metres a metre between %v and %v", most, from, to)
				}
			})
		}
	}
}
