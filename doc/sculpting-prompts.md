# Agent Sculpting Prompts for Scrith

![BNR32 rear-quarter assembly study authored with Scrith Warp Coons shells, UV shutline grooves, hollow tube tail-lamp sockets, profile-sweep spoiler, and concave 5-spoke forged wheel, rendered via ordinary slayer draw.](media/r32-rear-quarter.jpg)

_Hero proof rendered via ordinary `slayer draw` from pure Manufactory YAML
(`manufactory/doc/examples/bnr32-rear-quarter.yaml`): blistered Coons rear
fender with 2.5 mm UV shutlines, rolled wheel arch, handed concave 5-spoke
wheel, hollow Warp tail-lamp stack, and wrap-around pedestal spoiler._

Scrith is an **agent-first** geometry engine: its constructors, refusal errors,
built-in verification helpers, and Scrooge level-of-detail hierarchy are
co-designed with the prompts that drive them. Every `warp.*` symbol referenced
in this document is compile-checked against package `scene/shape/warp` by
`TestSculptingPromptsMatchExportedWarpSymbols` so prompts and code stay in lockstep.

## Core Principle: Assemblies + Scrooge Instead of Monolithic Grids

Do not cram an entire multi-metre vehicle or machine plus millimetre-scale
hardware (panel shutlines, cooling gills, tail-lamp sockets, tapered wheel
spokes, brake rotors) into a single fine voxel lattice. Monolithic fine grids
trip the `1 << 20` triangle guardrail (`fitted voxel surface exceeds ...`) and
smear sharp creases across lattice cells.

Instead, decompose by **mate points**:

- **Model:** a top-level host object (e.g., vehicle chassis and primary body shell).
- **Assembly:** any multi-component sub-unit that mates onto a host object via
  explicit `warp.MateFrame` attachment frames (wheel+brake, tail-lamp socket
  stack, headlamp housing, pedestal spoiler, louvered quarter panel, exhaust).
- **Scrooge LOD (`scrith/maths/strategies/scrooge`):** wrap assemblies in
  `warp.NewAssembly`, which implements `scrooge.Node`. Distant camera footprints
  pay only for the coarse `Aggregate()`, while hero close-ups expand lazily
  into full sub-assembly detail.

## Capability-to-Prompt Matrix

| Sculpting requirement | Live Scrith constructor / helper | Built-in check / refusal |
|---|---|---|
| Curved pipes, hollow ducts, smooth rails | `warp.NewCurve`, `warp.NewSweep` | `warp.ErrCurvaturePinch`, `warp.ErrSelfOverlap`, `warp.ErrMouthInterference` |
| Straight/tapered rods, wheel barrels, 5-spokes, lamp rings, exhaust tips | `warp.NewTube` (analytic `shape.Hitter`, zero axial bounds bloat) | `warp.CheckEnvelope` catches proud spokes/hardware in mm |
| Wing blades, mirror pods, raked finishers, tapered rounded profiles | `warp.NewProfileSweep`, `warp.RoundedRect` | `warp.ErrInvalidProfile`, `warp.ErrInvalidRake` |
| Smooth fender blisters, intake fillets, organic blends | `warp.NewSmoothUnion`, `warp.NewSmoothDifference`, `warp.NewSmoothIntersection` | Proven 1-Lipschitz; conservative expanded bounds |
| Crowned exterior panels, flying buttresses, wrap-around lamps | `warp.NewCoonsShell`, `warp.ShellInward`, `warp.ShellOutward`, `warp.ShellCentered` | `warp.ErrCornerMismatch`, `warp.ErrPatchFold`, `warp.ErrInvalidShell` |
| Crisp 2.5 mm shutlines, angled quarter cooling gills, engine deck louvers | `warp.Groove`, `warp.SlotArray` (on `warp.CoonsShellSpec`) | `warp.ErrInvalidGroove`; evaluated in patch UV with zero voxel stair-stepping |
| Explicit local fascia/axle attachment frames | `warp.NewMateFrame`, `warp.IdentityMate` | `warp.ErrInvalidMate` |
| Hierarchical mated sub-assemblies with Scrooge LOD | `warp.NewAssembly`, `warp.AssemblySpec`, `warp.PartSpec` | `scrooge.Frugal` contract at near and far footprints |
| Automated socket/bore/protrusion verification | `warp.ProbeSeat`, `warp.CheckEnvelope` | `warp.ErrEnvelopeExceeded`, `warp.SeatReport.OK` |
| Non-fatal spatial linting & recursive refinement | `warp.SharpExteriorEdgeCriterion`, `warp.SeamOverlapCriterion`, `warp.EnvelopeCriterion`, `warp.SeatOpennessCriterion`, `warp.FrugalLODCriterion`, `Assembly.PartsIn`, `Assembly.Assess` | Shared `scrith/assess.Report` + `Report.Delta` proving improvement |
| Crisp creases on contoured scalar fields | `voxel.FieldFinish` (`CreaseAngle` > 0) | Safe refinement cancels degenerate splits automatically |

## Non-Fatal Spatial Linting & Recursive Refinement (`scrith/assess`)

Constructors fail fast only on mathematical invalidity (NaNs, zero tangents,
patch folds). Craft and manufacturing defects — razor-sharp 0 mm edges on
exterior coachwork, unintended seam overlap, protruding wheel spokes, or
oversized monolithic parts — are audited non-fatally through `scrith/assess`:

1. Build a family `assess.Suite` (`manufactory/assess.VehicleCoachworkSuite`,
   `TurbomachinerySuite`, `RigSuite`, or `MechanicalSuite`), all returning the
   same `scrith/assess.Report` and `scrith/assess.Finding` types.
2. Run `report, err := assembly.Assess(ctx, suite)`. For each finding, slice
   the implicated parts via `assembly.PartsIn(f.Region.Area)` (and render a
   close-up centred on `f.Region.Focus` when inspecting visuals).
3. Follow each finding's self-describing `Hint` (for example, wrapping sharp
   joined sheets into `warp.NewSmoothUnion` or splitting an oversized monolith
   into mated sub-assemblies for Scrooge LOD), re-run `suite.AssessPass`, and
   verify `report.Delta(prev).Improved()`.

---

## Prompt Template 1: Multi-Pass Assembly-First Vehicle / Machine Study

Use this template when directing an agent to sculpt a complex multi-part object
(car, aircraft, industrial assembly) from reference photographs:

```markdown
Build a stock <SUBJECT> study in a new working directory from the reference
photographs in <REF_DIR>. Keep trim strictly stock to the photographs; list any
deliberate deviation up front.

1. Reference inventory and shared datum:
   - Inspect EVERY supplied reference photograph before writing a single
     coordinate. Log an explicit view-by-view inventory (lamp layout, lens
     colours, pillar/arch creases, spoiler mounts, wheel spoke profile).
   - Place the primary reference midpoint (e.g., midpoint of axles) at Z = 0,
     ground at Y = 0, forward along -Z, symmetric across X = 0.
   - Define every major attachment point once as a checked `warp.NewMateFrame`
     (front/rear axle hubs, lamp pockets, spoiler pedestals, gill/louver panels,
     exhaust ports) driven from one chassis/dimension struct.

2. Decompose into mated assemblies (treat limits as architecture signals):
   - Hitting the voxel triangle cap or `manufactory.part-oversized` advisory is
     a signal to split into smaller mated sub-assemblies (`warp.NewAssembly` +
     `warp.MateFrame`) so Scrooge LOD budgets each detail area independently —
     never coarsen resolution until detail vanishes.
   - Real stamped vehicles and machined parts rarely have 0 mm razor edges; even
     boxy silhouettes use 3–8 mm bend radii. Blend adjacent exterior panels with
     `warp.NewSmoothUnion` / `warp.NewSmoothDifference` or wrap them as one
     crowned `warp.NewCoonsShell` instead of abutting flat sharp-edged sheets.
   - Author panel shutlines and cooling slots analytically in UV with
     `warp.Groove` and `warp.SlotArray` on `warp.CoonsShellSpec`.
   - Author turned barrels, lamp sleeves, and exhaust tips with `warp.NewTube`
     (analytic first-hit, zero axial bounds bloat).
   - Author tapered flat-faced wheel spokes, wings, raked finishers, and mirror
     pods with `warp.NewProfileSweep` and `warp.RoundedRect`.

3. Mandatory spatial lint & visual refinement loop (save every pass immutably):
   - Run the family `assess.Suite` (`warp.SharpExteriorEdgeCriterion`,
     `warp.SeamOverlapCriterion`, `warp.EnvelopeCriterion`,
     `warp.SeatOpennessCriterion`, `warp.FrugalLODCriterion`). Inspect every
     finding with `Assembly.PartsIn(f.Region.Area)`, refine, and confirm
     `report.Delta(prev).Improved()` before moving on.
   - Pass 1 (Naked clay + glossy reflection strip): render 6 fixed orthographic
     and 3/4 views plus 1 close-up in matte clay AND dark gloss under an
     overhead softbox reflection strip BEFORE adding lamps, trim, or badges.
   - Pass 2 (Single sub-assembly proof): build ONE rear lamp (or critical detail
     assembly) first. Verify with `warp.ProbeSeat` and `warp.CheckEnvelope` plus
     a grazing close-up render before mirroring. Keep lenses non-emissive or
     softly lit so specular depth reads clearly.
   - Pass 3 (Mated finish + coupling test): stage all mated assemblies in finish
     materials, confirm zero spatial-lint blockers, and run an independent
     multi-axis parameter perturbation test asserting mated frames track cleanly.
```

---

## Prompt Template 2: Isolated Component Sub-Assembly (Lamp, Wheel, Spoiler, Gill Panel)

Use this template when building or refining a reusable assembly that mates onto
a larger host object:

```markdown
Author <ASSEMBLY_NAME> in its own local frame centered on its mounting datum
(`Z` = outward mounting normal, `Y` = local up, `Z = 0` = host seating plane):

1. Build every turned sleeve, tapered spoke, or hollow socket with `warp.NewTube`,
   every profiled blade or raked finisher with `warp.NewProfileSweep`, and every
   double-curved outer cover or louvered panel with `warp.NewCoonsShell` and
   `warp.SlotArray`.
2. Wrap the component hierarchy in `warp.NewAssembly` with accurate `Albedo`,
   `Emission`, and `Grain` metadata on each `warp.PartSpec`.
3. Prove fit before mating:
   - `warp.CheckEnvelope` against the host pocket or tire-sidewall bounding box.
   - `warp.ProbeSeat` confirming real bore openness, wall engagement, seating
     depth, and zero proud faces past `z = +clearance`.
   - `scrooge.Frugal` passing at close-up (1 mm), medium (2 cm), and distant
     (50 cm) footprints.
4. Render straight-on and grazing 3/4 close-ups under an overhead reflection
   strip before mating into the host vehicle or scene.
```
