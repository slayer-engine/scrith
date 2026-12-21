package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Built-in feature names assigned by RotaryBlock.
const (
	FeatureHousing Feature = "rotor-housing"
	FeatureRotor   Feature = "rotor"
	FeatureIron    Feature = "side-iron"
)

// ErrInvalidRotaryBlock is returned when RotaryBlockSpec dimensions or rotor
// count are invalid.
var ErrInvalidRotaryBlock = errors.New("warp: invalid rotary block parameters")

// RotaryBlockSpec declares an N-rotor Wankel / epitrochoid rotary block along
// the local Z axis. RotorCount is an arbitrary integer >= 1 (1, 2, 3, 4, 6, 12, ...).
type RotaryBlockSpec struct {
	RotorCount     int     // arbitrary number of stacked rotor chambers (>= 1)
	GeneratingRadM float64 // epitrochoid generating radius R (metres)
	EccentricityM  float64 // eccentric throw e (must satisfy 0 < e < R/2)
	ChamberWidthM  float64 // axial width of each rotor housing (metres)
	IronThicknessM float64 // thickness of intermediate/end side irons (metres)
	WallThicknessM float64 // outer housing wall thickness beyond epitrochoid
}

// RotaryBlock is a checked N-rotor Wankel solid implementing warp.Solid with
// exported eccentric-shaft and per-rotor chamber attachment frames.
type RotaryBlock struct {
	spec   RotaryBlockSpec
	frames map[string]maths.Subspace
	bounds maths.Box
}

var (
	_ Solid       = (*RotaryBlock)(nil)
	_ shape.Shape = (*RotaryBlock)(nil)
)

// NewRotaryBlock validates spec and builds an N-rotor Wankel block solid.
func NewRotaryBlock(spec RotaryBlockSpec) (*RotaryBlock, error) {
	if spec.RotorCount < 1 || spec.RotorCount > 64 {
		return nil, fmt.Errorf("%w: RotorCount must be in [1, 64]", ErrInvalidRotaryBlock)
	}
	if !finiteNumber(spec.GeneratingRadM) || spec.GeneratingRadM <= 0 {
		return nil, fmt.Errorf("%w: GeneratingRadM must be positive", ErrInvalidRotaryBlock)
	}
	if !finiteNumber(spec.EccentricityM) || spec.EccentricityM <= 0 || spec.EccentricityM >= spec.GeneratingRadM*0.5 {
		return nil, fmt.Errorf("%w: EccentricityM must be in (0, R/2)", ErrInvalidRotaryBlock)
	}
	if !finiteNumber(spec.ChamberWidthM) || spec.ChamberWidthM <= 0 {
		return nil, fmt.Errorf("%w: ChamberWidthM must be positive", ErrInvalidRotaryBlock)
	}
	if !finiteNumber(spec.IronThicknessM) || spec.IronThicknessM <= 0 {
		return nil, fmt.Errorf("%w: IronThicknessM must be positive", ErrInvalidRotaryBlock)
	}
	if !finiteNumber(spec.WallThicknessM) || spec.WallThicknessM <= 0 {
		return nil, fmt.Errorf("%w: WallThicknessM must be positive", ErrInvalidRotaryBlock)
	}

	pitch := spec.ChamberWidthM + spec.IronThicknessM
	totalZ := float64(spec.RotorCount)*spec.ChamberWidthM + float64(spec.RotorCount+1)*spec.IronThicknessM
	halfZ := totalZ * 0.5
	reach := spec.GeneratingRadM + spec.EccentricityM + spec.WallThicknessM

	frames := make(map[string]maths.Subspace, spec.RotorCount+2)
	id := maths.Orientation{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}
	frames["eccentric-front"] = maths.NewSubspace(maths.V(0, 0, -halfZ), id, 1)
	frames["eccentric-rear"] = maths.NewSubspace(maths.V(0, 0, halfZ), id, 1)
	for i := range spec.RotorCount {
		z := -halfZ + spec.IronThicknessM + spec.ChamberWidthM*0.5 + float64(i)*pitch
		frames[fmt.Sprintf("rotor-%d-center", i+1)] = maths.NewSubspace(maths.V(0, 0, z), id, 1)
	}

	return &RotaryBlock{
		spec:   spec,
		frames: frames,
		bounds: maths.Box{Min: maths.V(-reach, -reach, -halfZ), Max: maths.V(reach, reach, halfZ)},
	}, nil
}

// Bounds returns a conservative axis-aligned bounding box around the stack.
func (rb *RotaryBlock) Bounds() maths.Box { return rb.bounds }

// Frames returns exported eccentric-shaft and per-rotor chamber frames.
func (rb *RotaryBlock) Frames() map[string]maths.Subspace {
	out := make(map[string]maths.Subspace, len(rb.frames))
	for k, v := range rb.frames {
		out[k] = v
	}
	return out
}

// Spec returns a copy of the validated RotaryBlockSpec.
func (rb *RotaryBlock) Spec() RotaryBlockSpec { return rb.spec }

// epitrochoidRadius approximates the outer peanut-shaped Wankel chamber radius
// at azimuth theta: R + e*cos(2*theta) gives the classic 2-lobe waist.
func (rb *RotaryBlock) epitrochoidRadius(theta float64) float64 {
	return rb.spec.GeneratingRadM + rb.spec.EccentricityM*math.Cos(2*theta)
}

// housingDist returns a conservative signed distance from p to the rotor
// housing, and which part is nearest. Along Z the block repeats a cell of
// side iron then chamber: the iron is solid to the outer wall, and the
// chamber is a hollow shell following the epitrochoid. The distance is
// divided by the steepest slope of the waist so it never overstates.
func (rb *RotaryBlock) housingDist(p maths.Vec) (float64, Feature) {
	halfZ := rb.bounds.Max.Z
	pitch := rb.spec.ChamberWidthM + rb.spec.IronThicknessM
	axial := math.Abs(p.Z) - halfZ
	r := math.Hypot(p.X, p.Y)
	theta := math.Atan2(p.Y, p.X)
	outerR := rb.epitrochoidRadius(theta) + rb.spec.WallThicknessM
	innerR := rb.epitrochoidRadius(theta)

	// Map Z into repeating [side iron | chamber] cell.
	localZ := p.Z + halfZ
	if localZ < 0 {
		localZ = 0
	} else if localZ > 2*halfZ {
		localZ = 2 * halfZ
	}
	cellZ := math.Mod(localZ, pitch)
	inIron := cellZ < rb.spec.IronThicknessM || localZ >= float64(rb.spec.RotorCount)*pitch

	var radial float64
	feat := FeatureHousing
	if inIron {
		radial = r - outerR
		feat = FeatureIron
	} else {
		// Hollow epitrochoid chamber wall.
		radial = math.Max(r-outerR, innerR-r)
	}
	// Conservative Lipschitz scale for the cos(2*theta) waist slope.
	slope := math.Hypot(1, 2*rb.spec.EccentricityM/math.Max(rb.spec.GeneratingRadM, 1e-6))
	raw := math.Hypot(math.Max(radial, 0), math.Max(axial, 0)) + math.Min(math.Max(radial, axial), 0)
	return raw / slope, feat
}

// Distance returns the conservative signed distance estimate at point.
func (rb *RotaryBlock) Distance(point maths.Vec) float64 {
	d, _ := rb.housingDist(point)
	return d
}

// Normal returns the outward unit geometric normal via central differences.
func (rb *RotaryBlock) Normal(point maths.Vec) maths.Vec {
	eps := math.Max(1e-5, rb.spec.GeneratingRadM*1e-4)
	ex := maths.V(eps, 0, 0)
	ey := maths.V(0, eps, 0)
	ez := maths.V(0, 0, eps)
	grad := maths.V(
		rb.Distance(point.Add(ex))-rb.Distance(point.Sub(ex)),
		rb.Distance(point.Add(ey))-rb.Distance(point.Sub(ey)),
		rb.Distance(point.Add(ez))-rb.Distance(point.Sub(ez)),
	)
	if grad.Len() > 1e-12 {
		return grad.Unit()
	}
	return maths.ZAxis
}

// GeometricNormal returns the unperturbed outward unit geometric normal.
func (rb *RotaryBlock) GeometricNormal(point maths.Vec) maths.Vec { return rb.Normal(point) }

// Surface resolves outward normal and owning logical feature.
func (rb *RotaryBlock) Surface(point maths.Vec) SurfaceSample {
	_, feat := rb.housingDist(point)
	return SurfaceSample{Normal: rb.Normal(point), Feature: feat}
}
