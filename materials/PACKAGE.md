# materials

rg search terms: materials, elements, formula, NewFormula, Material, ByName, mixture, fractions, particle, density, optical constants, x-ray attenuation, Attenuations, metals, alloys, water, semiconductors, band Red

**What it is.** What gold, brass, titanium and water are like, in numbers that
somebody measured. Ask for a metal by name, and it tells you what's in it, how
heavy it is and what it does with light. Each number comes with the paper it's
from, and says so if it's only an estimate. [The example](example_test.go) asks
why gold is yellow.

**By name.** A `Material` is a name, a `Formula` and a `Density`, in grams a
cubic centimetre. If nobody has found a source for a density, asking for it is an
error, which names the materials that have one. It may also have optical constants
for each band (`optics.go`), and how much it takes out of x-rays at each energy
(`xray.go`, `attenuation.go`), each with its source.

There are elements, mixtures and particles too, and all of them are checked as
they're made. The names that `ByName` knows, such as `gold`, `stainless-304` and
`gallium-arsenide`, are in `metals.go`, `alloys.go`, `semiconductors.go`,
`xray.go` and `yard.go`. Ask it for one it doesn't know, and it lists them all.

**Where it sits.** Imported by `arid`, `manufacture`, `scrith/scene/thing`,
`scene/smoke`, `scene/beachsurvey`, `set` and `trace`. It imports no
slayer package. Not to be confused with `scrith/scene/texture` or the
`scrith/scene/thing` surfaces, which use these values.

**Start reading at.** `materials.go` for `Material`, `NewFormula` and
the element weights; `optics.go`; `xray.go`.

**Notes.** One of its own test files (`metals_thing_test.go`) imports
it. Subpackages `fibre`, `specimen` and `tissue` are separate packages.
