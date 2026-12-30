# scene/shape

rg search terms: geometry, Shape, Sphere, Plane, Tube, Mesh, MeshGroup,
HeightField, triangle, normal, GeometricNormal, ray hit, local
coordinates, bounding, collision

**What it is.** Balls, floors, tubes, meshes and hills. A shape says where a
surface is and nothing else: not what it's made of, and not where in the world
it stands. Ask it how far away you are and it never says more than it really
is, so a ray can safely go that far. [The example](example_test.go) asks a ball
where a ray meets it.

Each of them (`Sphere`, `Plane`, `Tube`, `Mesh`, `MeshGroup`, `HeightField`) is
centred on a nought of its own, and answers what tracing and collision need to
know.

**Where it sits.** Used by `slayer/gpu`, `elements/water/arid`,
`scene/shape/globe`, `scene/shape/warp`, `slayer/fermat`, `scene/thing`,
`manufactory`, and Ferruccio's native packages. Leans on `mesh`, `maths` and
`scene/storage`. Not to be confused with `scene/thing`, which places a shape
with a material in a world.

**Start reading at.** `shape.go` for the `Shape` interface; `mesh.go`;
`heightfield.go`; `group.go`; `picks.yaml` for picked numbers.
