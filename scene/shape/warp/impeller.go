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

// Impeller is a checked periodic swept-blade solid implementing Solid.
type Impeller struct {
	spec         ImpellerSpec
	sector       float64
	lipschitz    float64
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

	// Conservative Lipschitz factor accounting for circumferential blade twist.
	sweepFactor := math.Hypot(1, math.Abs(spec.SweepAngle))
	halfW := spec.AxialWidth * 0.5
	reach := spec.TipRadius + spec.BladeThickness*0.5
	return &Impeller{
		spec:         spec,
		sector:       2 * math.Pi / float64(spec.BladeCount),
		lipschitz:    sweepFactor,
		bounds:       maths.Box{Min: maths.V(-reach, -reach, -halfW), Max: maths.V(reach, reach, halfW)},
		featureHub:   hubFeat,
		featureBlade: bladeFeat,
	}, nil
}

// Bounds returns the tight axis-aligned box enclosing the impeller.
func (w *Impeller) Bounds() maths.Box { return w.bounds }

// hubDistance evaluates a smoothly tapered nose hub along Z.
func (w *Impeller) hubDistance(p maths.Vec) float64 {
	halfW := w.spec.AxialWidth * 0.5
	r := math.Hypot(p.X, p.Y)
	u := clampUnit((p.Z + halfW) / w.spec.AxialWidth)
	// Parabolic taper from full HubRadius at backplate to 0.36*HubRadius at nose.
	profileR := w.spec.HubRadius * (1.0 - 0.64*u*u)
	radial := r - profileR
	axial := math.Abs(p.Z) - halfW
	return math.Hypot(math.Max(radial, 0), math.Max(axial, 0)) + math.Min(math.Max(radial, axial), 0)
}

// bladeDistance evaluates one periodic backswept blade via angular sector folding.
func (w *Impeller) bladeDistance(p maths.Vec) float64 {
	halfW := w.spec.AxialWidth * 0.5
	r := math.Hypot(p.X, p.Y)
	u := clampUnit((r - w.spec.HubRadius*0.35) / math.Max(w.spec.TipRadius-w.spec.HubRadius*0.35, 1e-6))
	// Fold azimuth into [-sector/2, +sector/2] around the swept blade centerline.
	ang := math.Atan2(p.Y, p.X) - w.spec.SweepAngle*u*u
	folded := math.Remainder(ang, w.sector)
	arcDist := math.Abs(folded) * r

	// Radial bounds (between hub core and outer tip) and axial shroud taper.
	rIn := math.Max(0, w.spec.HubRadius*0.32-r)
	rOut := math.Max(0, r-w.spec.TipRadius)
	radial := math.Max(rIn, rOut)
	// Blade height tapers smoothly toward the exducer tip.
	topZ := halfW * (1.0 - 0.32*u)
	axial := math.Max(p.Z-topZ, -halfW-p.Z)

	raw := math.Hypot(math.Max(arcDist-w.spec.BladeThickness*0.5, 0), math.Max(radial, axial)) +
		math.Min(math.Max(arcDist-w.spec.BladeThickness*0.5, math.Max(radial, axial)), 0)
	return raw / w.lipschitz
}

// Distance returns the conservative signed distance estimate at point.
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
