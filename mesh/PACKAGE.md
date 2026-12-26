# mesh

rg search terms: triangle mesh, bounding hierarchy, ray hit, nearest point,
New, NewWithFibres, Picker, Chord, Growers, rest points, wind, shape.Shape,
BVH, tree growth, RawSurface, PointCloud, VertexColour, SolidShells

**What it is.** Slayer's triangle mesh. `New` validates the geometry and
returns a `Mesh` that implements `scene/shape.Shape` (bounds, distance, hit,
normal). A bounding hierarchy for ray and nearest-point queries is grown once,
at the first query, not at construction. Variants carry rest points, fibres
and vertex colours (`NewWithRestPoints`, `NewWithFibres`, `WithColours`).

`Mesh.Moved` refits the original hierarchy in face order. Corners at the
same position in the original faces must move together, including after
`WithColours` or an earlier move. Splitting such a weld returns `ErrMesh`.

**Pre-validation and void containers.** `RawSurface` holds bounded triangle
soups with explicit defects for `printcheck` and `repair`, with BVH nearest,
ray-hit and winding queries. `PointCloud` holds bounded 3D observations.
`SolidShells` pairs a closed exterior `Mesh` with enclosed void shells.

**Where it sits.** Imported by `manufactory/bioforms/*`, `mesh/cast`,
`printcheck`, `repair`, `typography`, `elements/earth/terrain`,
`assets/oakland`, `slayer/trace` and `slayer/improv`. It leans on `maths` and
`scene/storage`. Not to be confused with `scene/shape`, which defines the
interface, or `elements/earth/titan`, which makes ground over a map.

**Start reading at.** `mesh.go` for `Mesh` and `New`; `raw.go`,
`pointcloud.go`, `colour.go` and `solids.go` for exchange inputs;
`hierarchy.go` for the bounding hierarchy; `picker.go` for surface picking.
