# trace/extant

rg search terms: extant, Kind, Ray3D, Voxel, Sextants, Stacking, StackPush,
StackReplace, trace mode, world vs view

**What it is.** Small shared vocabulary of trace representation kinds
(`Ray3D`, `Voxel`, `Sextants`) distinguishing world-drawing modes from view
modes, plus `Stacking` (`StackPush`, `StackReplace`) for trace layer
composition.

**Where it sits.** Imported by `slayer/trace` and `slayer/gpu` dispatch and
region code. Imports nothing else in `scrith` or the standard library.

**Start reading at.** `kind.go` for `Kind`; `stack.go` for `Stacking`.
