package warp

import (
	"errors"
	"fmt"
	"iter"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

// SolidGroup, MateFrame, and sculpting verification refusals.
var (
	ErrInvalidMate      = errors.New("warp: invalid mate frame")
	ErrEmptyGroup       = errors.New("warp: group requires at least one part")
	ErrInvalidPart      = errors.New("warp: group part requires a name and either a solid or sub-group")
	ErrDuplicatePart    = errors.New("warp: duplicate part name in group")
	ErrEnvelopeExceeded = errors.New("warp: solid exceeds allowed envelope")
)

// MateFrame declares a checked local attachment point and right-handed basis
// where a sub-group (wheel, tail lamp, spoiler, gill panel) mates to a
// larger host object. Axes.Z is the outward mounting normal (e.g., fascia
// normal or axle outward axis), Axes.Y is local up, and Axes.X = Y cross Z.
type MateFrame struct {
	Name      string
	Origin    maths.Vec
	Axes      maths.Orientation
	Clearance float64 // optional design radial/axial clearance in metres
}

// NewMateFrame builds a checked right-handed MateFrame from a mounting origin,
// outward normal, and reference up direction.
func NewMateFrame(name string, origin, normal, up maths.Vec,
	clearance float64) (MateFrame, error) {
	if name == "" {
		return MateFrame{}, fmt.Errorf("%w: mate name is required", ErrInvalidMate)
	}
	if !origin.Finite() || !normal.Finite() || !up.Finite() {
		return MateFrame{}, fmt.Errorf("%w %q: origin, normal, and up must be finite",
			ErrInvalidMate, name)
	}
	if !finiteNumber(clearance) || clearance < 0 {
		return MateFrame{}, fmt.Errorf("%w %q: clearance %g must be finite and nonnegative",
			ErrInvalidMate, name, clearance)
	}
	nLen := normal.Len()
	if !(nLen > minTangentLen) {
		return MateFrame{}, fmt.Errorf("%w %q: mounting normal is zero",
			ErrInvalidMate, name)
	}
	if !(up.Len() > minTangentLen) {
		return MateFrame{}, fmt.Errorf("%w %q: up vector is zero",
			ErrInvalidMate, name)
	}
	axes, err := orthonormalFromAxis(normal.Scale(1/nLen), up)
	if err != nil {
		return MateFrame{}, fmt.Errorf("%w %q: %v", ErrInvalidMate, name, err)
	}
	return MateFrame{
		Name:      name,
		Origin:    origin,
		Axes:      axes,
		Clearance: clearance,
	}, nil
}

// IdentityMate returns a checked MateFrame at the origin aligned with world axes.
func IdentityMate(name string) (MateFrame, error) {
	return NewMateFrame(name, maths.Vec{}, maths.ZAxis, maths.Up, 0)
}

// Subspace converts the mate frame into a unit-scale rigid maths.Subspace.
func (mate MateFrame) Subspace() maths.Subspace {
	return maths.NewSubspace(mate.Origin, mate.Axes, 1)
}

// ToWorld transforms a point from the mated part's local space into host space.
func (mate MateFrame) ToWorld(local maths.Vec) maths.Vec {
	return mate.Origin.Add(mate.Axes.Out(local))
}

// ToLocal transforms a point from host space into the mated part's local space.
func (mate MateFrame) ToLocal(host maths.Vec) maths.Vec {
	return mate.Axes.In(host.Sub(mate.Origin))
}

// valid reports whether mate has finite origin, nonnegative clearance, and an
// orthonormal basis.
func (mate MateFrame) valid() bool {
	if mate.Name == "" || !mate.Origin.Finite() ||
		!finiteNumber(mate.Clearance) || mate.Clearance < 0 {
		return false
	}
	const eps = 1e-4
	x, y, z := mate.Axes.X, mate.Axes.Y, mate.Axes.Z
	return x.Finite() && y.Finite() && z.Finite() &&
		math.Abs(x.Len()-1) < eps && math.Abs(y.Len()-1) < eps &&
		math.Abs(z.Len()-1) < eps && math.Abs(x.Dot(y)) < eps &&
		math.Abs(y.Dot(z)) < eps && math.Abs(z.Dot(x)) < eps
}

// PartSpec describes one leaf solid or nested sub-group mated inside an
// SolidGroup. Set exactly one of Solid or Sub.
type PartSpec struct {
	Name     string
	Mate     MateFrame
	Solid    Solid
	Sub      *SolidGroup
	Albedo   maths.Light
	Emission maths.Light
	Grain    float64 // optional explicit Scrooge detail scale in metres
}

// SolidGroupSpec declares a hierarchical multi-component group with defined
// mate points and Scrooge level-of-detail metadata.
type SolidGroupSpec struct {
	Name  string
	Parts []PartSpec
}

// PlacedPart is one leaf Solid with its composed rigid placement in the root
// group's coordinate frame.
type PlacedPart struct {
	Path  string
	Mate  MateFrame
	Space maths.Subspace
	Solid Solid
}

type groupChild struct {
	name      string
	mate      MateFrame
	solid     Solid
	sub       *SolidGroup
	worldBox  maths.Box
	aggregate scrooge.Aggregate
}

// SolidGroup is a checked multi-component object whose parts mate at explicit
// MateFrames and implement scrooge.Node so distant views pay only for the
// coarse aggregate while close-ups resolve intricate sub-groups lazily.
type SolidGroup struct {
	name      string
	children  []groupChild
	aggregate scrooge.Aggregate
}

// NewSolidGroup validates part names, mate frames, and geometry, computing exact
// conservative Scrooge aggregate bounds, albedo, summed emission, and grain.
func NewSolidGroup(spec SolidGroupSpec) (*SolidGroup, error) {
	if spec.Name == "" {
		return nil, fmt.Errorf("%w: group name is required", ErrInvalidPart)
	}
	if len(spec.Parts) == 0 {
		return nil, fmt.Errorf("%w %q", ErrEmptyGroup, spec.Name)
	}

	seen := make(map[string]struct{}, len(spec.Parts))
	children := make([]groupChild, 0, len(spec.Parts))
	var overall maths.Box
	var sumEmission maths.Light
	var sumAlbedo maths.Light
	var weightSum float64
	minGrain := math.Inf(1)

	for i, part := range spec.Parts {
		if part.Name == "" {
			return nil, fmt.Errorf("%w: part %d has empty name", ErrInvalidPart, i)
		}
		if _, dup := seen[part.Name]; dup {
			return nil, fmt.Errorf("%w: %q in %q", ErrDuplicatePart, part.Name, spec.Name)
		}
		seen[part.Name] = struct{}{}
		if (part.Solid == nil) == (part.Sub == nil) {
			return nil, fmt.Errorf("%w: %q must set exactly one of Solid or Sub",
				ErrInvalidPart, part.Name)
		}
		if !part.Mate.valid() {
			return nil, fmt.Errorf("%w: part %q has invalid mate frame %q",
				ErrInvalidMate, part.Name, part.Mate.Name)
		}
		if !finiteNumber(part.Grain) || part.Grain < 0 {
			return nil, fmt.Errorf("%w: part %q grain %g must be finite and nonnegative",
				ErrInvalidPart, part.Name, part.Grain)
		}

		var localBox maths.Box
		var agg scrooge.Aggregate
		if part.Solid != nil {
			localBox = part.Solid.Bounds()
			worldBox := transformBox(localBox, part.Mate.Subspace())
			agg = scrooge.Aggregate{
				Box:      worldBox,
				Albedo:   part.Albedo,
				Emission: part.Emission,
				Grain:    0, // leaf node has no finer layer under it
			}
			children = append(children, groupChild{
				name:      part.Name,
				mate:      part.Mate,
				solid:     part.Solid,
				worldBox:  worldBox,
				aggregate: agg,
			})
		} else {
			subAgg := part.Sub.Aggregate()
			worldBox := transformBox(subAgg.Box, part.Mate.Subspace())
			agg = scrooge.Aggregate{
				Box:      worldBox,
				Albedo:   subAgg.Albedo,
				Emission: subAgg.Emission,
				Grain:    subAgg.Grain,
			}
			children = append(children, groupChild{
				name:      part.Name,
				mate:      part.Mate,
				sub:       part.Sub,
				worldBox:  worldBox,
				aggregate: agg,
			})
		}

		if i == 0 {
			overall = agg.Box
		} else {
			overall = joinBoxes(overall, agg.Box)
		}
		sumEmission = sumEmission.Add(agg.Emission)
		area := boxSurfaceArea(agg.Box)
		sumAlbedo = sumAlbedo.Add(agg.Albedo.Scale(area))
		weightSum += area

		childGrain := part.Grain
		if childGrain == 0 {
			childGrain = agg.Size()
		}
		if childGrain > 0 && childGrain < minGrain {
			minGrain = childGrain
		}
	}

	meanAlbedo := maths.Light{}
	if weightSum > 0 {
		meanAlbedo = sumAlbedo.Scale(1 / weightSum)
	}
	if math.IsInf(minGrain, 1) {
		minGrain = 0
	}

	return &SolidGroup{
		name:     spec.Name,
		children: children,
		aggregate: scrooge.Aggregate{
			Box:      overall,
			Emission: sumEmission,
			Albedo:   meanAlbedo,
			Grain:    minGrain,
		},
	}, nil
}

// Name returns the group's identifier.
func (group *SolidGroup) Name() string { return group.name }

// Aggregate implements scrooge.Node: conservative box, summed emission,
// area-weighted mean albedo, and finest next-layer grain without building
// lower geometry.
func (group *SolidGroup) Aggregate() scrooge.Aggregate {
	return group.aggregate
}

// Coverage implements scrooge.Node with a conservative underestimate in [0, 1]
// so visible sub-groups are never falsely culled.
func (group *SolidGroup) Coverage(cell float64) float64 {
	if !finiteNumber(cell) || !(cell > 0) {
		return 0
	}
	size := group.aggregate.Size()
	if !(size > 0) {
		return 0
	}
	ratio := size / cell
	if ratio >= 1 {
		return 0.5 // conservative lower bound for an arbitrary hollow/open group
	}
	return 0.5 * ratio * ratio
}

// Detail implements scrooge.Node: yields immediate child nodes only when the
// requested footprint is fine enough to resolve this group (keeping
// scrooge.Frugal satisfied at every camera distance).
func (group *SolidGroup) Detail(at scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(yield func(scrooge.Node) bool) {
		width := at.WidthAt(at.Nearest(group.aggregate.Box))
		if width > group.aggregate.Size() {
			return
		}
		for i := range group.children {
			child := &group.children[i]
			var node scrooge.Node
			if child.sub != nil {
				node = placedGroupNode{
					group: child.sub,
					space: child.mate.Subspace(),
					agg:   child.aggregate,
				}
			} else {
				node = leafNode{agg: child.aggregate}
			}
			if !yield(node) {
				return
			}
		}
	}
}

// placedGroupNode adapts a mated sub-SolidGroup into the parent's world frame
// for Scrooge traversal without mutating the reusable sub-SolidGroup.
type placedGroupNode struct {
	group *SolidGroup
	space maths.Subspace
	agg   scrooge.Aggregate
}

// Aggregate returns the transformed conservative aggregate of the placed sub-group.
func (n placedGroupNode) Aggregate() scrooge.Aggregate { return n.agg }

// Coverage delegates conservative cell coverage to the wrapped sub-group.
func (n placedGroupNode) Coverage(cell float64) float64 {
	return n.group.Coverage(cell)
}

// Detail expands the placed sub-group in host coordinates when resolved by at.
func (n placedGroupNode) Detail(at scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(yield func(scrooge.Node) bool) {
		width := at.WidthAt(at.Nearest(n.agg.Box))
		if width > n.agg.Size() {
			return
		}
		localFrom := n.space.In(at.From)
		localFootprint := scrooge.Footprint{
			From:   localFrom,
			Width:  at.Width,
			Spread: at.Spread,
		}
		for child := range n.group.Detail(localFootprint) {
			cAgg := child.Aggregate()
			worldAgg := scrooge.Aggregate{
				Box:      transformBox(cAgg.Box, n.space),
				Emission: cAgg.Emission,
				Albedo:   cAgg.Albedo,
				Grain:    cAgg.Grain,
			}
			if sub, ok := child.(placedGroupNode); ok {
				if !yield(placedGroupNode{
					group: sub.group,
					space: composeSubspace(n.space, sub.space),
					agg:   worldAgg,
				}) {
					return
				}
				continue
			}
			if !yield(leafNode{agg: worldAgg}) {
				return
			}
		}
	}
}

// leafNode is a terminal scrooge.Node representing one leaf Solid.
type leafNode struct {
	agg scrooge.Aggregate
}

// Aggregate returns the leaf solid's conservative aggregate.
func (n leafNode) Aggregate() scrooge.Aggregate { return n.agg }

// Coverage returns a conservative underestimate of cell coverage for the leaf solid.
func (n leafNode) Coverage(cell float64) float64 {
	if !finiteNumber(cell) || !(cell > 0) {
		return 0
	}
	size := n.agg.Size()
	if !(size > 0) {
		return 0
	}
	ratio := size / cell
	if ratio >= 1 {
		return 0.5
	}
	return 0.5 * ratio * ratio
}

// Detail yields no children because a leaf solid has no finer layer beneath it.
func (n leafNode) Detail(scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(func(scrooge.Node) bool) {}
}

// Parts recursively flattens all leaf Solids with their composed world-space
// placements relative to the root group.
func (group *SolidGroup) Parts() []PlacedPart {
	var out []PlacedPart
	group.collectParts("", maths.Local(), &out)
	return out
}

// collectParts walks nested sub-groups and appends flattened leaf placements.
func (group *SolidGroup) collectParts(prefix string, parent maths.Subspace,
	out *[]PlacedPart) {
	for i := range group.children {
		child := &group.children[i]
		path := child.name
		if prefix != "" {
			path = prefix + "/" + child.name
		}
		composed := composeSubspace(parent, child.mate.Subspace())
		if child.sub != nil {
			child.sub.collectParts(path, composed, out)
			continue
		}
		*out = append(*out, PlacedPart{
			Path:  path,
			Mate:  child.mate,
			Space: composed,
			Solid: child.solid,
		})
	}
}

// composeSubspace composes rigid outer(inner(p)) transformations using maths.Subspace.Within.
func composeSubspace(outer, inner maths.Subspace) maths.Subspace {
	return inner.Within(outer)
}

// transformBox computes the tight axis-aligned box enclosing all 8 corners of
// localBox transformed by space.
func transformBox(localBox maths.Box, space maths.Subspace) maths.Box {
	xs := [2]float64{localBox.Min.X, localBox.Max.X}
	ys := [2]float64{localBox.Min.Y, localBox.Max.Y}
	zs := [2]float64{localBox.Min.Z, localBox.Max.Z}
	first := true
	var out maths.Box
	for _, x := range xs {
		for _, y := range ys {
			for _, z := range zs {
				p := space.Out(maths.V(x, y, z))
				if first {
					out = maths.Box{Min: p, Max: p}
					first = false
				} else {
					out = joinBoxes(out, maths.Box{Min: p, Max: p})
				}
			}
		}
	}
	return out
}

// boxSurfaceArea returns 2*(dx*dy + dy*dz + dz*dx) for area-weighted albedo.
func boxSurfaceArea(box maths.Box) float64 {
	d := box.Max.Sub(box.Min)
	return 2 * (d.X*d.Y + d.Y*d.Z + d.Z*d.X)
}

// CheckEnvelope verifies that solid.Bounds() fits strictly inside envelope on
// every axis, returning a self-diagnosing error naming the offending axis and
// overshoot in millimetres (e.g., catching wheel spokes proud of a tire face).
func CheckEnvelope(solid Solid, envelope maths.Box) error {
	if solid == nil {
		return ErrNilSolid
	}
	box := solid.Bounds()
	for _, check := range []struct {
		axis string
		over float64
	}{
		{"-X", envelope.Min.X - box.Min.X},
		{"+X", box.Max.X - envelope.Max.X},
		{"-Y", envelope.Min.Y - box.Min.Y},
		{"+Y", box.Max.Y - envelope.Max.Y},
		{"-Z", envelope.Min.Z - box.Min.Z},
		{"+Z", box.Max.Z - envelope.Max.Z},
	} {
		if check.over > 0 {
			return fmt.Errorf("%w on %s by %.2f mm (bounds %v outside %v)",
				ErrEnvelopeExceeded, check.axis, check.over*1000, box, envelope)
		}
	}
	return nil
}

// SeatReport summarizes built-in sculpting seat/socket probes evaluated in a
// MateFrame (verifying open bore, wall engagement, depth seating, and no face
// protruding proud past z = +clearance).
type SeatReport struct {
	BoreOpen      bool    // true if axis at depth/2 has positive distance (open bore)
	WallSolid     bool    // true if ring at wallRadius has negative distance (solid wall)
	SeatedAtDepth bool    // true if wall engages at -depth
	NoProtrusion  bool    // true if probe in front of mate plane (+clearance) is outside
	BoreDistance  float64 // signed distance at (0, 0, -depth/2)
	WallDistance  float64 // signed distance at (wallRadius, 0, -depth/2)
	FrontDistance float64 // signed distance at (wallRadius, 0, +frontProbe)
	WallFeature   Feature // resolved feature on the wall probe
}

// OK reports whether every seat check passed.
func (report SeatReport) OK() bool {
	return report.BoreOpen && report.WallSolid &&
		report.SeatedAtDepth && report.NoProtrusion
}

// ProbeSeat evaluates deterministic sculpting probes in frame's local space
// (Z = outward mounting normal) to verify a hollow socket, lamp housing, or
// mated bezel without writing per-study probe harnesses.
func ProbeSeat(solid Solid, frame MateFrame, wallRadius, depth float64) SeatReport {
	if solid == nil || !finiteNumber(wallRadius) || !(wallRadius > 0) ||
		!finiteNumber(depth) || !(depth > 0) {
		return SeatReport{}
	}
	midZ := -0.5 * depth
	frontZ := frame.Clearance + 1e-3

	borePt := frame.ToWorld(maths.V(0, 0, midZ))
	wallPt := frame.ToWorld(maths.V(wallRadius, 0, midZ))
	deepPt := frame.ToWorld(maths.V(wallRadius, 0, -depth+1e-4))
	frontPt := frame.ToWorld(maths.V(wallRadius, 0, frontZ))

	dBore := solid.Distance(borePt)
	dWall := solid.Distance(wallPt)
	dDeep := solid.Distance(deepPt)
	dFront := solid.Distance(frontPt)
	wallFeat := solid.Surface(wallPt).Feature

	return SeatReport{
		BoreOpen:      dBore > 0,
		WallSolid:     dWall < 0,
		SeatedAtDepth: dDeep <= 0,
		NoProtrusion:  dFront > 0,
		BoreDistance:  dBore,
		WallDistance:  dWall,
		FrontDistance: dFront,
		WallFeature:   wallFeat,
	}
}

var (
	_ scrooge.Node = (*SolidGroup)(nil)
	_ scrooge.Node = placedGroupNode{}
	_ scrooge.Node = leafNode{}
)
