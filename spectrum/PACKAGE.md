# spectrum

rg search terms: Spectrum, wavelength, nanometre, linear RGB, CIE, Bytes,
spectral light, bands

**What it is.** Represents wavelength-sampled light (`Spectrum`, keyed by
nanometre) and converts sampled spectra to linear `maths.Light` RGB values,
with deterministic serialization (`Bytes`) for cache keys.

**Where it sits.** Imported by `elements/air/sky`, `elements/air/skylight`,
`radiance`, `observer` and `spectrum/lines`. Leans on
`github.com/janearc/celestial` (`bands`, `length`, `measure`), `maths` and
`observer`.

**Start reading at.** `spectrum.go`.
