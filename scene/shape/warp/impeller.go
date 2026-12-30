package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Built-in feature names assigned by Impeller when left empty in ImpellerSpec.
const (
	FeatureHub   Feature = "hub"
	FeatureBlade Feature = "blade"
)

// ErrInvalidImpeller is returned when ImpellerSpec dimensions or blade counts
// are outside the representable periodic wheel domain.
var ErrInvalidImpeller = errors.New("warp: invalid impeller parameters")

// ImpellerSpec declares a checked periodic centrifugal impeller / turbine
// wheel centered on the local Z axis (backplate at -AxialWidth/2, nose cone
// at +AxialWidth/2). Distance evaluation uses exact angular sector folding so
// cost is O(1) independent of BladeCount.
type ImpellerSpec struct {
	// HubRadius is the backplate hub radius at z = -AxialWidth/2 (metres).
	HubRadius float64
	// TipRadius is the outer blade tip radius (must exceed HubRadius).
	TipRadius float64
	// AxialWidth is the total axial depth along Z (metres).
	AxialWidth float64
	// BladeCount is the number of periodic blades around the axis (>= 3).
	BladeCount int
	// BladeThickness is the wall thickness of each blade (metres).
	BladeThickness float64
	// SweepAngle is the circumferential backsweep angle in radians from hub
	// to outer tip (positive or negative).
	SweepAngle float64
	// FeatureHub labels the conical hub (defaults to FeatureHub).
	FeatureHub Feature
	// FeatureBlade labels the swept blades (defaults to FeatureBlade).
	FeatureBlade Feature
}

// The shape's own numbers, which the distance and its bound both use.
const (
	// hubTaper is the share of the hub's radius lost from the backplate to the nose.
	hubTaper = 0.64
	// bladeRoot is where a blade's backsweep begins, as a share of HubRadius.
	bladeRoot = 0.35
	// bladeTaper is the share of the half width lost from a blade's root to its tip.
	bladeTaper = 0.32
)

// bladeSpan is the radius over which a blade sweeps back and tapers.
func bladeSpan(spec ImpellerSpec) float64 {
	return math.Max(spec.TipRadius-spec.HubRadius*bladeRoot, 1e-6)
}

// bladeSlope is the most that a blade's undivided distance can change per metre. Across the
// blade it grows by one sideways and by at most p outward, from the half sector and the
// twist. Its span grows by one outward, or along the axis with q more for the taper.
func bladeSlope(spec ImpellerSpec) float64 {
	span := bladeSpan(spec)
	p := math.Pi/float64(spec.BladeCount) + 2*math.Abs(spec.SweepAngle)*spec.TipRadius/span
	q := bladeTaper * spec.AxialWidth * 0.5 / span
	return math.Max(math.Sqrt(1+p*p+q*q), p/2+math.Sqrt(1+p*p/4))
}

// Impeller is a checked periodic swept-blade solid implementing Solid.
type Impeller struct {
	spec         ImpellerSpec
	sector       float64
	hubSlope     float64 // most the hub's distance grows per metre, before it is divided
	lipschitz    float64 // most a blade's distance grows per metre, before it is divided
	bounds       maths.Box
	featureHub   Feature
	featureBlade Feature
}

var _ Solid = (*Impeller)(nil)
var _ shape.Shape = (*Impeller)(nil)

// NewImpeller validates spec and returns a checked periodic impeller solid.
func NewImpeller(spec ImpellerSpec) (*Impeller, error) {
	if !finiteNumber(spec.HubRadius) || spec.HubRadius <= 0 {
		return nil, fmt.Errorf("%w: HubRadius must be positive", ErrInvalidImpeller)
	}
	if !finiteNumber(spec.TipRadius) || spec.TipRadius <= spec.HubRadius {
		return nil, fmt.Errorf("%w: TipRadius must exceed HubRadius", ErrInvalidImpeller)
	}
	if !finiteNumber(spec.AxialWidth) || spec.AxialWidth <= 0 {
		return nil, fmt.Errorf("%w: AxialWidth must be positive", ErrInvalidImpeller)
	}
	if spec.BladeCount < 3 || spec.BladeCount > 64 {
		return nil, fmt.Errorf("%w: BladeCount must be in [3, 64]", ErrInvalidImpeller)
	}
	if !finiteNumber(spec.BladeThickness) || spec.BladeThickness <= 0 {
		return nil, fmt.Errorf("%w: BladeThickness must be positive", ErrInvalidImpeller)
	}
	if spec.BladeThickness >= spec.TipRadius {
		return nil, fmt.Errorf("%w: BladeThickness must be smaller than TipRadius", ErrInvalidImpeller)
	}
	if !finiteNumber(spec.SweepAngle) || math.Abs(spec.SweepAngle) > math.Pi {
		return nil, fmt.Errorf("%w: |SweepAngle| must be <= pi", ErrInvalidImpeller)
	}

	hubFeat := spec.FeatureHub
	if hubFeat == "" {
		hubFeat = FeatureHub
	}
	bladeFeat := spec.FeatureBlade
	if bladeFeat == "" {
		bladeFeat = FeatureBlade
	}

	halfW := spec.AxialWidth * 0.5
	reach := spec.TipRadius + spec.BladeThickness*0.5
	return &Impeller{
		spec:         spec,
		sector:       2 * math.Pi / float64(spec.BladeCount),
		lipschitz:    bladeSlope(spec),
		hubSlope:     math.Hypot(1, 2*hubTaper*spec.HubRadius/spec.AxialWidth),
		bounds:       maths.Box{Min: maths.V(-reach, -reach, -halfW), Max: maths.V(reach, reach, halfW)},
		featureHub:   hubFeat,
		featureBlade: bladeFeat,
	}, nil
}

// Bounds returns the tight axis-aligned box enclosing the impeller.
func (w *Impeller) Bounds() maths.Box { return w.bounds }

// hubDistance evaluates a smoothly tapered nose hub along Z. The taper leans the side wall, so
// the plain figure can grow faster than the places part; it is divided by the most it does.
func (w *Impeller) hubDistance(p maths.Vec) float64 {
	halfW := w.spec.AxialWidth * 0.5
	r := math.Hypot(p.X, p.Y)
	u := clampUnit((p.Z + halfW) / w.spec.AxialWidth)
	// Parabolic taper from full HubRadius at backplate to 0.36*HubRadius at nose.
	profileR := w.spec.HubRadius * (1.0 - hubTaper*u*u)
	radial := r - profileR
	axial := math.Abs(p.Z) - halfW
	return extrude(radial, axial) / w.hubSlope
}

// bladeDistance evaluates one periodic backswept blade via angular sector folding. The figure
// is along an arc and not to the nearest face, so it is divided by bladeSlope.
func (w *Impeller) bladeDistance(p maths.Vec) float64 {
	halfW := w.spec.AxialWidth * 0.5
	r := math.Hypot(p.X, p.Y)
	u := clampUnit((r - w.spec.HubRadius*bladeRoot) / bladeSpan(w.spec))
	// Fold azimuth into [-sector/2, +sector/2] around the swept blade centerline.
	ang := math.Atan2(p.Y, p.X) - w.spec.SweepAngle*u*u
	folded := math.Remainder(ang, w.sector)
	arcDist := math.Abs(folded) * r

	// Radial bounds (between hub core and outer tip) and axial shroud taper.
	rIn := w.spec.HubRadius*0.32 - r
	rOut := r - w.spec.TipRadius
	radial := math.Max(rIn, rOut)
	// Blade height tapers smoothly toward the exducer tip.
	topZ := halfW * (1.0 - bladeTaper*u)
	axial := math.Max(p.Z-topZ, -halfW-p.Z)

	across, along := arcDist-w.spec.BladeThickness*0.5, math.Max(radial, axial)
	raw := extrude(across, along)
	return raw / w.lipschitz
}

// Distance returns a signed distance to the hub and blades that is 1-Lipschitz, being each
// part's figure divided by the most it can change per metre. It is less than the true one.
func (w *Impeller) Distance(point maths.Vec) float64 {
	return math.Min(w.hubDistance(point), w.bladeDistance(point))
}

// Normal returns the outward unit geometric normal via central differences.
func (w *Impeller) Normal(point maths.Vec) maths.Vec {
	eps := math.Max(1e-5, w.spec.TipRadius*1e-4)
	ex := maths.V(eps, 0, 0)
	ey := maths.V(0, eps, 0)
	ez := maths.V(0, 0, eps)
	grad := maths.V(
		w.Distance(point.Add(ex))-w.Distance(point.Sub(ex)),
		w.Distance(point.Add(ey))-w.Distance(point.Sub(ey)),
		w.Distance(point.Add(ez))-w.Distance(point.Sub(ez)),
	)
	if grad.Len() > 1e-12 {
		return grad.Unit()
	}
	return maths.ZAxis
}

// GeometricNormal returns the unperturbed outward unit geometric normal at point.
func (w *Impeller) GeometricNormal(point maths.Vec) maths.Vec { return w.Normal(point) }

// Surface resolves outward normal and owning feature (hub or blade).
func (w *Impeller) Surface(point maths.Vec) SurfaceSample {
	dh := w.hubDistance(point)
	db := w.bladeDistance(point)
	feat := w.featureHub
	if db < dh {
		feat = w.featureBlade
	}
	return SurfaceSample{
		Normal:  w.Normal(point),
		Feature: feat,
	}
}

// Spec returns a copy of the validated ImpellerSpec.
func (w *Impeller) Spec() ImpellerSpec { return w.spec }
