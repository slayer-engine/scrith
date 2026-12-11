# scene/sky

rg search terms: sky, Sky interface, Gradient, Stars, Catalogue, Hexed,
BrightStars, star catalogue, background light, miss ray, direction
radiance, NewCatalogue

**What it is.** Light arriving from infinitely far away, indexed by
direction. A sky has no intersectable geometry. A ray that misses the scene
samples the sky, or gets black when the world has none. Kinds: `Gradient`,
`Stars`, `Catalogue` (a star list), `Hexed` (a sky on a hexagonal grid),
and `Clouded`. `NewTable` averages the sky over angular cells for shared
CPU and GPU surface shading. Miss rays still sample the original sky.

**Where it sits.** Used by scene construction and by `trace` and `gpu`
for shading. It depends on `maths`, `scrith/maths/hexes`, and `scrith/maths/noise`.
`skylight` solves light transport through air, `skyglow` models city glow,
and `scene/daylight` supplies the sun's direction.

**Start reading at.** `sky.go`; `stars.go`; `catalogue.go`; `bright.go`; `table.go`.
