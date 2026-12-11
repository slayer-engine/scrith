# skyglow

rg search terms: city sky glow, light pollution, scattered city light, flat air
layer, lattice, grid of cells, source, solve, optical depth, emitter, night glow

**What it is.** Works out the light a flat layer of air gathers from what
shines in a city and sends back: the dim, coloured, uneven glow over a street,
brightest low over the brightest blocks. Nothing is painted; the glow is the
city's own light scattered by the air. The air is a grid of cells
(`grid.go`, `lattice.go`), each scattering what reaches it; `solve.go` sums
point sources through the layer, and `report.go` reports the result.

**Where it sits.** `session` builds the glow and supplies it to rendering.
The solver works on a flat grid. `skylight` solves daylight through
spherical shells around a planet.

**Start reading at.** `doc.go` for the model; `solve.go` for the solver;
`source.go` for emitters.
