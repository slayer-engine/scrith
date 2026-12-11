# elements/air/sky

rg search terms: single scattering, distant light, sky table, Sky, twilight,
moonlit sky, sunlit sky, dry air, celestial atmosphere

**What it is.** Models a planetary sky lit by a single distant light source
(the sun or full moon) using single scattering through dry air, tabulated
over elevation and azimuth and interpolated on query. Below the horizon it
returns the horizon value; when the light sits below the horizon it models
twilight.

**Where it sits.** Imported by scene and sky builders in `slayer`. Leans on
`github.com/janearc/celestial/atmosphere`, `maths`, `scene/sky` and
`spectrum`. Not to be confused with `scene/sky` (the general distant-light
interface) or `elements/air/skylight` (monochromatic scattered sunlight).

**Start reading at.** `sky.go` for `Sky` and single-scattering construction;
`table.go` for direction-table interpolation.
