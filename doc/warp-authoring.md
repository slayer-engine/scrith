# Creating new assets with Warp

![Hollow S-bend titanium ventilation duct with a boolean side inspection port and gold mounting collars rendered with Slayer.](media/warp-duct.jpg)

_The Slice 1 hollow S-bend `warp.Sweep` duct with a `warp.Difference` side
port and `Curve.AtLength`-placed gold collars, rendered with Slayer's CPU
tracer._

An agent guide to authoring new local-space geometry using
`github.com/slayer-engine/scrith/scene/shape/warp`. Warp keeps parametric
construction and implicit distance queries on one checked representation that
feeds both `scene/shape` ray tracing and `scene/voxel` contouring.

## Scope check before you start

Check what Warp provides today versus later slices before designing a part:

- **Available now (Slice 1):** piecewise cubic Hermite curves (`Curve`),
  deterministic arc-length sampling (`AtLength`), Wang double-reflection
  transported frames (`Frame`), constant-radius solid and hollow circular
  sweeps (`Sweep`, `OpenEnds` and `ClosedEnds`), proven 1-Lipschitz distance
  bounds, hard booleans (`Union`, `Difference`, `Intersection`), existing
  shape wrapping (`FromShape`) and voxel contouring (`SurfaceField`).
- **Deferred (not yet in `warp`):** variable/morphed cross-sections,
  superellipse or airfoil profiles, declarative twist, raked trims, smooth
  booleans, Coons patches/shells, periodic solids and constrained routing.

If your asset needs only constant-section tubes, ducts, pipes, rails, hollow
channels, capped cylinders and hard boolean cutouts or unions with primitives,
build it with Warp now. Do not fabricate or work around unimplemented Warp
features with unverified distance multipliers.

## Step 1: Fix local frame, units and provenance

Follow Slayer's geometry conventions before writing a knot:

- Right-handed local coordinates in metres, `Y` up, `-Z` forward.
- Ground-standing assets rest on `y = 0`; mounted components centre on their
  attachment origin so callers place them with `maths.Subspace`.
- Record whether every dimension is measured, derived or picked next to its
  declaration (or in the family's checked recipe data in `manufactory`).

## Step 2: Author the centerline (`NewCurve`)

`NewCurve(knots, up)` takes at least two `Knot` values and an initial `up`
vector. Each `Knot` carries `Point` (metres) and `Tangent = dp/du` over the
segment interval `u in [0, 1]`.

- **Tangent magnitude matters.** A tangent length of roughly 1.0 to 1.5 times
  the chord between adjacent knots yields smooth, low-curvature arcs. Overly
  large tangents (`|m| >= 3 * chord`) create interior speed dips or cusps
  that `NewCurve` refuses with `ErrDegenerateTurn`.
- **Choose `up` away from `T(0)`.** `Frame.Axes.Z` is the unit forward
  tangent, `Axes.X = unit(up x T(0))` and `Axes.Y = Z x X`. If `up` is zero
  or nearly parallel to `T(0)`, `NewCurve` returns `ErrInvalidUp`.
- **Keep parameter and arc length distinct.** `AtParameter(t)` samples
  normalized parameter `t in [0, 1]`; `AtLength(s)` samples physical metres
  `s in [0, Length()]`. Use `AtLength` when placing flanges, collars or
  evenly spaced ports along a bend.
- **Inspect `Curve.FrameError()`** to confirm the maximum per-step tangent
  turn (radians) across the double-reflection frame table stays small.

## Step 3: Build checked sweeps (`NewSweep`)

`NewSweep(SweepSpec{...})` validates wall geometry and returns a proven
1-Lipschitz `Sweep`:

- **Hollow open conduit (`OpenEnds`):** requires `0 < InnerRadius < OuterRadius`.
  Both mouths are cut flat perpendicular to `T(0)` and `T(L)`, exposing open
  rims (`StartFeature`, `EndFeature`) and inward-facing bore walls
  (`InnerFeature`).
- **Solid rod or closed hollow shell (`ClosedEnds`):** `InnerRadius == 0`
  makes a solid rod with flat end caps. `InnerRadius > 0` encloses the hollow
  cavity with flat end caps of thickness `wall = OuterRadius - InnerRadius`
  and requires `Curve.Length() > 2 * wall`.
- **Respect the three geometric safety gates:**
  1. Curvature reach: `Curve.MaxCurvature() * OuterRadius < 0.95`
     (`ErrCurvaturePinch`). Keep bend radius comfortably above `OuterRadius`.
  2. Global self-overlap: non-adjacent curve spans must stay at least
     `2 * OuterRadius` apart (`ErrSelfOverlap`).
  3. Mouth clearance: interior spans must not re-enter either localized
     end-trim cylinder (`ErrMouthInterference`).

Assign stable, descriptive `Feature` tags (`OuterFeature`, `InnerFeature`,
`StartFeature`, `EndFeature`) so callers in `manufactory` or `slayer` can
map each surface to distinct materials or voxel paints.

## Step 4: Compose with hard booleans and primitives

Combine multiple Warp sweeps or existing `scene/shape.Shape` primitives via
`FromShape`, `NewUnion`, `NewDifference` and `NewIntersection`:

- All three combinators preserve the 1-Lipschitz bound (`min` / `max` of
  1-Lipschitz fields) and require finite non-nil `Solid` operands.
- `NewDifference(base, cutter, cutFeature)` reverses the cutter's geometric
  normal on exposed cut faces so interior cavities shade outward into the
  void. Pass a non-empty `cutFeature` to give milled or drilled faces their
  own material slot; leave it empty to inherit the cutter's feature.
- Ties within `1e-12` m break deterministically in favour of the first
  operand (`A` before `B`; `outer > inner > start > end` on `Sweep`).

## Step 5: Connect to both destinations

Keep one compiled `warp.Solid` and feed both rendering destinations without
duplicating geometry logic:

```go
knots := []warp.Knot{
	{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1.0)},
	{Point: maths.V(0.35, 0.08, 1.0), Tangent: maths.V(0.55, 0.12, 1.0)},
	{Point: maths.V(0.70, 0.16, 2.0), Tangent: maths.V(0, 0, 1.0)},
}
curve, err := warp.NewCurve(knots, maths.Up)
if err != nil {
	return err
}
duct, err := warp.NewSweep(warp.SweepSpec{
	Curve:        curve,
	OuterRadius:  0.14,
	InnerRadius:  0.11,
	Ends:         warp.OpenEnds,
	OuterFeature: "duct-outer",
	InnerFeature: "duct-inner",
	StartFeature: "duct-start-rim",
	EndFeature:   "duct-end-rim",
})
if err != nil {
	return err
}
```

### Destination A: `scene/shape` tracing

`warp.Solid` embeds `shape.Shape` (`Bounds`, `Distance`, `Normal`) and
`shape.GeometricNormaler` (`GeometricNormal`). Keep `Distance` and `Bounds`
on the hot march loop; call `Solid.Surface(hitPoint)` only after a ray hit
to retrieve `Feature`, geometric `Normal` and `(U, V)` coordinates (`HasUV`
is `true` on `Sweep`, `false` on wrapped `ShapeSolid`).

### Destination B: `scene/voxel` contouring

Adapt the same `Solid` with `warp.SurfaceField(solid, paintFn, interior)`
and pass it to `voxel.Grid.FieldSurfaceWith`:

- Keep logical `Feature` attribution separate from `interior`. The voxel
  contourer requires a nonzero `voxel.Voxel` paint at every interior point;
  `interior` is the guaranteed fallback when `paintFn` is nil or returns
  `voxel.Empty`.
- **Size the grid pitch for the thinnest wall.** `FieldSurfaceWith` detects
  crossings on the base lattice and refines existing edges; lowering
  `FieldFinish.Tolerance` cannot recover a wall missed by the lattice. Pick
  `pitch <= 0.85 * minWallThickness` (for a 30 mm wall, `pitch <= 0.025` m).
- Leave at least two empty lattice cells outside `solid.Bounds()` on every
  face because `FieldSurfaceWith` samples one step beyond the grid.
- Test at least two sub-cell lattice phases (zero shift and half-pitch
  shift) so phase alignment does not hide a thin wall.

## Step 6: Verification checklist for new assets

Before handing off a new Warp-based asset or maker:

1. Compare against an analytic control (such as `shape.Tube` for a straight
   section) or a dense independent reference under a declared local tolerance.
2. Verify sphere-traced hits on every exposed surface class: outer wall,
   inner bore, open rims or closed caps, boolean cut faces, rays starting
   inside the wall and rays passing cleanly through open mouths.
3. Verify `FieldSurfaceWith` produces expected paints across at least two
   lattice phases without empty-paint errors.
4. Add 1:1 paired tests and anti-tests conforming to `testaudit lint`,
   verify 100% statement coverage on changed Go code, and run `game lint`
   and `game sweep`.
