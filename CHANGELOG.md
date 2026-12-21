# Changelog

All notable changes to `github.com/slayer-engine/scrith` are recorded here.

## Unreleased

- **Engine alloy materials and mechanical/organic Warp primitives.** Added 7
  engineering alloys, `Volute`/`Impeller` turbomachinery shapes, `PistonBlock`,
  `NewRadialBlock`, and `RotaryBlock`, plus `doc/warp-mechanical-and-organic.md`
  and real Slayer-rendered 288 GTO imagery in `README.md`.
- **Generalized assessment checks (`assess`).** Added `assess/parametric.go`,
  `assess/aircraft.go` (`EvalAircraftMating` plus `pitot-length-cap`,
  `fin-tip-box-clear`, and `canopy-protrusion-ratio`), and `assess/health.go`
  (`EvalAssemblyHealth` deterministic termination/budget invariants replacing
  brittle wall-clock test timeouts).
- **Test documentation schema and JSONL extractor (`doc`, `cmd/testschema`).**
  Added `doc/test-schema.md` (v1), `doc/test-schema-adoption.md`, the
  `ft:no-antitest=<reason>` exemption field, and the zero-dependency stdlib
  `cmd/testschema` validator/JSONL extractor.

## scrith v0.2.3 12 dec 2026

Warp Slices 2 and 3, Scrooge-native mated assemblies, voxel refinement and
crease fixes, and compile-checked agent sculpting prompts.

- **Voxel refinement safety and crease preservation (`scene/voxel`).** Fixed
  the edge-refinement degenerate-triangle crash (`refine.go` now cancels unsafe
  projected splits cleanly across shared edges without breaking watertightness),
  added optional `FieldFinish.CreaseAngle` to preserve sharp ridges under normal
  smoothing, and updated triangle-budget errors to point callers toward mated
  sub-assemblies.
- **Warp sweep fixes and analytic straight tubes (`scene/shape/warp`).** Fixed
  false `ErrMouthInterference` refusals on short oblique sweeps and smooth bends
  via monotonic departure checks, tightened straight `Sweep.Bounds()` to exact
  zero-bloat cylinder bounds with an O(1) straight distance fast path, and added
  `Tube` (`NewTube`) implementing both `Solid` and analytic `shape.Hitter` for
  straight and tapered rods, spokes, barrels, and lamp rings.
- **Warp Slices 2 and 3 (`scene/shape/warp`).** Added `ProfileSweep` with
  tapered `RoundedRect` sections, declarative twist, raked end trims and proven
  Lipschitz scaling, plus proven 1-Lipschitz quadratic `SmoothUnion`,
  `SmoothDifference` and `SmoothIntersection` with blended normals.
- **Coons shells and surface grooves (`scene/shape/warp`).** Added checked
  bilinear `CoonsShell` (`ShellCentered`, `ShellInward`, `ShellOutward`, Coons
  1967 MAC-TR-41) with corner/fold/thickness validation and UV-space `Groove`
  and `SlotArray` cuts for crisp shutlines, cooling gills, and louvers.
- **Mated assemblies, Scrooge LOD, and code-aligned prompts (`scene/shape/warp`,
  `doc/sculpting-prompts.md`).** Added `MateFrame`, hierarchical `Assembly`
  implementing `scrooge.Node` (verified against `scrooge.Frugal`), built-in
  `CheckEnvelope` and `ProbeSeat` verification helpers, and compile-checked
  agent sculpting prompt templates in `doc/sculpting-prompts.md`.
- **Shared non-fatal spatial assessment framework (`assess`, `printcheck`,
  `scene/shape/warp`).** Added `scrith/assess` (`Severity`, `Region`,
  `Measurement`, `Finding`, `PartRef`, `Subject`, `Criterion`, `Report`,
  `Progress`, `Suite` + generated mocks) as the unified reporting and recursive
  refinement contract across Scrith, Manufactory, Rigs, and Slayer.
- **Spatial linting criteria and printcheck bridge (`printcheck`,
  `scene/shape/warp`).** Bridged `printcheck.Report.AssessFindings()` and added
  `Assembly.PartsIn`, `Assembly.Subject`, `Assembly.Assess`,
  `SharpExteriorEdgeCriterion`, `SeamOverlapCriterion`, `EnvelopeCriterion`,
  `SeatOpennessCriterion`, and `FrugalLODCriterion`.

## scrith v0.2.2 11 dec 2026

3D printing, scan exchange and mesh repair geometry foundation for `assets/oakland`.

- **Pre-validation and void-bearing mesh types (`mesh`).** Added guarded,
  immutable `RawSurface` (with lazy BVH `NearestPoint`, `HitRay`,
  `WindingNumber`, `Components` and `BoundaryLoops`), `PointCloud`,
  `VertexColour` (explicit `ColourSpace` and `ColourSemantics`, attached via
  `Mesh.WithColours`) and `SolidShells` (outward exterior shell with strictly
  enclosed void shells).
- **Unsplit multi-paint voxel contouring (`scene/voxel`).** Added
  `Grid.FieldSurfacePainted` returning `PaintedMesh` (`Surface`, `FacePaints`,
  `Palette`) before `dividePaint` so paint transitions keep shared edges
  intact.
- **Read-only manufacturing verification (`printcheck`).** Added `CheckRaw`,
  `CheckSolid` and `CheckMesh` with separated `PrinterEnvelope`,
  `MaterialSpec` and `ProcessSpec` bundles, checking edge manifoldness,
  pinch vertices, BVH self-intersections, shell containment (sealed cavities
  versus open passages, inverted shells, islands), sampled wall thickness,
  evacuation throats, overhangs, bed contact and oriented build envelopes.
- **Explicit opt-in geometry repair (`repair`).** Added `Budget`
  pre-allocation checks, `Weld` (exact and tolerance with linear-light
  confidence-weighted colour blending), `PruneComponents`, `OrientShells`,
  `CapPlanar`, `AddPlinth` (refusing XY self-intersecting loops),
  `WindingRemesh` (with `inferred` face tagging, deviation statistics and
  low-evidence refusals) and `ReconstructPointCloud`.

## scrith v0.2.1 11 dec 2026

Checked Warp geometry and standalone repository branding.

- **Warp Slice 1 (`scene/shape/warp`).** Added piecewise cubic Hermite curves,
  deterministic arc-length tables, double-reflection frames, proven
  1-Lipschitz circular sweeps (`OpenEnds` and `CappedEnds`), hard booleans
  (`Union`, `Difference`, `Intersection`) and `SurfaceField` voxel adaptation
  at 100.0% statement coverage.
- **Documentation and branding.** Added `README.md`, `PACKAGES.md`,
  `CONTRIBUTING.md`, `AGENTS.md`, `doc/warp-authoring.md`,
  `doc/warp-refining-assets.md`, missing `PACKAGE.md` guides and
  Slayer-rendered hero visuals.

## scrith v0.2.0 11 dec 2026

Standalone module split from Slayer.

- **Independent foundation module.** Published `github.com/slayer-engine/scrith`
  holding local-space geometry (`maths`, `mesh`, `scene/shape`, `scene/voxel`),
  optical materials and spectra, physical elements, CPU/Metal simulations,
  the Apple Metal bridge, `cheeptune` music synthesis and shared runtime
  infrastructure pinned cleanly to `tooling v0.2.0`.
