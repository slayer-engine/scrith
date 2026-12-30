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

// waist returns how far radius r at azimuth theta lies outside the chamber's wall, measured
// along the radius. The wall is the classic two-lobed epitrochoid, R + e*cos(2*theta). Inside
// its narrowest circle the waist fades out towards the axis, where it would otherwise turn
// ever faster with theta; the wall itself is where it was.
func (rb *RotaryBlock) waist(r, theta float64) float64 {
	narrowest := rb.spec.GeneratingRadM - rb.spec.EccentricityM
	lobe := rb.spec.EccentricityM * math.Cos(2*theta) * math.Min(r/narrowest, 1)
	return r - rb.spec.GeneratingRadM - lobe
}

// steepness is the most that waist changes per metre, anywhere. With k the eccentricity over
// the narrowest radius, its gradient at that circle and within is (1 - k cos, 2k sin), and
// that is longest at cos = -1, or at cos = -1/(3k) where k is a third or more. Outside the
// circle it is no longer than it is there.
func (rb *RotaryBlock) steepness() float64 {
	k := rb.spec.EccentricityM / (rb.spec.GeneratingRadM - rb.spec.EccentricityM)
	if k < 1.0/3 {
		return 1 + k
	}
	return math.Sqrt(4.0/3 + 4*k*k)
}

// extrude joins a distance across the axis with a distance along it into one solid's.
func extrude(across, along float64) float64 {
	return math.Hypot(math.Max(across, 0), math.Max(along, 0)) + math.Min(math.Max(across, along), 0)
}

// housingDist returns a conservative signed distance from p to the rotor
// housing, and which part is nearest. The block is one solid prism out to the
// outer wall with a chamber hollowed out of it for each rotor, so side irons
// and housings join without a jump. The distance is divided by the steepest
// slope of the waist so it never overstates.
func (rb *RotaryBlock) housingDist(p maths.Vec) (float64, Feature) {
	halfZ := rb.bounds.Max.Z
	pitch := rb.spec.ChamberWidthM + rb.spec.IronThicknessM
	wall := rb.waist(math.Hypot(p.X, p.Y), math.Atan2(p.Y, p.X))
	block := extrude(wall-rb.spec.WallThicknessM, math.Abs(p.Z)-halfZ)

	// The nearest chamber along the axis, measured from the first iron's face.
	alongZ := p.Z + halfZ
	first := rb.spec.IronThicknessM + rb.spec.ChamberWidthM*0.5
	nth := math.Min(math.Max(math.Round((alongZ-first)/pitch), 0), float64(rb.spec.RotorCount-1))
	chamber := extrude(wall, math.Abs(alongZ-first-nth*pitch)-rb.spec.ChamberWidthM*0.5)

	feat := FeatureHousing
	cellZ := math.Mod(math.Min(math.Max(alongZ, 0), 2*halfZ), pitch)
	if cellZ < rb.spec.IronThicknessM || alongZ >= float64(rb.spec.RotorCount)*pitch {
		feat = FeatureIron
	}
	return math.Max(block, -chamber) / rb.steepness(), feat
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
