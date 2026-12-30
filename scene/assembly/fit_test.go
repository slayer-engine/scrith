// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assembly

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// put is a mount at a place, turned about X.
func put(x, y, z, turn float64) Mount {
	return Mount{Frame: maths.NewSubspace(maths.V(x, y, z), maths.Rotation(maths.XAxis, turn), 1)}
}

// turned is a mount at 1, 2, 3, turned about an axis.
func turned(axis maths.Vec, turn float64) Mount {
	return Mount{Frame: maths.NewSubspace(maths.V(1, 2, 3), maths.Rotation(axis, turn), 1)}
}

// round is a mount that is a pin or a bore, from low to high along its Z.
func round(at Mount, role CylinderRole, radius, low, high float64) Mount {
	at.Cylinder = &Cylinder{Role: role, RadiusM: radius, SpanM: [2]float64{low, high}}
	return at
}

// pair is two parts, each with one mount, that meet by the mate.
func pair(a, b Mount, mate Mate) *Assembly {
	mate.Name, mate.A, mate.B = "mate", MountRef{"a", "m"}, MountRef{"b", "m"}
	return &Assembly{Name: "root", Mates: []Mate{mate}, Children: []*Assembly{
		{Name: "a", Mounts: map[string]Mount{"m": a}}, {Name: "b", Mounts: map[string]Mount{"m": b}},
	}}
}

// says checks the first violation: all of it, or all up to its numbers, or that there is none.
func says(t *testing.T, name string, report FitReport, want string) {
	t.Helper()
	got := report.FirstViolation()
	numbered := want != "" && strings.HasPrefix(got, want+": ")
	if got != want && !numbered || report.HasViolation() != (want != "") {
		t.Errorf("%s: %q, want %q", name, got, want)
	}
}

// TestFixedMateHoldsPlaceAndTurn
//
//	tests: CheckReference, FitReport.HasViolation
//	behaviour: two mounts meet when they are within the distance and the angle, and not past either
//	ft:id=scene.assembly.fit.fixed_mate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestFixedMateHoldsPlaceAndTurn(t *testing.T) {
	within := Mate{Tolerance: FrameTolerance{MaxPosErrM: .01, MaxAngleRad: .1}}
	for _, tc := range []struct {
		name string
		b    Mount
		mate Mate
		want string
	}{
		{"near enough", put(1.009, 2, 3, .099), within, ""},
		{"too far", put(1, 2.011, 3, 0), within, "root/mate: position-error outside tolerance"},
		{"too turned", put(1, 2, 3, .101), within, "root/mate: rotation-error outside tolerance"},
		{"half round", put(1, 2, 3, math.Pi), within, "root/mate: rotation-error outside tolerance"},
		{"about Y", turned(maths.YAxis, .099), within, ""},
		{"about Y too far", turned(maths.YAxis, .101), within, "root/mate: rotation-error outside tolerance"},
		{"about Z", turned(maths.ZAxis, .099), within, ""},
		{"about Z too far", turned(maths.ZAxis, .101), within, "root/mate: rotation-error outside tolerance"},
		{"a wide angle", put(1, 2, 3, 1.4), Mate{Tolerance: FrameTolerance{MaxAngleRad: 1.5}}, ""},
		{"endless distance", put(1, 2, 3, 0), Mate{Tolerance: FrameTolerance{MaxPosErrM: math.Inf(1)}}, "root/mate: invalid mate or missing mount"},
		{"a pin", round(put(1, 2, 3, 0), Pin, 1, 0, 1), within, "root/mate: cylindrical mates require an engagement limit"},
		{"no distance", put(1, 2, 3, 0), Mate{Tolerance: FrameTolerance{MaxPosErrM: math.NaN()}}, "root/mate: invalid mate or missing mount"},
		{"distance below nought", put(1, 2, 3, 0), Mate{Tolerance: FrameTolerance{MaxPosErrM: -1}}, "root/mate: invalid mate or missing mount"},
		{"angle below nought", put(1, 2, 3, 0), Mate{Tolerance: FrameTolerance{MaxAngleRad: -1}}, "root/mate: invalid mate or missing mount"},
		{"a quarter turn", put(1, 2, 3, 0), Mate{Tolerance: FrameTolerance{MaxAngleRad: math.Pi / 2}}, "root/mate: invalid mate or missing mount"},
		{"endless depth", put(1, 2, 3, 0), Mate{EngagementM: math.Inf(1)}, "root/mate: invalid mate or missing mount"},
		{"depth below nought", put(1, 2, 3, 0), Mate{EngagementM: -1}, "root/mate: invalid mate or missing mount"},
		{"no pin", put(1, 2, 3, 0), Mate{EngagementM: 1}, "root/mate: need a pin and a bore"},
	} {
		says(t, tc.name, CheckReference(pair(put(1, 2, 3, 0), tc.b, tc.mate)), tc.want)
		says(t, tc.name+", the other way", CheckReference(pair(tc.b, put(1, 2, 3, 0), tc.mate)), tc.want)
	}
}

// TestPinInBoreIsMeasured
//
//	tests: CheckReference
//	behaviour: room, offset and depth are measured the same whichever side the pin is on
//	ft:id=scene.assembly.fit.pin_in_bore
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestPinInBoreIsMeasured(t *testing.T) {
	pin := round(put(.003, .004, 1, 0), Pin, .02, -2, 2)
	bore := round(put(0, 0, 0, 0), Bore, .03, 0, 5)
	mate := Mate{Tolerance: FrameTolerance{MaxPosErrM: .01, MaxAngleRad: .1}, EngagementM: 3}
	want := []FitComparison{
		{"axis-angle", "rad", 0, .1, false}, {"transverse-offset", "m", .005, .01, false},
		{"radial-clearance", "m", .005, 0, true}, {"axial-engagement", "m", 3, 3, true},
	}
	for name, root := range map[string]*Assembly{"pin first": pair(pin, bore, mate), "bore first": pair(bore, pin, mate)} {
		report := CheckReference(root)
		says(t, name, report, "")
		for i, got := range report.Issues[0].Comparisons {
			if math.Abs(got.Measured-want[i].Measured) > 1e-12 {
				t.Errorf("%s: %+v, want %+v", name, got, want[i])
			}
			got.Measured = want[i].Measured
			if got != want[i] {
				t.Errorf("%s: %+v, want %+v", name, got, want[i])
			}
		}
	}
	says(t, "a pin and nothing", CheckReference(pair(pin, put(0, 0, 0, 0), mate)), "root/mate: need a pin and a bore")
	says(t, "nothing and a bore", CheckReference(pair(put(0, 0, 0, 0), bore, mate)), "root/mate: need a pin and a bore")
	says(t, "two pins", CheckReference(pair(pin, pin, mate)), "root/mate: need a pin and a bore")
	mate.Tolerance.MaxPosErrM = .004
	says(t, "offset", CheckReference(pair(pin, bore, mate)), "root/mate: transverse-offset outside tolerance")
	askew := CheckReference(pair(round(put(0, 0, 0, .2), Pin, .02, -2, 2), bore, mate))
	says(t, "askew", askew, "root/mate: axis-angle outside tolerance")
	if n := len(askew.Issues[0].Comparisons); n != 1 {
		t.Errorf("a pin that is askew was measured %d ways, and only the angle means anything", n)
	}
	apart := round(put(0, 0, 90, 0), Pin, .02, -2, 2)
	report := CheckReference(pair(apart, bore, mate))
	says(t, "apart", report, "root/mate: axial-engagement outside tolerance")
	if deep := report.Issues[0].Comparisons[3].Measured; deep != 0 {
		t.Errorf("a pin that isn't in its bore is %g deep", deep)
	}
}

// TestBrokenTreesAreNamed
//
//	tests: CheckReference
//	behaviour: each way a tree can be wrong is named, with its path
//	ft:id=scene.assembly.fit.broken_trees
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestBrokenTreesAreNamed(t *testing.T) {
	ring := &Assembly{Name: "ring"}
	ring.Children = []*Assembly{ring}
	leaf := func(name string) *Assembly { return &Assembly{Name: name} }
	bad := func(m Mount) *Assembly { return &Assembly{Name: "root", Mounts: map[string]Mount{"m": m}} }
	const invalid = "root/m: invalid mount"
	for _, tc := range []struct {
		name string
		root *Assembly
		want string
	}{
		{"nothing", nil, "node: invalid or cyclic instance"},
		{"no name", leaf(""), "node: invalid or cyclic instance"},
		{"a slash", leaf("a/b"), "node: invalid or cyclic instance"},
		{"a scale", &Assembly{Name: "root", Frame: maths.Subspace{Scale: 2}}, "node: invalid or cyclic instance"},
		{"itself", ring, "ring/node: invalid or cyclic instance"},
		{"a gap", &Assembly{Name: "root", Children: []*Assembly{nil}}, "root/node: missing child instance"},
		{"twins", &Assembly{Name: "root", Children: []*Assembly{leaf("a"), leaf("a")}}, "root/node: missing or repeated child instance"},
		{"shared twice", &Assembly{Name: "root", Children: []*Assembly{
			{Name: "a", Children: []*Assembly{ring.Children[0]}}}}, "root/a/ring/node: invalid or cyclic instance"},
		{"mount name", &Assembly{Name: "root", Mounts: map[string]Mount{"m/n": {}}}, "root/m/n: invalid mount"},
		{"no role", bad(round(Mount{}, 0, 1, 0, 1)), invalid},
		{"endless start", bad(round(Mount{}, Bore, 1, math.Inf(-1), 0)), invalid},
		{"no radius", bad(round(Mount{}, Pin, 0, 0, 1)), invalid},
		{"endless", bad(round(Mount{}, Bore, 1, 0, math.Inf(1))), invalid},
		{"no length", bad(round(Mount{}, Bore, 1, 1, 1)), invalid},
		{"mount scale", bad(Mount{Frame: maths.Subspace{Scale: 2}}), invalid},
		{"whole", bad(round(Mount{}, Pin, 1, 0, 1)), ""},
	} {
		says(t, tc.name, CheckReference(tc.root), tc.want)
	}
	rest := CheckReference(&Assembly{Name: "root", Mounts: map[string]Mount{"a/": {}, "b/": {}, "c/": {}},
		Children: []*Assembly{nil, leaf("a"), leaf("a"), leaf("c/")}})
	if len(rest.Issues) != 6 {
		t.Errorf("one fault hid others: %+v", rest.Issues)
	}
	part := leaf("part")
	shared := &Assembly{Name: "root", Children: []*Assembly{
		{Name: "a", Children: []*Assembly{part}}, {Name: "b", Children: []*Assembly{part}}}}
	says(t, "one part in two places", CheckReference(shared), "")
}

// TestExportsCarryTheSeatUp
//
//	tests: CheckReference
//	behaviour: a pin exported through a moved child is found where it is, and is still one seat
//	ft:id=scene.assembly.fit.exports_carry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestExportsCarryTheSeatUp(t *testing.T) {
	tight := Tolerance{FrameTolerance: FrameTolerance{MaxPosErrM: 1e-9, MaxAngleRad: 1e-9}, RadiusTolM: 1e-9, SpanTolM: 1e-9}
	arm := &Assembly{
		Name: "arm", Frame: put(10, 0, 0, 0).Frame,
		Children: []*Assembly{{Name: "hub", Frame: put(0, 2, 0, 0).Frame,
			Mounts: map[string]Mount{"pin": round(put(0, 0, 1, 0), Pin, .5, 0, 4)}}},
		Exported: []ExportedMount{{Name: "out", Child: MountRef{"hub", "pin"}, Offset: put(0, 0, 1, 0).Frame,
			Expected: round(put(0, 2, 2, 0), Pin, .5, -1, 3), Tolerance: tight}},
	}
	eye := func(name string) *Assembly {
		return &Assembly{Name: name, Mounts: map[string]Mount{"eye": round(put(10, 2, 2, 0), Bore, .6, -1, 3)}}
	}
	mate := Mate{Name: "one", A: MountRef{"arm", "out"}, B: MountRef{"rod", "eye"}, Tolerance: tight.FrameTolerance, EngagementM: 4}
	root := &Assembly{Name: "root", Children: []*Assembly{arm, eye("rod"), eye("other")}, Mates: []Mate{mate}}
	says(t, "met", CheckReference(root), "")
	mate.Name, mate.B.Child = "two", "other"
	root.Mates = append(root.Mates, mate)
	says(t, "met twice", CheckReference(root), "root/two: seat is already assigned")
	root.Children = append(root.Children, &Assembly{Name: "spare", Mounts: map[string]Mount{"pin": round(put(10, 2, 2, 0), Pin, .5, -1, 3)}})
	root.Mates[1].A, root.Mates[1].B = MountRef{"spare", "pin"}, MountRef{"rod", "eye"}
	says(t, "two pins in one eye", CheckReference(root), "root/two: seat is already assigned")
}

// TestExportsAreRefusedByName
//
//	tests: CheckReference
//	behaviour: an export that isn't what was expected says which part of it is wrong
//	ft:id=scene.assembly.fit.exports_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestExportsAreRefusedByName(t *testing.T) {
	const invalid = "root/out: invalid export or missing mount"
	const role = "root/out: export interface does not match expected role"
	const axis = "root/out: cylindrical export offset must preserve its axis"
	for name, tc := range map[string]struct {
		spoil func(*ExportedMount)
		want  string
	}{
		"as expected":     {func(*ExportedMount) {}, ""},
		"no name":         {func(e *ExportedMount) { e.Name = "" }, "root/: invalid export or missing mount"},
		"taken":           {func(e *ExportedMount) { e.Name = "own" }, "root/own: invalid export or missing mount"},
		"nothing there":   {func(e *ExportedMount) { e.Child.Name = "gone" }, invalid},
		"expects no size": {func(e *ExportedMount) { e.Expected.Cylinder.RadiusM = 0 }, invalid},
		"offset scale":    {func(e *ExportedMount) { e.Offset.Scale = 2 }, invalid},
		"tolerance":       {func(e *ExportedMount) { e.Tolerance.MaxPosErrM = -1 }, invalid},
		"radius limit":    {func(e *ExportedMount) { e.Tolerance.RadiusTolM = -1 }, invalid},
		"span limit":      {func(e *ExportedMount) { e.Tolerance.SpanTolM = -1 }, invalid},
		"span no number":  {func(e *ExportedMount) { e.Tolerance.SpanTolM = math.NaN() }, invalid},
		"expects none":    {func(e *ExportedMount) { e.Expected.Cylinder = nil }, role},
		"expects a bore":  {func(e *ExportedMount) { e.Expected.Cylinder.Role = Bore }, role},
		"moved aside":     {func(e *ExportedMount) { e.Offset = put(1, 0, 0, 0).Frame }, axis},
		"moved a hair":    {func(e *ExportedMount) { e.Offset, e.Tolerance.MaxPosErrM = put(1e-8, 0, 0, 0).Frame, 1e-7 }, ""},
		"spun":            {func(e *ExportedMount) { e.Offset = maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.ZAxis, 1), 1) }, ""},
		"tipped":          {func(e *ExportedMount) { e.Offset = put(0, 0, 0, .1).Frame }, axis},
		"elsewhere":       {func(e *ExportedMount) { e.Expected.Frame = put(0, 0, 1, 0).Frame }, "root/out: position-error outside tolerance"},
		"other radius":    {func(e *ExportedMount) { e.Expected.Cylinder.RadiusM = 2 }, "root/out: radius-error outside tolerance"},
		"other start":     {func(e *ExportedMount) { e.Expected.Cylinder.SpanM[0] = -1 }, "root/out: span-error outside tolerance"},
		"other end":       {func(e *ExportedMount) { e.Expected.Cylinder.SpanM[1] = 5 }, "root/out: span-error outside tolerance"},
		"faces elsewhere": {func(e *ExportedMount) { e.Expected.Frame = put(0, 0, 0, .1).Frame }, "root/out: rotation-error outside tolerance"},
	} {
		out := ExportedMount{Name: "out", Child: MountRef{"leaf", "pin"}, Expected: round(Mount{}, Pin, 1, 0, 4)}
		tc.spoil(&out)
		root := &Assembly{Name: "root", Mounts: map[string]Mount{"own": {}}, Exported: []ExportedMount{out},
			Children: []*Assembly{{Name: "leaf", Mounts: map[string]Mount{"pin": round(Mount{}, Pin, 1, 0, 4)}}}}
		says(t, name, CheckReference(root), tc.want)
	}
	plain := &Assembly{Name: "root", Children: []*Assembly{{Name: "leaf", Mounts: map[string]Mount{"flat": put(1, 0, 0, .2)}}},
		Exported: []ExportedMount{{Name: "out", Child: MountRef{"leaf", "flat"}, Expected: put(1, 0, 0, 0)}}}
	says(t, "a plain mount turned", CheckReference(plain), "root/out: rotation-error outside tolerance")
}

// TestRigidRefusesMirrorsAndStretches
//
//	tests: Rigid
//	behaviour: a frame is rigid when it is finite, square, right-handed and not scaled
//	ft:id=scene.assembly.fit.rigid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestRigidRefusesMirrorsAndStretches(t *testing.T) {
	x, y, z := maths.XAxis, maths.YAxis, maths.ZAxis
	for _, tc := range []struct {
		name  string
		frame maths.Subspace
		want  bool
	}{
		{"nothing said", maths.Subspace{}, true},
		{"turned", put(1, 2, 3, 2).Frame, true},
		{"scaled", maths.Subspace{Scale: 1.5}, false},
		{"nowhere", maths.Subspace{Origin: maths.V(0, math.NaN(), 0)}, false},
		{"mirrored", maths.Subspace{Orientation: maths.Orientation{X: x, Y: y, Z: z.Scale(-1)}}, false},
		{"leaning", maths.Subspace{Orientation: maths.Orientation{X: x, Y: maths.V(.6, .8, 0), Z: z}}, false},
		{"stretched and squeezed", maths.Subspace{Orientation: maths.Orientation{X: x.Scale(2), Y: y.Scale(.5), Z: z}}, false},
		{"sheared", maths.Subspace{Orientation: maths.Orientation{X: maths.V(1, .5, 0), Y: y, Z: z}}, false},
		{"leaning a hair", maths.Subspace{Orientation: maths.Orientation{X: maths.V(math.Sqrt(1-1e-10), 1e-5, 0), Y: y, Z: z}}, false},
		{"stretched X", maths.Subspace{Orientation: maths.Orientation{X: x.Scale(2), Y: y, Z: z}}, false},
		{"stretched Y", maths.Subspace{Orientation: maths.Orientation{X: x, Y: y.Scale(2), Z: z}}, false},
		{"stretched Z", maths.Subspace{Orientation: maths.Orientation{X: x, Y: y, Z: z.Scale(2)}}, false},
	} {
		if got := Rigid(tc.frame); got != tc.want {
			t.Errorf("%s: rigid is %v", tc.name, got)
		}
	}
	says(t, "a report of nothing", FitReport{}, "")
}

// TestMatesNameTwoSeatsThatAreThere
//
//	tests: CheckReference
//	behaviour: a mate with no name, a mount that isn't there, or one mount twice is refused
//	ft:id=scene.assembly.fit.mate_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestMatesNameTwoSeatsThatAreThere(t *testing.T) {
	for name, tc := range map[string]struct {
		spoil func(*Mate)
		want  string
	}{
		"good":      {func(*Mate) {}, ""},
		"no name":   {func(m *Mate) { m.Name = "" }, "root/: invalid mate or missing mount"},
		"no first":  {func(m *Mate) { m.A.Name = "gone" }, "root/mate: invalid mate or missing mount"},
		"no second": {func(m *Mate) { m.B.Child = "gone" }, "root/mate: invalid mate or missing mount"},
		"itself":    {func(m *Mate) { m.B = m.A }, "root/mate: invalid mate or missing mount"},
	} {
		root := pair(Mount{}, Mount{}, Mate{})
		tc.spoil(&root.Mates[0])
		says(t, name, CheckReference(root), tc.want)
	}
}
