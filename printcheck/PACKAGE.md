# printcheck

rg search terms: manufacturing check, 3D printing, watertight, manifold,
pinch vertex, self-intersection, sealed cavity, wall thickness, overhang,
evacuation, build envelope, CheckRaw, CheckSolid, CheckMesh, Profile

**What it is.** Read-only manufacturing verification on raw and canonical
triangle geometry. It measures edge manifoldness, vertex-link pinch defects,
non-adjacent triangle intersections, shell containment, sealed cavities versus
open passages, sampled wall thickness, overhang fraction, bed contact and
oriented build-envelope fit without modifying any input mesh.

**Where it sits.** Imports `maths` and `mesh`. Used by `repair`,
`assets/oakland`, `manufactory/gadgets/assembly` and `slayer/door`.
Geometry-changing operations live separately in `repair`.

**Start reading at.** `profile.go` for `PrinterEnvelope`, `MaterialSpec`,
`ProcessSpec` and starter provisional profiles; `report.go` for `Report` and
`Finding`; `check.go` for `CheckRaw`, `CheckSolid` and `CheckMesh`;
`intersect.go` for BVH triangle intersection checks.
