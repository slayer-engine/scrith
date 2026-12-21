# scene/medium

rg search terms: density field, volume medium, Medium, cloud, Clouds,
smoke, plume, aerosol, aurora, afterburner, jet, grove, canopy, fizz, wake,
sediment, gas giant, atmosphere, Layer, choices.yaml

**What it is.** Describes density fields that rays pass through: smoke,
clouds, atmospheres, gas giants, and also aurora, jets, afterburners,
groves, wakes and sediment plumes. Density is evaluated in local space;
materials supply optical properties and the renderer integrates them. A gas
giant can thicken continuously below its visible cloud tops.

**Where it sits.** Used by `gpu`, `manufacture`, `flame`, `plume`,
`scrith/scene/thing`, `scrith/scene/gas`, `scene/bodies`, `render/shortcut` and several
`cmd/` tools. Leans on `maths` and `scrith/maths/noise`. Not to be confused with
`scrith/scene/gas` (optics of gases) or `scrith/scene/thing`, whose `Volume` holds a
medium in a world.

**Start reading at.** `medium.go` for the `Medium` interface; `layer.go`;
`cloud.go` and `clouds.go`; `choices.yaml` for picked numbers.

**Moving plumes.** `Afterburner` with a `Speed` moves as gas does: standing
cells that breathe and slide, puffs carried downstream at half of `Speed`, and
a far end that sways. Its numbers are the constants in `afterburner.go`, each
marked picked. It says its `Finest` detail so a renderer that samples it to a
grid refines the grid. With `Speed` nought it is the old plume, value for value.
