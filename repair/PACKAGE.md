# repair

rg search terms: mesh repair, weld, prune, orient, planar cap, plinth,
winding number, remesh, point cloud reconstruction, Budget, Weld,
PruneComponents, OrientShells, CapPlanar, AddPlinth, WindingRemesh,
ReconstructPointCloud

**What it is.** Explicit opt-in geometry-changing operations on bounded
`mesh.RawSurface` and `mesh.PointCloud` inputs. Operations check `Budget`
before allocating working grids, preserve or transfer vertex attributes and
tag invented triangles as inferred.

**Where it sits.** Imports `maths`, `mesh`, `printcheck` and `scene/voxel`.
Called explicitly by capture and print preparation workflows; never run
silently on strict CAD imports. Read-only checks live in `printcheck`.

**Start reading at.** `budget.go` for `Budget` and pre-allocation checks;
`weld.go`, `prune.go`, `orient.go` and `plinth.go` for mesh repairs;
`remesh.go` for Generalized Winding Number reconstruction; `cloud.go` for
oriented point-cloud reconstruction.
