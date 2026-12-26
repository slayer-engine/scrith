# arid

rg search terms: water, sea, lake, shore, cove, wave height field,
HeightField, GlintSlopes, spectral slopes, surf, whitecap, wake, wave
cascades, coast, continuation, oceantex

**What it is.** Where slayer keeps its water: the sea, the lake and the
shore, under one owner. Water pieces move in from other packages one at
a time. What is here is the tracer's wave surfaces (a sampled height
field, the flat plane beyond it, a surface wake), surf and whitecap
code, and the cove, which stages a shore with its optical water
surface. What has not moved yet is listed in `PACKAGES.md` under arid.

**Where it sits.** Used by `gpu`, `manufacture`, `scene/bay`,
`scene/beachsurvey`, `scene/hanauma` and others. It leans on
`oceantex` (the wave spectra), `materials`, `maths`, `scrith/scene/shape` and
`scrith/scene/thing`. Not to be confused with `oceantex`, which makes the
waves, or `terrain`, which is land.

**Start reading at.** `doc.go`; `heightfield.go` for the wave surface;
`cove.go` for the staged shore; `glint.go` for the slopes.

The sea with no edge is `sea.go` and the files named after it: `sea_crossed.go`
for bodies going across it, `sea_berthed.go` for how it carries them and is shut
out of them, `sea_bounds.go` for one too fast to lie on every wave,
`sea_white.go` for the foam on it, `sea_wet.go` for the water it leaves on
them, and `sea_past.go` for where it stood at another time. Where its own waves
break is `elements/water/whitecap`.

**Notes.** `README.md` describes only the height-field adapter
(`NewHeightField`); the package also holds the cove, surf, whitecap,
glint and sea files. The README is narrower than the package.

Caustic sheets and submerged lighting follow the same coastal wetness
mask as ray hits. Calling `Dappled` again replaces the lighting rooms.
`Crossed` and `Ashore` rebuild sheets for the changed surface.
