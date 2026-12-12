# Changelog

All notable changes to `github.com/slayer-engine/scrith` are recorded here.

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
