# scene/drawable

rg search terms: drawable, Check, Checker, Refusal, ForwardSheet, KernelRelief,
pores, weave, GPU, card, CPU-only, cannot draw, refused

**What it is.** The one list of what the graphics card can't draw of a thing:
`Check` is nil where it can, and a `*Refusal` saying what is in the way and
what to do about it where it can't. It needs no card and no cgo.

**What it asks.** The thing's material, its shape, a pane's shape, and a cover
on a posed mesh. A `Checker` looks at each material and each mesh group once.

**What it does not ask.** What depends on a whole scene: lamps, fields, the
ocean's own plane, precomputed sun, how many faces.

**Where it sits.** Above `scene/thing`, `scene/shape`, `scene/voxel` and
`elements/water/arid`. Renderers and makers of things import it.

**Start reading at.** `drawable.go`.
