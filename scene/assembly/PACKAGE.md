# scene/assembly

rg search terms: mount, joint, mate, fit, pin, bore, mechanism, linkage,
crank, connecting rod, piston, radial engine, planetary gear, cam, pulse,
spin, tolerance, clearance, FitReport, Rigid

**What it is.** How parts hang together and move. A `Mount` is a place on a
part and which way it faces. A `Mate` says that two mounts meet. An `Assembly`
is parts hung on mounts, and may be a part of another.

A joint says how one mount moves on another, at a time: `Spin` turns,
`SliderCrank` and `RadialLinkage` are a crank with its rods and pistons, and
`Pulse` goes out and comes back. `FixedRingPlanetary` gives a planetary stage's
ratios. All run from a `Drive`, which is a clock.

`CheckReference` measures every mate: whether the pin is in its bore, how much
room it has, and how deep it goes. `FitReport` holds what was measured beside
its limit, good or not.

**What it isn't.** It makes no geometry and draws nothing. A named group of
solids that is drawn as one is `SolidGroup`, in
[scene/shape/warp](../shape/warp/PACKAGE.md).

**Where it sits.** Used by `manufactory`. Leans only on `maths`.

**Start reading at.** `assembly.go`; `fit.go`; `drive.go` for the joints.
