# Scrith packages

A guide to package responsibilities and boundaries in
`github.com/slayer-engine/scrith`. Import paths below are relative to
`github.com/slayer-engine/scrith/`. Each package directory also holds a
`PACKAGE.md` with search terms and entry points.

## Geometry and arithmetic

- **[assess](assess/PACKAGE.md):** shared non-fatal spatial assessment,
  `Finding`, `Report`, `Progress`, `Subject`, `Criterion`, and `Suite`
  primitives used across Scrith, Manufactory, Rigs, and Slayer.
- **[maths](maths/PACKAGE.md):** vectors, rays, boxes, orientations,
  subspaces, linear RGB light, wavelength bands and shared helpers. Right-handed,
  Y up, negative Z forward. See [maths/README.md](maths/README.md).
- **[maths/hexes](maths/hexes/PACKAGE.md):** hexagonal tilings of spheres,
  cylinder interiors and planes, with point-to-tile lookup and refinement.
- **[maths/noise](maths/noise/PACKAGE.md):** stateless seeded hashes and
  smooth noise with no shared mutable random stream.
- **[maths/strategies](maths/strategies/PACKAGE.md):** shared rendering
  strategy maths: camera-box visibility and light-tree partitioning.
- **[maths/strategies/scrooge](maths/strategies/scrooge/PACKAGE.md):** demand-driven
  detail budgeting so nothing is built finer than a picture can show.
- **[mesh](mesh/PACKAGE.md):** validated triangle meshes with lazy bounding
  hierarchies, weld-preserving refits, surface picking, rest points, fibres, wind deformation,
  pre-validation `RawSurface` and `PointCloud`, `VertexColour` and `SolidShells`.
- **[mesh/cast](mesh/cast/PACKAGE.md):** dual triangle mesh construction from
  a hexagonal tiling.
- **[printcheck](printcheck/PACKAGE.md):** read-only manufacturing checks
  (manifoldness, pinch vertices, self-intersections, shell containment,
  cavities, sampled wall thickness, evacuation, overhangs and build envelopes).
- **[repair](repair/PACKAGE.md):** explicit opt-in mesh and point-cloud repair
  (welding, area/confidence pruning, shell orientation, planar/plinth capping,
  budgeted Generalized Winding Number remeshing and point-cloud reconstruction).
- **[scene/shape](scene/shape/PACKAGE.md):** local-space shapes (`Shape`,
  `Hitter`, `GeometricNormaler`, `Sphere`, `Plane`, `Tube`, `Mesh`,
  `MeshGroup`, `HeightField`).
- **[scene/shape/globe](scene/shape/globe/PACKAGE.md):** planet-sized sphere
  centred at the local origin with horizon-safe intersection arithmetic.
- **[scene/shape/warp](scene/shape/warp/PACKAGE.md):** checked local-space
  parametric and implicit geometry (cubic Hermite curves, double-reflection
  frames, proven 1-Lipschitz circular sweeps, hard booleans and voxel field
  adapter).
- **[scene/voxel](scene/voxel/PACKAGE.md):** palette-painted cube grids with
  exact ray stepping, continuous `SurfaceField` contouring and mesh smoothing.
- **[scene/voxel/vox](scene/voxel/vox/PACKAGE.md):** MagicaVoxel `.vox`
  reader and writer (versions 150 and 200) with Z-up axis conversion.
- **[scene/voxel/carve](scene/voxel/carve/PACKAGE.md):** procedural voxel
  carving from ordered fill/carve specs, noise roughening and height bands.

## Optical materials, spectra and scattering

- **[materials](materials/PACKAGE.md):** elements, chemical formulas, bulk
  optical materials, mixtures and particles from measured refractive data.
- **[materials/fibre](materials/fibre/PACKAGE.md):** single-fibre scattering
  for circular dielectric shafts. See [materials/fibre/README.md](materials/fibre/README.md).
- **[materials/tissue](materials/tissue/PACKAGE.md):** diffuse optical flux
  crossing finite layered media.
- **[radiance](radiance/PACKAGE.md):** spectral radiance per square metre,
  steradian and nanometre, including Planck black-body emission.
- **[spectrum](spectrum/PACKAGE.md):** wavelength-sampled light and conversion
  to linear RGB.
- **[spectrum/lines](spectrum/lines/PACKAGE.md):** emission colours built
  from elemental spectral lines.
- **[observer](observer/PACKAGE.md):** CIE 1931 standard observer colour
  conversion from spectral light.
- **[scatter/mie](scatter/mie/PACKAGE.md):** Mie scattering from Maxwell's
  equations for single spheres and size distributions.
- **[scatter/rayleigh](scatter/rayleigh/PACKAGE.md):** molecular Rayleigh
  cross-section, phase function and importance sampling.

## Scene primitives

- **[scene/assembly](scene/assembly/PACKAGE.md):** parts hung on mounts, the
  joints that move them, and whether each pin fits its bore.
- **[scene/thing](scene/thing/PACKAGE.md):** scene objects, materials,
  finishes, lights, volumes, nested motions and geometry census.
- **[scene/medium](scene/medium/PACKAGE.md):** participating density fields
  for smoke, clouds, atmospheres, discs, jets, plumes and cavities.
- **[scene/gas](scene/gas/PACKAGE.md):** band-dependent absorption,
  scattering and phase functions for planetary gases.
- **[scene/sky](scene/sky/PACKAGE.md):** distant illumination indexed by
  direction for CPU and GPU shading.
- **[scene/texture](scene/texture/PACKAGE.md):** procedural and image-mapped
  3D surface appearance (checkers, hexes, bands, storms, aurorae, wood,
  wireframes).
- **[scene/storage](scene/storage/PACKAGE.md):** geometry memory ownership
  accounting independent of renderer selection.
- **[scene/swatches](scene/swatches/PACKAGE.md):** named paint box used by
  the original scenes.
- **[scene/autopopulate](scene/autopopulate/PACKAGE.md):** fixed-lattice
  distribution of authored scenery candidates.
- **[scene/footprint](scene/footprint/PACKAGE.md):** perspective-view screen
  footprint estimation for bounded geometry.

## Places and routes

- **[waypoints](waypoints/PACKAGE.md):** planned routes for vehicles of every
  kind: waypoints, a regime for each leg (`Surface` along a body's surface;
  `Transfer` and `Assist` present and refusing as unbuilt), the track a route
  works out to, with its speed, height, heading, Mach and attitude readings,
  fields (`Empty`, `Gravity`) and a `thing.Motion` for a scene.
- **[waypoints/frame](waypoints/frame/PACKAGE.md):** bodies and the inertial,
  surface and local frames that hang on them, carrying a state between
  frames, and geodesy (geodetic places, great circles and rhumb lines). The
  ground of the `waypoints` package of routes.

## Physical elements

- **[elements/air](elements/air/PACKAGE.md):** planetary air columns and
  light-transport planning.
- **[elements/air/moonlight](elements/air/moonlight/PACKAGE.md):** full-moon
  illumination and atmospheric attenuation.
- **[elements/air/sky](elements/air/sky/PACKAGE.md):** single-scattering sky
  tables from distant light.
- **[elements/air/skyglow](elements/air/skyglow/PACKAGE.md):** urban skyglow
  scattered back by an overhead air layer.
- **[elements/air/skylight](elements/air/skylight/PACKAGE.md):** monochromatic
  sunlight scattered by planetary air and ground.
- **[elements/earth/biome](elements/earth/biome/PACKAGE.md):** tile painting
  from seeded height and wetness fields.
- **[elements/earth/occultation](elements/earth/occultation/PACKAGE.md):**
  ring optical-depth profile reader for PDS Ring-Moon Systems Node data.
- **[elements/earth/planet](elements/earth/planet/PACKAGE.md):** reflected
  starlight from layered planetary atmospheres.
- **[elements/earth/strew](elements/earth/strew/PACKAGE.md):** multi-scale
  ground-founded stone scattering over terrain.
- **[elements/earth/terrain](elements/earth/terrain/PACKAGE.md):** measured
  elevation raster reader and terrain mesh builder.
- **[elements/earth/titan](elements/earth/titan/PACKAGE.md):** planetary
  ground heights combining measured maps with procedural continuation.
- **[elements/earth/titan/over](elements/earth/titan/over/PACKAGE.md):**
  fine procedural relief layered over a fixed stretch of mapped ground.
- **[elements/earth/titan/terrace](elements/earth/titan/terrace/PACKAGE.md):**
  cut-and-fill terraced slopes with dry-stone retaining walls.
- **[elements/earth/weather](elements/earth/weather/PACKAGE.md):** thin
  rotating-sphere atmospheric circulation model.
- **[elements/earth/weathering](elements/earth/weathering/PACKAGE.md):**
  world-level surface weathering rules across a set.
- **[elements/fire/embers](elements/fire/embers/PACKAGE.md):** prescribed
  firebrand trajectories and cooling.
- **[elements/fire/firefront](elements/fire/firefront/PACKAGE.md):**
  prescribed ignition scheduling over fuel locations.
- **[elements/fire/flame](elements/fire/flame/PACKAGE.md):** firelight from
  hot soot and size-dependent flame puffing.
- **[elements/fire/fuelbed](elements/fire/fuelbed/PACKAGE.md):** surface
  layer heat and fuel evolution.
- **[elements/fire/plume](elements/fire/plume/PACKAGE.md):** buoyant smoke
  plumes above fires.
- **[elements/water/arid](elements/water/arid/PACKAGE.md):** unified ocean,
  lake and shore water owner. See [elements/water/arid/README.md](elements/water/arid/README.md).
- **[elements/water/arid/oceantex](elements/water/arid/oceantex/PACKAGE.md):**
  published-formula CPU ocean renderer from beach to orbit. See
  [elements/water/arid/oceantex/README.md](elements/water/arid/oceantex/README.md).
- **[elements/water/foam](elements/water/foam/PACKAGE.md):** white water once it
  is made: how much lies where, how it goes, and the lace it opens into.
- **[elements/water/spray](elements/water/spray/PACKAGE.md):** the water a body
  throws into the air where it drives into the sea, and the cloud its drops are.
- **[elements/water/wake](elements/water/wake/PACKAGE.md):** the waves a body
  raises and the foam it leaves in the water it moves through, from its shape
  and its speed. Berths measure hull depth separately from wave exclusion.
- **[elements/water/wet](elements/water/wet/PACKAGE.md):** the water that clings
  to a body in the sea: how high up it that has come of late, and how it looks.
- **[elements/water/whitecap](elements/water/whitecap/PACKAGE.md):** the white a
  wind makes of the open sea: which of its waves break, and the foam they leave.

## Simulations

- **[simulation/flow](simulation/flow/PACKAGE.md):** periodic 2D
  incompressible Navier-Stokes CPU reference. See
  [simulation/flow/README.md](simulation/flow/README.md).
- **[simulation/gravitational](simulation/gravitational/PACKAGE.md):** weak
  vacuum plane-front gravitational strain propagation. See
  [simulation/gravitational/README.md](simulation/gravitational/README.md).
- **[simulation/optics](simulation/optics/PACKAGE.md):** angular-spectrum
  monochromatic scalar wave propagation. See
  [simulation/optics/README.md](simulation/optics/README.md).
- **[simulation/spectral](simulation/spectral/PACKAGE.md):** 2D complex
  Fourier transforms (CPU and Metal). See
  [simulation/spectral/README.md](simulation/spectral/README.md) and
  [simulation/spectral/README-METAL.md](simulation/spectral/README-METAL.md).
- **[simulation/waves](simulation/waves/PACKAGE.md):** independent Fourier
  oscillators for linear surface waves. See
  [simulation/waves/README.md](simulation/waves/README.md).

## Metal bridge, film and frame

- **[metal](metal/PACKAGE.md):** cgo bridge to Apple's Metal API, runtime
  shader compilation, shared kernels, grid streaming and ray-tracing
  acceleration structures.
- **[film](film/PACKAGE.md):** emitters and camera projections.
- **[render/frame](render/frame/PACKAGE.md):** rendered pixel grid holding
  linear light, coverage and first-hit depth.
- **[trace/extant](trace/extant/PACKAGE.md):** trace mode kinds and active
  trace stack markers shared by renderers.

## Music and clocks

- **[music/cheeptune](music/cheeptune/PACKAGE.md):** deterministic score
  synthesizer and musical clock. See
  [music/cheeptune/README.md](music/cheeptune/README.md).
- **[music/cuesheet](music/cuesheet/PACKAGE.md):** music-driven scene channel
  evaluator. See [music/cuesheet/README.md](music/cuesheet/README.md).
- **[music/beats](music/beats/PACKAGE.md):** editable audio beat grids. See
  [music/beats/README.md](music/beats/README.md).

## Infrastructure

- **[diskcache](diskcache/PACKAGE.md):** content-keyed disk cache under
  `SLAYER_CACHE`. See [diskcache/README.md](diskcache/README.md).
- **[observability](observability/PACKAGE.md):** opt-in metrics and profiling
  endpoints.
- **[research](research/PACKAGE.md):** named sourced constants loaded from
  `research-derived-data.yml`.
- **[slayerconfig](slayerconfig/PACKAGE.md):** shared reader for
  `~/.config/slayer/config` (`SLAYER_CONFIG`).
- **[slayerconfig/configtest](slayerconfig/configtest/PACKAGE.md):** test
  helper isolating `SLAYER_CONFIG` from user settings.
