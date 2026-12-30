# Changelog

All notable changes to `github.com/slayer-engine/scrith` are recorded here.

## scrith v0.2.7

- **Code that asks a material its density has to change (`materials`).** `Density` returns
  a number and an error, and no longer answers nought for one it doesn't know. The metals
  and steel have theirs now, steel has an estimated optics, and `Formula` says what a
  material is made of.
- **A sweep that turns back keeps all of itself (`scene/shape/warp`).** `ProfileSweep`,
  and so every `Volute`, cut its ends with whole planes. An impeller's blades have an
  inside; the impeller, rotary block and volute are 1-Lipschitz; a piston block's crank
  frames are on its outside faces.
- **A bent rod that tapers gets thinner (`scene/shape/warp`).** On a bent line a round
  `ProfileSweep` was too fat: by a tenth where its radius shrinks 4 mm in every 10, and by
  1 part in 200 where it shrinks 1 mm in 10. It's as thick as you ask now, all along, and
  a pattern along it starts at one cut and ends at the other.
- **The card draws light under a skin (`scene/drawable`).** `Check` says yes to `Subsurface`, and
  to a finish that gives its relief as numbers, by the new `KernelRelief`. Slayer draws both
  from v0.2.4.
- **A wall that tapers or twists faces the right way (`scene/shape/warp`).** The shape of a
  `ProfileSweep` was right, but its `Normal` left a twist out, and leant too far in the
  round corners of a taper: by 7.7 degrees on a rod from 50 mm to 10 over 100. The audit
  of sharp edges goes by it, so the radius that gives can move by a few parts in a hundred.
- **An overlap says two things, and its number is about twice what it was
  (`scene/shape/warp`, `assess`).** The number held against your limit is how thick the
  piece is that two parts share, and not how deep its middle is. For a part that's buried
  in the other it's how far one must move to be clear, so a wall is found however thin it
  is. The finding says which it was held to, and why. The hint and `Finding.Remedy` say how
  far to move. Where a hole is only a little too small, the hint starts with that.
- **Refusals say more.** A refused assembly fit says by how much it misses, a refused strew
  which number is wrong, a Coons shell a thickness it will take, and `materials.ByName`
  which names it knows.

- **A frosted mirror (`scene/thing`, `film`).** `Material.Frost` is how far what a surface
  mirrors is blurred, as `Satin` is for a lamp's highlight. `FrostFace` picks the small face
  one sample mirrors by (`OnFace`), and `FrostShadow` is what its shadowing lets leave.
  Nothing has any unless it says so.
- **Lamps with a size (`film`).** `Broad` is a lamp that is a ball or a rectangle. A renderer
  stands it in a different place on itself for each sample of a pixel (`OnLamp`, `From`), so a
  shadow is sharp near its edge and soft far off. To whoever asks no more it is its middle.
- **What the graphics card can't draw (`scene/drawable`).** `Check` says whether the
  card can draw a thing, and what to do where it can't. It was slayer's own list, and
  now whoever makes a thing can ask too.
- **Cell noise is nearly three times as quick (`maths/noise`).** `Cellular` worked
  out the point of every one of the twenty seven cells about a place. It leaves out
  those that begin too far off to matter. What it returns is the same to the bit.
- **The cue sheet (`scene/cue`) is new.** What a film's `cues.json` holds, and reading,
  writing and checking it. A sheet says its version, 1; a version or a field it
  doesn't know is refused by name.
- **Work can wait for its turn on the device (`metal`).** With `METAL_TURN` naming a
  file, a program that is ready to use the card writes it and waits until somebody takes
  it away. What it does before that goes on beside another's work.

## scrith v0.2.6 27 dec 2026

One word for each way of putting parts together. `warp.Assembly` has a new name,
so code that uses it has to change.

- **How parts hang together and move (`scene/assembly`).** It comes down from
  manufactory. A `Mount` is a place on a part, a `Mate` says that two meet, and
  an `Assembly` is parts hung on mounts. `Spin`, `SliderCrank`, `RadialLinkage`
  and `Pulse` move them, and `CheckReference` measures whether each pin is in its
  bore. There a mount was an attachment, and an assembly was a node.
- **`warp.Assembly` is `warp.SolidGroup`.** It is a named group of solids, as
  `shape.MeshGroup` is of meshes. `NewAssembly` is `NewSolidGroup`,
  `AssemblySpec` is `SolidGroupSpec`, and `ErrEmptyAssembly` is `ErrEmptyGroup`.
  What it does is as it was.

## scrith v0.2.5 26 dec 2026

The way to the graphics processor (`metal`) is quicker to start and says more
about what it is doing. Nothing public was taken away.

- **Small jobs come back sooner.** A wait ends when the device says it is done,
  the kernels a session has made are kept, and what has not changed since the
  last dispatch is not sent again. A small grid of rays takes about 40% less
  time. A large picture, where nearly all the time is the drawing itself, takes
  as long as before.
- **Send work and go on (`Session.Submit`, `Flight`).** `Wait` ends one flight's
  wait and no other's when its context ends, and `Timing` says where the time
  went. `CommitContext` is both in one call.
- **The same work many times (`Session.CompilePlan`, `Plan`).** The steps are
  checked once and go to the device in one call. `Session.Pipeline` is a kernel
  held by hand, and `TuneThreadgroup` times it in several group shapes, on
  buffers of its own.
- **Buffers that know whose they are (`Buffer`).** `PrivateBuffer` is memory
  only the device reads, `Copy` moves between buffers on the device, and `Slice`
  is a part of one. `WithNumbers` and `WithBytes` lend the memory to a function,
  and the session will not submit until it is given back.
- **`Buffer.Numbers` is nil while a flight is out.** It is nil for a private
  buffer too, and all zeros after its session closes, where it was memory
  already let go. Ask again after `Wait`; don't keep the slice from before.
- **Rays round a black hole that does not turn.** Their steps leave out the
  terms that are nought when the spin is, and a hole that turns is worked out as
  it was.

## scrith v0.2.4 25 dec 2026

The sea and what goes through it: waves raised by a body, foam, spray, wet
skins, and the light that waves gather. Nothing public was taken away.

- **A body moving through the sea raises waves (`elements/water/wake`).** They
  are worked out from its faces and its speed and nothing else: `Body.Raise` for
  one that always went so, `Voyage` for one that turns, leans, dives or changes
  speed, `Pool` for the rings of one that goes in and out. `Berth` is the room
  it takes up, where no water stands.
- **The sea carries bodies (`elements/water/arid`).** `Sea.Crossed` lays them on
  it with their waves, `Sea.Ridden` floats one on the waves that are there, and
  `Bounding` throws one off them that goes too fast to lie on every wave. `Past`
  is the sea at another time, asked for at a few places.
- **One foam (`elements/water/foam`, `elements/water/whitecap`).** Hulls,
  splashes, seas over a deck and breaking crests all write how much there is and
  how old. It opens into lace and goes. A wind has as many whitecaps as were
  counted at sea.
- **Water in the air (`elements/water/spray`).** A skin that drives into the sea
  throws a sheet that tears into strings and drops. Also the roostertail of a
  propeller half out of the water, the crown and the column of a splash, the
  plumes of a submarine's vents, and the boil of air let go under water.
  A steep sea that slaps at a side leaves foam there, and a swell does not.
  Only a sheet that goes fast through the air has a mist torn off it.
- **Wet surfaces (`elements/water/wet`).** A body is wet as far up as the sea
  and its own spray came: a film that runs down in threads and is gone in
  seconds, and what is matt dark for most of a minute.
- **Light through the waves (`elements/water/dapple`).** The bright net that
  waves gather on what is just under the water, and the one they throw up a
  boat's side, from the surface as it stands and the laws of light alone.
  `Sea.Dappled` gathers it round each body on a sea. How deep it goes, and how
  much of it shows, are picked. `Opens` is the window the sky is seen through
  from under the water.
- **The sea's own light (`elements/water/arid/oceantex`, `scene/thing`).** A
  clear medium may send light back up from its depth, and more where it is milky
  with bubbles, as sea water has been measured to do
  (`ClearMedium.WithDeepLight`).
- **How deep, and how much light (`elements/water/arid`).** A sea says how deep
  a place is in it, how slow light goes there, and what is sheltered from it.
- **A mesh that moves (`mesh`).** `Mesh.Moved` puts the corners of a mesh
  somewhere else and keeps its faces and the order of its tree, so a skin that
  bends isn't made again for each frame. One large character took 5.8 s to make
  where it had taken 11.1. `SharesOrder` says whether two meshes were moved from
  one, and `Loose` how much more work the moved tree is for a ray.
- **Rays spread evenly at any number a side (`film`).** At 3, 5, 6 or 7 rays a
  side, a line thinner than a pixel was met by none of them or by two. Each ray
  has a row and a column of the pixel to itself now. Pictures at those numbers
  change a little, and a renderer with its own copy of these places must take
  the new ones with it. At 1, 2, 4 and 8 nothing changes.
- **One row at a time (`simulation/spectral`).** `Line` is a transform of one row
  in place.

## scrith v0.2.3 20 dec 2026

Warp Slices 2 and 3, Scrooge-native mated assemblies, voxel refinement and
crease fixes, and compile-checked agent sculpting prompts.

- **Engine alloy materials and mechanical/organic Warp primitives.** Added 7
  engineering alloys, `Volute`/`Impeller` turbomachinery shapes, `PistonBlock`,
  `NewRadialBlock`, and `RotaryBlock`, plus `doc/warp-mechanical-and-organic.md`
  and real Slayer-rendered 288 GTO imagery in `README.md`.
- **Generalized assessment checks (`assess`).** Added `assess/parametric.go`,
  `assess/aircraft.go` (`EvalAircraftMating` plus `pitot-length-cap`,
  `fin-tip-box-clear`, and `canopy-protrusion-ratio`), and `assess/health.go`
  (`EvalAssemblyHealth` deterministic termination/budget invariants replacing
  brittle wall-clock test timeouts).
- **Test documentation schema and JSONL extractor (`doc`, `cmd/testschema`).**
  Added `doc/test-schema.md` (v1), `doc/test-schema-adoption.md`, the
  `ft:no-antitest=<reason>` exemption field, and the zero-dependency stdlib
  `cmd/testschema` validator/JSONL extractor.

## scrith v0.2.3 12 dec 2026

Warp Slices 2 and 3, Scrooge-native mated assemblies, voxel refinement and
crease fixes, and compile-checked agent sculpting prompts.

- **Voxel refinement safety and crease preservation (`scene/voxel`).** Fixed
  the edge-refinement degenerate-triangle crash (`refine.go` now cancels unsafe
  projected splits cleanly across shared edges without breaking watertightness),
  added optional `FieldFinish.CreaseAngle` to preserve sharp ridges under normal
  smoothing, and updated triangle-budget errors to point callers toward mated
  sub-assemblies.
- **Warp sweep fixes and analytic straight tubes (`scene/shape/warp`).** Fixed
  false `ErrMouthInterference` refusals on short oblique sweeps and smooth bends
  via monotonic departure checks, tightened straight `Sweep.Bounds()` to exact
  zero-bloat cylinder bounds with an O(1) straight distance fast path, and added
  `Tube` (`NewTube`) implementing both `Solid` and analytic `shape.Hitter` for
  straight and tapered rods, spokes, barrels, and lamp rings.
- **Warp Slices 2 and 3 (`scene/shape/warp`).** Added `ProfileSweep` with
  tapered `RoundedRect` sections, declarative twist, raked end trims and proven
  Lipschitz scaling, plus proven 1-Lipschitz quadratic `SmoothUnion`,
  `SmoothDifference` and `SmoothIntersection` with blended normals.
- **Coons shells and surface grooves (`scene/shape/warp`).** Added checked
  bilinear `CoonsShell` (`ShellCentered`, `ShellInward`, `ShellOutward`, Coons
  1967 MAC-TR-41) with corner/fold/thickness validation and UV-space `Groove`
  and `SlotArray` cuts for crisp shutlines, cooling gills, and louvers.
- **Mated assemblies, Scrooge LOD, and code-aligned prompts (`scene/shape/warp`,
  `doc/sculpting-prompts.md`).** Added `MateFrame`, hierarchical `Assembly`
  implementing `scrooge.Node` (verified against `scrooge.Frugal`), built-in
  `CheckEnvelope` and `ProbeSeat` verification helpers, and compile-checked
  agent sculpting prompt templates in `doc/sculpting-prompts.md`.
- **Shared non-fatal spatial assessment framework (`assess`, `printcheck`,
  `scene/shape/warp`).** Added `scrith/assess` (`Severity`, `Region`,
  `Measurement`, `Finding`, `PartRef`, `Subject`, `Criterion`, `Report`,
  `Progress`, `Suite` + generated mocks) as the unified reporting and recursive
  refinement contract across Scrith, Manufactory, Rigs, and Slayer.
- **Spatial linting criteria and printcheck bridge (`printcheck`,
  `scene/shape/warp`).** Bridged `printcheck.Report.AssessFindings()` and added
  `Assembly.PartsIn`, `Assembly.Subject`, `Assembly.Assess`,
  `SharpExteriorEdgeCriterion`, `SeamOverlapCriterion`, `EnvelopeCriterion`,
  `SeatOpennessCriterion`, and `FrugalLODCriterion`.

## scrith v0.2.2 11 dec 2026

3D printing, scan exchange and mesh repair geometry foundation for `assets/oakland`.

- **Pre-validation and void-bearing mesh types (`mesh`).** Added guarded,
  immutable `RawSurface` (with lazy BVH `NearestPoint`, `HitRay`,
  `WindingNumber`, `Components` and `BoundaryLoops`), `PointCloud`,
  `VertexColour` (explicit `ColourSpace` and `ColourSemantics`, attached via
  `Mesh.WithColours`) and `SolidShells` (outward exterior shell with strictly
  enclosed void shells).
- **Unsplit multi-paint voxel contouring (`scene/voxel`).** Added
  `Grid.FieldSurfacePainted` returning `PaintedMesh` (`Surface`, `FacePaints`,
  `Palette`) before `dividePaint` so paint transitions keep shared edges
  intact.
- **Read-only manufacturing verification (`printcheck`).** Added `CheckRaw`,
  `CheckSolid` and `CheckMesh` with separated `PrinterEnvelope`,
  `MaterialSpec` and `ProcessSpec` bundles, checking edge manifoldness,
  pinch vertices, BVH self-intersections, shell containment (sealed cavities
  versus open passages, inverted shells, islands), sampled wall thickness,
  evacuation throats, overhangs, bed contact and oriented build envelopes.
- **Explicit opt-in geometry repair (`repair`).** Added `Budget`
  pre-allocation checks, `Weld` (exact and tolerance with linear-light
  confidence-weighted colour blending), `PruneComponents`, `OrientShells`,
  `CapPlanar`, `AddPlinth` (refusing XY self-intersecting loops),
  `WindingRemesh` (with `inferred` face tagging, deviation statistics and
  low-evidence refusals) and `ReconstructPointCloud`.

## scrith v0.2.1 11 dec 2026

Checked Warp geometry and standalone repository branding.

- **Warp Slice 1 (`scene/shape/warp`).** Added piecewise cubic Hermite curves,
  deterministic arc-length tables, double-reflection frames, proven
  1-Lipschitz circular sweeps (`OpenEnds` and `CappedEnds`), hard booleans
  (`Union`, `Difference`, `Intersection`) and `SurfaceField` voxel adaptation
  at 100.0% statement coverage.
- **Documentation and branding.** Added `README.md`, `PACKAGES.md`,
  `CONTRIBUTING.md`, `AGENTS.md`, `doc/warp-authoring.md`,
  `doc/warp-refining-assets.md`, missing `PACKAGE.md` guides and
  Slayer-rendered hero visuals.

## scrith v0.2.0 11 dec 2026

Standalone module split from Slayer.

- **Independent foundation module.** Published `github.com/slayer-engine/scrith`
  holding local-space geometry (`maths`, `mesh`, `scene/shape`, `scene/voxel`),
  optical materials and spectra, physical elements, CPU/Metal simulations,
  the Apple Metal bridge, `cheeptune` music synthesis and shared runtime
  infrastructure pinned cleanly to `tooling v0.2.0`.
