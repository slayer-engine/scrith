# scene/shape/warp

rg search terms: warp, Curve, Knot, Frame, Sweep, SweepSpec, OpenEnds,
ClosedEnds, Solid, SurfaceSample, Feature, Union, Difference, Intersection,
FromShape, SurfaceField, Hermite, double reflection, Lipschitz

**What it is.** Checked local-space parametric and implicit geometry on one
representation, feeding both `scrith/scene/shape` tracing and
`scrith/scene/voxel` contouring (`voxel.SurfaceField`).

**Where it sits.** Imported by geometry recipes and stage adapters in
`manufactory` and `slayer`. Leans on `maths`, `scene/shape` and
`scene/voxel`. Not to be confused with `scene/shape` (primitive shapes and
interfaces).

**Start reading at.** `warp.go` for `Solid`, `FromShape` and `SurfaceField`;
`curve.go` for `Curve` and transported frames; `sweep.go` for `Sweep`;
`csg.go` for hard booleans. For agent playbooks, see
[creating new assets](../../../doc/warp-authoring.md) and
[refining extant assets](../../../doc/warp-refining-assets.md).

## Conventions and domains

- **Units and handedness:** Local metres in a right-handed coordinate system,
  matching `scrith/maths`.
- **Curve basis (`Curve`, `NewCurve`):** Piecewise cubic Hermite segments.
  Each `Knot` gives position `Point` in metres and derivative `Tangent = dp/du`
  over the unit segment interval `u in [0, 1]`.
- **Parameter vs arc length:** Normalized parameter `t` spans `[0, 1]` across
  all segments (`AtParameter(t)`). Arc length `s` spans `[0, Length()]` in
  local metres (`AtLength(s)`), integrated deterministically with eight-point
  Gauss-Legendre quadrature per sub-span.
- **Transported frame (`Frame`):** `Frame.Axes` is a right-handed
  `maths.Orientation` transported by the double-reflection rotation-minimizing
  frame method of Wang, Juttler, Zheng and Liu (2008). `Axes.Z` is the unit
  forward tangent, `Axes.X` is the profile x-axis, and `Axes.Y = Z cross X` is
  seeded from the constructor `up` orthogonal to `T(0)`. `FrameError()` reports
  the maximum per-step tangent turn (radians) across the frame table.
- **Surface coordinates (`SurfaceSample`):** Resolved off the scalar `Distance`
  hot path via `Solid.Surface(point)`.
  - On curved outer and inner walls: `U = s / Length()` in `[0, 1]` and
    `V in [0, 1)` is wrapped azimuth around the transported frame (`atan2(y, x)
    / (2*pi)`).
  - On flat rims and caps: `U = min(r / OuterRadius, 1)` and `V in [0, 1)` is
    wrapped azimuth in the start or end frame.
  - Wrapped `ShapeSolid` instances have `HasUV == false`.

## Conservative distance contract and bounds

- **Centerline distance:** Each cubic Hermite segment is converted to exact
  cubic Bezier form and split via de Casteljau into 8 sub-spans with exact
  convex-hull bounding boxes. `Curve.Nearest` prunes sub-spans against the
  running squared-distance upper bound and refines bracketed stationary points
  of `(c(u) - p) . c'(u) = 0` with safeguarded Newton-bisection.
- **Proven 1-Lipschitz sweeps (`Sweep`, `NewSweep`):** Following Hart (1996),
  Sphere Tracing, a constant-radius sweep is a hard boolean of exact
  1-Lipschitz fields: centerline offset `d_curve(p) - R_outer`, optional inner
  bore `-(d_curve(p) - R_inner)` (or inset bore for `ClosedEnds`), and localized
  flat mouth-trim cylinders at `s = 0` and `s = L`. Because `min` and `max` keep
  the 1-Lipschitz bound, `Sweep.Distance` never oversteps a thin wall.
- **Hard booleans (`Union`, `Difference`, `Intersection`):** Exact `min` /
  `max` combinations preserving the 1-Lipschitz bound. `Difference` reverses
  the cutter's geometric normal on cut faces and assigns an explicit cut
  feature when provided. Ties within `surfaceTieTol` break deterministically in
  favor of the first operand (and `outer > inner > start > end` on `Sweep`).
- **Voxel integration (`SurfaceField`):** Adapts any `Solid` to
  `voxel.SurfaceField`, keeping logical `Feature` attribution separate from
  the guaranteed nonzero interior `voxel.Voxel` fallback required by
  `voxel.Grid.FieldSurfaceWith`.

## Degeneracies, refusals and picked thresholds

Constructors refuse invalid inputs up front:

- `NewCurve`: fewer than two knots, nonfinite knot or `up`, tangent speed
  `<= 1e-6`, zero-length segment, or `up` nearly collinear with `T(0)`
  (`|up x T(0)| <= 1e-4`).
- `NewSweep`: nil curve, nonfinite or nonpositive `OuterRadius`, `InnerRadius`
  outside `[0, OuterRadius)`, `OpenEnds` with `InnerRadius == 0`, `ClosedEnds`
  hollow shell too short for `2 * (OuterRadius - InnerRadius)`, curvature
  pinch (`MaxCurvature() * OuterRadius >= 0.95`), non-adjacent self-overlap
  within `2 * OuterRadius`, or curve re-entry into either end-trim cylinder.
- `NewUnion`, `NewDifference`, `NewIntersection`, `FromShape`, `SurfaceField`:
  nil operands or `voxel.Empty` interior paint.

Implementation thresholds labeled as picked (not physical measurements):
`minTangentLen = 1e-6`, `minSeedCross = 1e-4`, `subSpansPerSegment = 8`,
`frameStepsPerSubSpan = 8`, `nearestTol = 1e-13`, `nearestMaxIter = 24`,
`maxCurvatureRatio = 0.95`, `trimMarginFraction = 0.25`,
`overlapSamplesPerSub = 5`, `surfaceTieTol = 1e-12`.

## Scope and backend support

- **Tested in this slice (Slice 1):** Piecewise cubic Hermite curves, Wang
  double-reflection frames, checked circular solid and hollow sweeps
  (`OpenEnds` and `ClosedEnds`), hard booleans (`Union`, `Difference`,
  `Intersection`), `ShapeSolid` wrapping, CPU sphere tracing (`shape.Shape` and
  `shape.GeometricNormaler`), and `voxel.SurfaceField` contouring across grid
  phases.
- **Deferred to later slices:** Variable/superellipse/airfoil profiles,
  declarative twist, raked trims, smooth booleans, Coons patches/shells/seams,
  periodic solids, constrained routing (Manufactory), and native Metal
  evaluation. `Sweep` intentionally does not implement `shape.Spanner` or
  `shape.Hitter` so multi-crossing hollow geometry stays on conservative
  tracing.
