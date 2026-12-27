# Refining and detailing extant assets with Warp

An agent guide to adding checked geometric detail to existing `slayer-engine`
assets or migrating legacy primitives onto `scrith/scene/shape/warp` without
breaking silhouettes, ports, material slots or byte-stability contracts.

## Choose the right refinement strategy

| Goal | Strategy | When to use |
|---|---|---|
| Add pipes, conduits, ducts, rails, collars or ribs to an existing object | **Augment** with `warp.Sweep`, `warp.Tube` or `warp.NewSolidGroup` | Existing hull or frame is sound and needs mated hollow, tapered or curved sub-assemblies. |
| Cut a true bore, port, vent or recess into an existing shape | **Carve** with `warp.FromShape` + `warp.NewDifference` / `warp.NewSmoothDifference` | Existing `shape.Shape` has a valid signed distance and needs a real cavity or filleted recess. |
| Replace an approximate loft, noisy carved field or stair-stepped gills | **Migrate** one sub-part to `warp.CoonsShell` (+ `Groove`/`SlotArray`) or `warp.ProfileSweep` | Legacy geometry blurs sharp creases, hits monolithic voxel ceilings, or lacks crisp shutlines. |

See [sculpting-prompts.md](sculpting-prompts.md) for assembly-first prompts
and `warp.ProbeSeat` / `warp.CheckEnvelope` verification patterns.

Do not replace a working authored asset wholesale in one commit. Migrate or
detail one named sub-part at a time and keep legacy fixtures intact until
visual and numeric parity is verified.

## Preserve extant asset contracts

Before editing an existing maker in `manufactory` or set in `assets`:

- **Keep the local origin and anchor frames fixed.** Inspect where the
  extant asset places its ground plane (`y = 0`), mounting ports, gadget
  poses and attachment sockets. Anchor new `Curve` knots directly to those
  existing coordinates and tangents so mating parts stay flush.
- **Keep material names and feature slots stable.** Map `warp.Feature`
  names to the asset's existing material and finish slots unless adding an
  explicitly requested new finish (for example, a machined bore cut face).
- **Respect geometry reference digests.** `manufactory/manufacture` pins
  specimen digests in `testdata/*-reference-arm64.txt`. Any change to bounds,
  poses, mesh faces or material fields breaks those checks by design. Treat
  an intentional refinement as a reviewable change with before/after evidence;
  never regenerate reference digests merely to silence a failing test.
- **Keep backend dispatch out of geometry.** Build Warp geometry once when
  the asset is staged. Do not put construction, disk reads or schema work on
  CLI startup, dispatch or help paths.

## Pattern 1: Carve a port or cavity into an extant `shape.Shape`

Wrap the existing primitive with `warp.FromShape(existing, "hull")` and
subtract a checked `warp.Sweep` or primitive cutter via `warp.NewDifference`:

```go
hull, err := warp.FromShape(existingShape, "hull")
if err != nil {
	return nil, err
}
bore, err := warp.NewSweep(warp.SweepSpec{
	Curve:       portAxis,
	OuterRadius: portRadius,
	Ends:        warp.ClosedEnds,
})
if err != nil {
	return nil, err
}
ported, err := warp.NewDifference(hull, bore, "port-cut")
```

Important constraints when carving existing shapes:

- Verify the wrapped `existingShape.Distance` is genuinely conservative
  (at most 1-Lipschitz). `FromShape` delegates `Distance` directly; a legacy
  noisy or approximate level set needs its own distance proof before driving
  sphere tracing.
- Extend the cutter curve slightly past the outer skin of `existingShape`
  (while keeping `portAxis` valid) so the cut mouth never creates a zero-thickness
  coincident film at the skin.
- `NewDifference` automatically reverses the cutter's geometric normal on
  `"port-cut"` faces and preserves `"hull"` on untouched exterior surfaces.

## Pattern 2: Add hollow runs and secondary detail

When adding pipes, ducts, handrails or manifolds onto an existing body:

1. Start and end each `Curve` either seated cleanly inside a solid boss or
   flush with a declared port plane (`T(0)` / `T(L)` aligned with the port
   normal).
2. Keep every bend radius safely above `OuterRadius / 0.95` and maintain at
   least `2 * OuterRadius` clearance between non-adjacent runs.
3. If the run shares a single material with the host body, combine with
   `warp.NewUnion`. If it carries separate materials, finishes or animation
   rigging, emit it as its own `scene/thing` child sharing the parent frame
   so `Distance` stays simpler and material assignment stays explicit.

## Pattern 3: Refine voxel-staged assets honestly

When refining an asset contoured through `voxel.Grid.FieldSurfaceWith`:

- Feed the refined `warp.Solid` through `warp.SurfaceField(solid, paintFn,
  interior)` with explicit paint entries for new features (`outer`, `inner`,
  `rim`, `cut-face`).
- **Base lattice pitch limits resolvable detail.** The contourer finds sign
  crossings on the grid lattice and only refines edges that already cross.
  A groove, lip or thin wall narrower than the grid pitch can vanish between
  lattice points regardless of how small `FieldFinish.Tolerance` is set.
- Always quantify the minimum feature thickness against grid pitch and test
  both zero-shift and half-pitch-shift lattice phases. If the current pitch
  cannot resolve the detail within budget, document that limit explicitly
  rather than claiming the detail is captured.

## Diagnosing Warp constructor refusals

When refining an asset triggers a constructor error, fix the geometry rather
than loosening checks:

| Error | Cause | Remediation |
|---|---|---|
| `ErrTooFewKnots` / `ErrInvalidKnot` | Fewer than 2 knots or `NaN`/`Inf` coordinates. | Supply at least 2 finite knots. |
| `ErrDegenerateTurn` | Zero knot tangent or interior speed minimum `<= 1e-6` (cusp/reversal). | Shorten knot tangents toward `1.0x-1.5x` chord length or add an intermediate knot. |
| `ErrInvalidUp` | Zero/nonfinite `up` or `up` nearly parallel to `T(0)`. | Pick a reference `up` orthogonal to the start tangent (for vertical runs along `Y`, pass `maths.XAxis` or `maths.ZAxis`). |
| `ErrCurvaturePinch` | `MaxCurvature() * OuterRadius >= 0.95`. | Widen the bend radius, reduce `OuterRadius` or split a sharp turn with a junction fitting. |
| `ErrSelfOverlap` | Non-adjacent spans pass within `2 * OuterRadius`. | Separate parallel runs by `> 2 * OuterRadius` or split into separate sweeps joined by `NewUnion`. |
| `ErrMouthInterference` | Interior curve re-enters a start or end trim cylinder. | Keep at least `2.25 * OuterRadius` clearance behind open mouths or terminate the leg cleanly outside the trim zone. |
| `ErrInvalidEnds` | Unknown `EndStyle`, `OpenEnds` with `InnerRadius == 0`, or `ClosedEnds` hollow curve shorter than `2 * wall`. | Use `ClosedEnds` for solid rods, set positive `InnerRadius` for open ducts, or lengthen the curve past `2 * wall`. |
| `ErrEmptyPaint` | `voxel.Empty` passed as `SurfaceField` interior fallback. | Pass a nonzero palette index (`1..255`) for interior paint. |

## Incremental migration and retirement checklist

Before changing a default or retiring a legacy builder:

1. Keep the legacy fixture and compare silhouette, port coordinates, mount
   clearances, normals, feature attribution and CPU vs Metal output side by
   side.
2. Measure construction latency, `Distance` latency/allocations (`0 allocs/op`
   on `Sweep`), voxel contour memory and rendered output before and after.
3. Verify paired `testaudit lint` tests (1:1 ratio, 100% statement coverage
   on changed Go packages), `game lint` and `game sweep`.
4. Remove a legacy builder or schema variant only after caller, recipe, CLI
   and serialized-data checks prove it is redundant.
