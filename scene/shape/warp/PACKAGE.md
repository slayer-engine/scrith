# scene/shape/warp

rg search terms: warp, Curve, Knot, Frame, Sweep, Tube, ProfileSweep,
RoundedRect, CoonsShell, Groove, SlotArray, Union, Difference, Intersection,
SmoothUnion, SmoothDifference, SmoothIntersection, MateFrame, SolidGroup,
CheckEnvelope, ProbeSeat, SharpExteriorEdgeCriterion, SeamOverlapCriterion,
EnvelopeCriterion, SeatOpennessCriterion, FrugalLODCriterion, Solid,
SurfaceField, Volute, Impeller, PistonBlock, RotaryBlock, scrooge, assess

**What it is.** For when a ball or a tube won't do. It bends pipes, stretches
skins between curves, drills holes, cuts grooves, and melts one thing into
another. It looks over what you ask for before it hands it to you, and if that
can't be made it says what's wrong with it, and often what would do instead.
The smallest [example](example_test.go) is a pipe with a window in its side. The
way to learn it is to [make a desk lamp](../../../doc/warp-authoring.md).

What it makes is a `Solid`. A solid is a `shape.Shape` too, so it can be traced
like any other. `SurfaceField` hands one to `scene/voxel` to be made into
triangles. A `SolidGroup` is several of them, each in its place, and from far
away it's drawn as one plain thing.

**Where it sits.** Imported by geometry recipes and stage adapters in
`manufactory` and `slayer`. Leans on `maths`, `maths/strategies/scrooge`,
`scene/shape` and `scene/voxel`. Not to be confused with `scene/shape`
(primitive shapes and interfaces).

**Start reading at.** `warp.go` for `Solid`, `FromShape` and `SurfaceField`;
`curve.go` for `Curve` and transported frames; `sweep.go` for `Sweep`;
`tube.go` for analytic straight/tapered `Tube` (`shape.Hitter`);
`profile_sweep.go` for `ProfileSweep` and `RoundedRect`, `stretch.go` for how its flat ends
reach only the stretch of line beside them, and `cone_balls.go` for a round rod that tapers
on a bent line.

See `csg.go` and `smooth_csg.go` for hard and smooth booleans; `coons.go` for
`CoonsShell`, `Groove` and `SlotArray`; `solid_group.go` for `MateFrame`,
`SolidGroup` (`scrooge.Node`), `CheckEnvelope` and `ProbeSeat`.

`overlap.go` finds where two parts overlap, how far one would have to go to be clear, and which
number a limit is held to. `overlap_thickness.go` finds how thick the piece is that they share.
See `audit.go` for `SolidGroup.Subject`, `SolidGroup.PartsIn`, `SolidGroup.Assess`,
and shared `scrith/assess.Criterion` builders; `volute.go`, `impeller.go`,
`piston_block.go` and `rotary_block.go` for engine parts that come ready made.

There are five pages to go with it:
[making something new](../../../doc/warp-authoring.md),
[adding detail to something you have](../../../doc/warp-refining-assets.md),
[machines, and things that grew](../../../doc/warp-mechanical-and-organic.md),
[drawing it on the graphics card](../../../doc/warp-on-gpu.md) and
[asking for a sculpture](../../../doc/sculpting-prompts.md).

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

## How each of them is traced and drawn

- **`Tube`** is straight, so it implements `shape.Hitter`: a ray's first hit on it
  is worked out exactly.
- **`Sweep`** stays off `shape.Hitter` on purpose. A ray can cross a bent pipe many
  times, so it's traced by its distance, a safe step at a time.
- **`CoonsShell`** is a bilinear Coons patch (Coons 1967, MAC-TR-41) with a
  thickness. Its `Groove` and `SlotArray` cuts are worked out in the patch's own
  UV, so they follow it.
- **The graphics card** doesn't work with distances. Slayer cuts a `Solid` into
  triangles first, and [this page](../../../doc/warp-on-gpu.md) says how finely, and
  what can't be cut.
