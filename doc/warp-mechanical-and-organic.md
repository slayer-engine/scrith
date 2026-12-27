# Warp for mechanical and organic forms

![Ferrari 288 GTO front-quarter assembly study rendered with ordinary slayer draw.](media/288gto-front-quarter.png)

_288 GTO mated Warp assembly: organic sculpted bodywork, deep NACA side ducts,
louvered engine deck, five-spoke star wheels, and clearcoat reflections._

This guide documents the **mechanical and organic shaping primitives** in
`github.com/slayer-engine/scrith/scene/shape/warp`, alongside the existing
[Warp authoring](warp-authoring.md), [refining extant assets](warp-refining-assets.md),
and [package reference](../scene/shape/warp/PACKAGE.md).

## Core contract

Every Warp primitive satisfies `Solid` and `shape.Shape`:

- **Local metres, right-handed Y-up** matching `scrith/maths`.
- **Proven `<= 1-Lipschitz` signed distance (`Distance`)** so sphere tracing and
  `voxel.SurfaceField` contouring converge reliably without overstepping.
- **Exact outward normals** via both `Normal(p)` and unperturbed
  `GeometricNormal(p)`.
- **Mated frames (`MateFrame` / `SolidGroup`)** so sub-parts attach to named
  anchors instead of hand-tuned offsets.

## Sculpting organic bodywork and ducts

The **288 GTO** study ([studio scene](media/assets/288gto-studio.yaml)) shows
how a handful of checked primitives compose into complex organic automotive
surfaces:

- **`CoonsShell`** — smooth four-edge surface patches for fenders, flying
  buttresses, hoods, and doors.
- **`Groove` and `SlotArray`** — crisp UV-aligned shutlines, cooling gills, and
  engine-deck louvers carved consistently across curved shells.
- **`SmoothUnion` / `SmoothDifference`** — rolled wheel arches, blended air
  intakes, and NACA side ducts with controlled fillet radii.
- **`ProfileSweep` with `RoundedRect`** — spoilers, window frames, trim
  finishers, and contoured ducts transported via rotation-minimizing frames
  (`Curve.AtParameter` / `Curve.AtLength`).
- **`Tube`** — hollow tail-lamp sockets, concave wheel barrels, and quad
  exhaust tips.

![Ferrari 288 GTO rear-quarter detail.](media/288gto-rear-quarter-detail.png)

_Close-up of the flying buttresses, engine-deck louvers, triple fender cooling
gills, hollow tail-lamp sockets, and quad exhaust tips._

## Rotating machinery and turbocharging

Added in `scene/shape/warp/volute.go` and `scene/shape/warp/impeller.go`:

### `Volute` (`NewVolute(VoluteSpec)`)
Declares a checked spiral scroll (snail) housing centered on the local Z axis.
The cross-section expands linearly from `TongueRadius` to `InletRadius` over
`SweepAngle` (default `1.85*pi` rad), with an optional straight tangential
`ExitLength` discharge stub.

- Use `Curve()` to sample the exact spiral centerline for mounting flanges or
  sweeping matching proxy meshes.
- `Segments` controls cubic Hermite knot density (default `12`, range `[4, 64]`).

### `Impeller` (`NewImpeller(ImpellerSpec)`)
Declares a periodic backswept centrifugal compressor or turbine wheel:
tapered hub cone (`HubRadius` → `TipRadius`), `AxialWidth`, `BladeCount`,
`BladeThickness`, and quadratic radial `SweepAngle` (positive for forward/
backswept compressor wheels, negative for counter-swept turbine wheels).

## General N-crank piston blocks

Added in `scene/shape/warp/piston_block.go`:

### `PistonBlock` (`NewPistonBlock(PistonBlockSpec)`)
Generalizes block architecture over arbitrary crank positions (`CrankSpec`) and
cylinder banks (`BankSpec`) sharing `BoreM`, `StrokeM`, `RodLengthM`,
`DeckHeightM`, `CylinderPitchM`, and `WallThicknessM`.

Built-in configuration helpers:

- **`NewPolygonOpposedBlock(sides, perBank, ...)`** — N-crank opposed-piston
  polygons: 3-crank Napier Deltic triangle, 7-crank heptagonal, or arbitrary N.
- **`NewBoxerWBlock(perBank, upperSepDeg, lowerSepDeg, ...)`** — horizontally
  opposed twin-W architectures (e.g. 24-cylinder boxer-W with adjustable
  intra-bank separation angles).
- **`NewRadialBlock(rows, perRow, ...)`** — single- and multi-row staggered
  radial stars (e.g. 9-cyl single row, 28-cyl 4-row staggered).

`Frames()` emits named attachment frames for every cylinder deck and crank
axis, ready for downstream piston, rod, cam, head, and manifold solvers.

## N-rotor Wankel rotary blocks

Added in `scene/shape/warp/rotary_block.go`:

### `RotaryBlock` (`NewRotaryBlock(RotaryBlockSpec)`)
Stacks any `RotorCount` of epitrochoid chambers (`GeneratingRadM`,
`EccentricityM`, `ChamberWidthM`) separated by cast side irons
(`IronThicknessM`) and perimeter walls (`WallThicknessM`). Works cleanly for
single-rotor, twin-rotor, 4-rotor, 6-rotor, or 12-rotor stacks without special
cases.

## Interactive preview in Ferruccio

All four new primitives are exercised live in
[ferruccio-clay](https://github.com/slayer-engine/ferruccio/blob/clay/viewport-prototype/clay/README.md):

- **V12 Engine mode** — live cranktrain animation, equal-length hot-V headers,
  twin turbo and crank-driven procharger snails, and spinning bladed impellers.
- **Generator mode** — interactive preset switcher (`inline-4`, `ford-302-v8`,
  `vr6`, `v5-motogp`, `boxer-6`, `boxer-w24`, `x16`, `h16`, `radial-9`,
  `radial-28`, `deltic-3`, `polygon-7`, `wankel-rotary`) with live bore, stroke,
  bank/separation angle, rotor count, and auto-generated internals.
- **SDF Clay mode** — smooth-min/max CSG subtraction (`+ Solid` / `− Void`),
  5-tap AO, and 16-tap soft directional shadowing.
