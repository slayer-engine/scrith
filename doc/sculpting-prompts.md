# Asking for a sculpture

![A grey Nissan Skyline R32, seen from behind and to one side, on a pale floor. It has two pairs of round red lamps with an orange one between them, a spoiler standing on two feet, spoked wheels, blue glass and one bright exhaust pipe.](media/r32-rear-quarter.jpg)

An agent made that, from photographs, out of [`warp`](../scene/shape/warp/PACKAGE.md). It had
one of these two prompts to go by.

It doesn't help to tell an agent to be careful. It helps to tell it what to do first, what to
make things out of, and how it will know when it's done. There's a prompt here for a whole thing
with a lot of parts, and one for a single part. Copy it, fill in the words in the angle brackets,
and send it.

[A test](../scene/shape/warp/prompt_sync_test.go) looks up every `warp` name on this page in the
code, so none of them has gone out of date.

## A whole thing: a car, an aeroplane, a machine

```markdown
Build <THING> in a new folder, from the photographs in <FOLDER>. Make it as it is in them. If you
change anything or leave it out, say so at the start.

1. Look before you measure.
   - Open every photograph first. For each, write down what it shows that the others don't: where
     the lamps are and what colour, where the creases run, how the wheels and spoiler are made.
   - Decide where zero is. The ground is y = 0, forward is negative z, and the middle is x = 0.
     For a car, z = 0 is half way between the axles.
   - Wherever one thing goes on another, make a `warp.NewMateFrame`: hubs, lamps, panels, spoiler,
     exhausts. Work them all out from one set of dimensions.

2. Make it of parts.
   - What a mechanic would call a part is a part, on its own mate. A wheel with its brake is a
     `warp.NewSolidGroup`, and so is a lamp with its socket.
   - If one is too big or has too much surface (`manufactory.part-oversized`), split it. Never
     make it coarser until the detail is gone.
   - Nothing that was pressed or cast has a sharp edge. Even a boxy car has corners of 3 to 8 mm.
     Melt panels together with `warp.NewSmoothUnion`, or make them one skin with
     `warp.NewCoonsShell`. Don't stand flat sheets edge to edge.
   - Cut the gaps round doors and the slots of vents into the skin, with `warp.Groove` and
     `warp.SlotArray` in the `warp.CoonsShellSpec`.
   - What was turned on a lathe is a `warp.NewTube`. What has flat faces and gets thinner, like a
     spoke, a wing or a mirror, is a `warp.NewProfileSweep` of a `warp.RoundedRect`.

3. Look, ask, mend, and look again. Keep every pass, and never draw over the one before.
   - After each change, assess it with `warp.SharpExteriorEdgeCriterion`,
     `warp.SeamOverlapCriterion`, `warp.EnvelopeCriterion`, `warp.SeatOpennessCriterion` and
     `warp.FrugalLODCriterion`. For each finding, look at `group.PartsIn(finding.Region.Area)`
     and mend what's there. Go on when `report.Delta(before).Improved()` is true.
   - Pass 1 is the bare shape, with no lamps or trim. Draw six fixed views and a close one in
     matte clay, and again in dark gloss under one long strip of light.
   - Pass 2 is one lamp, or whatever is hardest, before you make its twin. Check it with
     `warp.ProbeSeat` and `warp.CheckEnvelope`. Draw it close, lit from low down, and switched
     off or nearly.
   - Pass 3 is all of it in its real colours, with no violations left. Then change several
     dimensions at once and make it again. What's fixed together has to have moved together.
```

## One part: a lamp, a wheel, a spoiler

```markdown
Make <PART> on its own, to go on <WHAT IT GOES ON>. Zero is the middle of where it's fixed, z
points out, y is up, and z = 0 is the face it sits against.

1. Sleeves, sockets and round spokes are a `warp.NewTube`. Blades and trim are a
   `warp.NewProfileSweep`. A curved cover, or a panel with slots, is a `warp.NewCoonsShell` with a
   `warp.SlotArray`.
2. Put them in a `warp.NewSolidGroup`. Give each `warp.PartSpec` its true `Albedo`, `Emission` and
   `Grain`: the colour it gives back, the light it gives off, how big its smallest detail is.
3. Prove that it fits.
   - `warp.CheckEnvelope` against the hole it goes in. For a wheel, that's the inside of the tyre.
   - `warp.ProbeSeat` for every hole. It's open, it has a wall, it's deep enough, and nothing
     sticks up in front of it.
   - `scrooge.Frugal` close by (1 mm), further off (2 cm) and far away (50 cm).
4. Draw it from straight in front, and from low down on one side, under one long strip of light.
   Then put it on.
```

## Why they say what they say

**Parts,** because one fine grid can't hold a car and the gap round its door. The car is four and a
half metres long, and the gap is two and a half millimetres. A part of its own gets as much detail
as it needs, and from far away it costs next to nothing. All that's left of it there is its
`Albedo`, its `Emission` and its size.

**Mates,** because a number that's written down twice will be changed once.

**Dark and shiny, under a strip of light,** because clay shows you the shape, and a reflection shows
you the dents.

**One thing at a time, and keep every pass,** because "better" only means something if you can put
the two side by side.

[Machines, and things that grew](warp-mechanical-and-organic.md) says which piece of `warp` is good
for what. An agent that has never used it should make [the lamp](warp-authoring.md) first. And
[Manufactory](https://github.com/slayer-engine/manufactory) has suites of these checks ready made,
with the limits already in them: `VehicleCoachworkSuite`, `TurbomachinerySuite`, `RigSuite` and
`MechanicalSuite`.
