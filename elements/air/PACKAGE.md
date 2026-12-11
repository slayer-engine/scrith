# air

Owns the planetary air columns, measured solar spectrum input, and the
renderer-facing lighting plan. Earth's and Venus's profiles are embedded
from `earth.yaml` and `venus.yaml`. The planner translates the columns to
`skylight` shells and uses the resulting fields for sky light, direct
sunlight, and exposure.

`elements/air/sky` is the single-source dry-air scattering model used for twilight
and moonlit skies. `skyglow` solves the separate flat-grid city-light model.
Spectral conversion is in `spectrum`, and sampled surface lighting is in
`scrith/scene/sky`.
