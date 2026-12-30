package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// ErrInvalidVolute is returned when VoluteSpec dimensions or angles are
// outside the representable spiral scroll domain.
var ErrInvalidVolute = errors.New("warp: invalid volute parameters")

// VoluteSpec declares a checked spiral scroll (snail) housing centered on
// the local Z axis. The cross-section grows linearly from TongueRadius at
// the start of the wrap to InletRadius at the discharge mouth, followed by
// an optional straight tangential ExitLength stub.
type VoluteSpec struct {
	// InnerRadius is the clearance radius from the Z axis to the inner wall
	// of the scroll throat (metres).
	InnerRadius float64
	// TongueRadius is the cross-section radius at the closed tongue end.
	TongueRadius float64
	// InletRadius is the cross-section radius at the wide mouth end.
	InletRadius float64
	// SweepAngle is the total wrap angle in radians (must be in (0, 2*pi]).
	// Zero defaults to 1.85*pi so the tongue clears the discharge stub.
	SweepAngle float64
	// ExitLength is an optional straight tangential stub leaving the mouth.
	ExitLength float64
	// Segments controls cubic Hermite knot density around the spiral.
	// Zero defaults to 12.
	Segments int
	// OuterFeature labels the scroll exterior (defaults to FeatureOuter).
	OuterFeature Feature
}

// Volute is a checked spiral scroll solid built on Curve and ProfileSweep.
// The cross-section is round, so Distance is 1-Lipschitz: the union of the balls along its line.
type Volute struct {
	spec  VoluteSpec
	sweep *ProfileSweep
	curve *Curve
}

var _ Solid = (*Volute)(nil)
var _ shape.Shape = (*Volute)(nil)

// voluteReachRadii scales the inlet radius into the separation at which two
// scroll spans count as touching: the same 2 * radius the overlap check uses.
const voluteReachRadii = 2

// voluteCutwaterShare caps each cutwater stretch at this share of the scroll,
// so the two stretches never meet and the middle third is always checked.
const voluteCutwaterShare = 1.0 / 3

// voluteCutwater returns the junction where the scroll may meet itself: the
// first stretch of the scroll against the last stretch and the exit run.
// Each stretch is the angular gap left by SweepAngle, taken at the widest
// centreline radius, plus the reach at which the overlap check would trip.
func voluteCutwater(spec VoluteSpec, curve *Curve) arcJunction {
	gapArc := (2*math.Pi - spec.SweepAngle) * (spec.InnerRadius + spec.InletRadius)
	scrollLength := curve.Length() - spec.ExitLength
	stretch := math.Min(gapArc+voluteReachRadii*spec.InletRadius,
		voluteCutwaterShare*scrollLength)
	return arcJunction{startArc: stretch, endFrom: scrollLength - stretch}
}

// NewVolute validates spec, constructs the expanding spiral centerline with
// an optional tangential exit stub, and wraps it in a checked ProfileSweep.
// The scroll is allowed to meet itself at the cutwater, where its throat
// returns beside its tongue; any other self overlap is refused. There the
// solid is the union of the tongue and the throat.
func NewVolute(spec VoluteSpec) (*Volute, error) {
	if !finiteNumber(spec.InnerRadius) || spec.InnerRadius <= 0 {
		return nil, fmt.Errorf("%w: InnerRadius must be positive", ErrInvalidVolute)
	}
	if !finiteNumber(spec.TongueRadius) || spec.TongueRadius <= 0 {
		return nil, fmt.Errorf("%w: TongueRadius must be positive", ErrInvalidVolute)
	}
	if !finiteNumber(spec.InletRadius) || spec.InletRadius < spec.TongueRadius {
		return nil, fmt.Errorf("%w: InletRadius must be >= TongueRadius", ErrInvalidVolute)
	}
	if spec.SweepAngle == 0 {
		spec.SweepAngle = 1.85 * math.Pi
	}
	if !finiteNumber(spec.SweepAngle) || spec.SweepAngle <= 0 || spec.SweepAngle > 2*math.Pi {
		return nil, fmt.Errorf("%w: SweepAngle must be in (0, 2*pi]", ErrInvalidVolute)
	}
	if !finiteNumber(spec.ExitLength) || spec.ExitLength < 0 {
		return nil, fmt.Errorf("%w: ExitLength must be nonnegative", ErrInvalidVolute)
	}
	if spec.Segments == 0 {
		spec.Segments = 12
	}
	if spec.Segments < 4 || spec.Segments > 64 {
		return nil, fmt.Errorf("%w: Segments must be in [4, 64]", ErrInvalidVolute)
	}

	dTheta := spec.SweepAngle / float64(spec.Segments)
	knots := make([]Knot, 0, spec.Segments+2)
	for i := 0; i <= spec.Segments; i++ {
		t := float64(i) / float64(spec.Segments)
		theta := t * spec.SweepAngle
		rTube := spec.TongueRadius + t*(spec.InletRadius-spec.TongueRadius)
		rCenter := spec.InnerRadius + rTube
		drdt := (spec.InletRadius - spec.TongueRadius) / float64(spec.Segments)
		sinT, cosT := math.Sincos(theta)
		pos := maths.V(rCenter*cosT, rCenter*sinT, 0)
		tan := maths.V(
			drdt*cosT-rCenter*dTheta*sinT,
			drdt*sinT+rCenter*dTheta*cosT,
			0,
		)
		knots = append(knots, Knot{Point: pos, Tangent: tan})
	}
	if spec.ExitLength > 0 {
		last := knots[len(knots)-1]
		dir := last.Tangent.Unit()
		knots = append(knots, Knot{
			Point:   last.Point.Add(dir.Scale(spec.ExitLength)),
			Tangent: dir.Scale(spec.ExitLength),
		})
	}

	curve, err := NewCurve(knots, maths.ZAxis)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidVolute, err)
	}
	outer := spec.OuterFeature
	if outer == "" {
		outer = FeatureOuter
	}
	sweep, err := NewProfileSweep(ProfileSweepSpec{
		Curve:        curve,
		StartProfile: RoundedRect{HalfWidth: spec.TongueRadius, HalfHeight: spec.TongueRadius, CornerRadius: spec.TongueRadius},
		EndProfile:   RoundedRect{HalfWidth: spec.InletRadius, HalfHeight: spec.InletRadius, CornerRadius: spec.InletRadius},
		OuterFeature: outer,
		junction:     voluteCutwater(spec, curve),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidVolute, err)
	}
	return &Volute{spec: spec, sweep: sweep, curve: curve}, nil
}

// Bounds returns a conservative axis-aligned bounding box around the volute.
func (v *Volute) Bounds() maths.Box { return v.sweep.Bounds() }

// Distance returns the proven 1-Lipschitz signed distance estimate at point.
func (v *Volute) Distance(point maths.Vec) float64 { return v.sweep.Distance(point) }

// Normal returns the outward unit geometric normal at point.
func (v *Volute) Normal(point maths.Vec) maths.Vec { return v.sweep.Normal(point) }

// GeometricNormal returns the unperturbed outward unit geometric normal at point.
func (v *Volute) GeometricNormal(point maths.Vec) maths.Vec { return v.sweep.GeometricNormal(point) }

// Surface resolves outward normal, UV coordinates, and feature identity.
func (v *Volute) Surface(point maths.Vec) SurfaceSample { return v.sweep.Surface(point) }

// Curve returns the underlying spiral centerline curve.
func (v *Volute) Curve() *Curve { return v.curve }

// Spec returns a copy of the validated VoluteSpec.
func (v *Volute) Spec() VoluteSpec { return v.spec }
