# scene/thing

rg search terms: scene object, World, Thing, Material, Finish, Metal,
Lamp, Volume, Motion, Orbit, Spin, Nested, Keyed, OceanSurface, Census,
Made, finishes.yaml, glint, crinkle, subsurface

**What it is.** A shape, what it's made of and where it is. The three together
are a thing, and a thing can be in a scene. It can be on the move too: turning,
growing, or going round something else. A `World` holds all the things there
are, with the lamps and the sky, and that's what gets drawn.
[The example](example_test.go) is a ring of titanium that turns round once a
minute.

**By name.** `Nested`, `Spin`, `Growing`, `Orbit` and `Keyed` are the ways to
move, and they can be put together. `Made` joins a measured material to a finish
from `finishes.yaml`, so the same titanium can be polished or satin. `Census` and
`GeometryStorage` count what a world holds.

A `ClearMedium` is the inside of clear stuff: what a metre of it takes of the
light, and with `WithDeepLight` what deep water of it sends back up.

**Where it sits.** Used by `slayer/gpu`, `slayer/trace`, `elements/water/arid`,
`slayer/session`, `manufactory`, `slayer/scene/*` and CLI tools. Leans on
`scene/shape`, `scene/medium`, `scene/sky`, `scene/texture`, `scene/storage`,
`materials`, `film` and `mesh`. Not to be confused with `scene/shape` (bare
geometry) or `slayer/scene/world` (planet terrain).

**Start reading at.** `thing.go`; `made.go` and `finishes.yaml`;
`motion_place.go`; `census.go`.
