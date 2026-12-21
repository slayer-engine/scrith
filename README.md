![Scrith — the foundation of your universe.](doc/media/banner.png)

_Scrith foundation ring (`scene/shape.Tube`), checked hollow Warp conduits
(`scene/shape/warp.Sweep` with a boolean `Difference` port), measured
Titanium and Gold (`materials`, `scene/thing`), and starfield
(`scene/sky.Stars`), ray-traced with Slayer._

# Scrith

Scrith (`github.com/slayer-engine/scrith`) is the Go foundation library
underneath [Slayer](https://github.com/slayer-engine/slayer) and its
companion tools. It holds local-space shapes, optical materials, spectral
radiance, physical elements, wave and flow simulations, the Apple Metal
bridge, music synthesis and shared runtime infrastructure.

Scrith is a library module, not a standalone renderer or CLI. Scene
authoring, tracing and development live in
[Slayer](https://github.com/slayer-engine/slayer); procedural recipes live in
[Manufactory](https://github.com/slayer-engine/manufactory); film stocks live
in [ninjafilm](https://github.com/slayer-engine/ninjafilm); and the macOS
editor lives in [Ferruccio](https://github.com/slayer-engine/ferruccio).

**[Package map](PACKAGES.md)** · **[Changelog](CHANGELOG.md)** · **[Contributing](CONTRIBUTING.md)** · **[Agent guide](AGENTS.md)** · **[Sculpting prompts](doc/sculpting-prompts.md)** · **[Warp authoring](doc/warp-authoring.md)** · **[Slayer engine](https://github.com/slayer-engine/slayer)**

## Checked geometry with Warp

![Ferrari 288 GTO front-quarter assembly study: sculpted hood vents, deep NACA side ducts, five-spoke star wheels, and crisp clearcoat reflections rendered via ordinary slayer draw.](doc/media/288gto-front-quarter.png)

![Ferrari 288 GTO rear-quarter detail: flying buttresses, louvered engine deck, triple rear fender cooling gills, hollow tail-lamp sockets, and quad exhaust tips.](doc/media/288gto-rear-quarter-detail.png)

_288 GTO mated Warp assembly study (authored in Manufactory YAML with
[studio scene](doc/media/assets/288gto-studio.yaml) and rendered directly with
ordinary `slayer draw`)._

![Hollow S-bend titanium ventilation duct with a boolean side inspection port and gold mounting collars resting on a dark satin studio floor.](doc/media/warp-duct.jpg)

_Slice 1 hollow S-bend `warp.Sweep` duct with `OpenEnds`, a `warp.Difference`
side inspection port and `Curve.AtLength`-placed gold collars, ray-traced
directly through `slayer/trace` on `scene/shape/warp`._

[Sculpting prompts](doc/sculpting-prompts.md) ·
[Mechanical & organic Warp](doc/warp-mechanical-and-organic.md) ·
[Create new assets with Warp](doc/warp-authoring.md) ·
[Refine extant assets with Warp](doc/warp-refining-assets.md) ·
[Package reference](scene/shape/warp/PACKAGE.md)

## What is in Scrith

| Area | Packages | Summary |
|---|---|---|
| Geometry and arithmetic | `assess`, `maths`, `maths/hexes`, `maths/noise`, `maths/strategies`, `mesh`, `printcheck`, `repair`, `scene/shape`, `scene/shape/warp`, `scene/voxel` | Shared spatial assessment, right-handed Y-up vectors, rays, boxes, meshes, manufacturing checks, opt-in scan repair, checked sweeps and voxel grids. |
| Materials and light | `materials`, `radiance`, `spectrum`, `observer`, `scatter/mie`, `scatter/rayleigh` | Measured refractive indices, Planck emission, spectral-to-linear-RGB conversion and scattering laws. |
| Scene primitives | `scene/thing`, `scene/medium`, `scene/gas`, `scene/sky`, `scene/texture`, `scene/storage`, `scene/footprint` | Local geometry placed with materials, participating media, distant skies and 3D procedural textures. |
| Physical elements | `elements/air/...`, `elements/earth/...`, `elements/fire/...`, `elements/water/...` | Atmospheric scattering, terrain and weather, firelight and plumes, and physical ocean rendering. |
| Simulations | `simulation/flow`, `simulation/gravitational`, `simulation/optics`, `simulation/spectral`, `simulation/waves` | Reference fluid, wave, Fourier and scalar-optics solvers with Metal-backed internal kernels. |
| Metal bridge | `metal` | Go-to-Apple-Metal cgo bridge with runtime kernel compilation and hardware ray-tracing structures. |
| Film, frame and trace | `film`, `render/frame`, `trace/extant` | Camera projections, emitters, linear-light pixel frames and trace mode tags. |
| Music and clocks | `music/cheeptune`, `music/cuesheet`, `music/beats` | Deterministic synthesizer, beat grids and audio-synchronized scene cue clocks. |
| Engine infrastructure | `diskcache`, `observability`, `research`, `slayerconfig` | Content-keyed disk cache, opt-in profiling, sourced research constants and shared settings reader. |

See [PACKAGES.md](PACKAGES.md) for every package and its starting file. Each
package directory also carries a `PACKAGE.md` with search terms, boundaries
and entry points.

## Using Scrith

Scrith targets the Go toolchain pinned in `go.mod` and runs on CPU across
platforms; packages using `metal` require macOS with Apple Silicon or a
Metal-capable device and cgo.

```sh
go get github.com/slayer-engine/scrith@latest
```

Coordinates across `maths` and `scene/*` are right-handed, metres, Y up and
negative Z forward unless a package explicitly documents another convention
(for example, `elements/water/arid/oceantex` uses east-north-up and converts
at the `arid` boundary).

## Checking the repository

From a local checkout of Scrith:

```sh
# Fast non-draw hot suite
game run test-hot

# Paired test header and anti-test check
go tool testaudit lint ./...

# Style, comment and hygiene lint
game lint
```

Metal tests and coverage run on a serialized GPU lane (`game run cover-metal`,
see `scripts/metal-cover.sh`). Do not run full GPU draw tests concurrently.

## Slayer engine ecosystem

Scrith is part of the `slayer-engine` suite of Go modules:

- **[slayer](https://github.com/slayer-engine/slayer):** ray tracer, scene
  staging, CPU and Metal renderers, and CLI.
- **[manufactory](https://github.com/slayer-engine/manufactory):** procedural
  models, plants, creatures, buildings and checked recipes.
- **[ninjafilm](https://github.com/slayer-engine/ninjafilm):** photographic
  film stocks and darkroom development.
- **[assets](https://github.com/slayer-engine/assets):** shared sets, models,
  rigs, icons and golden test data.
- **[ferruccio](https://github.com/slayer-engine/ferruccio):** native macOS
  scene editor on Apple Silicon.
- **[azazel](https://github.com/slayer-engine/azazel),
  [omnipositor](https://github.com/slayer-engine/omnipositor),
  [slash](https://github.com/slayer-engine/slash),
  [grissom](https://github.com/slayer-engine/grissom),
  [tooling](https://github.com/slayer-engine/tooling):** render queue,
  compositor, interactive shell, terrain server and shared test auditing.

## License

Apache License 2.0. See [LICENSE.txt](LICENSE.txt).
