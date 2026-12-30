# Adding detail to something you have

![Two lit desk lamps side by side. The one on the left has slots in its green shade, a pale ring on its arm and a ribbed edge to its foot. The one on the right is the same lamp under a red cone.](media/lamp-twice.jpg)

That's [the lamp](warp-authoring.md) again, an hour later, and next to it the same lamp in
another hat.

Nothing in `warp` is changed once it's made. You take what you have, make another one from it
with a bit more to it, and use that instead. The old one is still there, so you can hold the
two side by side, and go back if you liked it better.

There are three ways to go about it. Cut into it, add something on, or change one part for
another. All the code here is run with the tests, in
[example_detail_test.go](../scene/shape/warp/example_detail_test.go).

## Cut into it

The foot is heavy, and it's smooth. It would be easier to pick up with a ribbed edge. That's
the drill from step 3 of the lesson, thirty-six times over:

```go
for i := range 36 {
	round := maths.Rotation(maths.YAxis, float64(i)*10*maths.Degree)
	file, err := warp.NewTube(warp.TubeSpec{
		Start: round.Out(maths.V(0.078, -0.001, 0)), End: round.Out(maths.V(0.073, 0.015, 0)),
		StartRadius: 0.004, Ends: warp.ClosedEnds, Up: round.Out(maths.ZAxis),
	})
	foot, err = warp.NewDifference(foot, file, "rib")
}
```

![The brass foot from close by, with thirty-six round grooves up its edge, a pale button in its well, and a pale ring where the arm comes out of the neck.](media/lamp-ribs.jpg)

The foot that comes out of one cut goes into the next one. The file leans because the edge of
the foot does, and it sticks out at both ends, so it leaves no film behind.

A skin has a quicker way. You don't need a cutter. You say where the slots go on the map of
it, from nought to one each way, and they follow the skin round its bend:

```go
four, err := warp.SlotArray(warp.SlotArraySpec{
	StartU0: 0.36, StartU1: 0.64, // from left of the top to right of it
	StartV0: first, StartV1: first, StepV: 0.06, Count: 4, // and on toward the far end
	Width: 0.004, Depth: 0.004, Feature: "slot",
})
```

They go into the shade's spec as its `Grooves`, and you make the shade again. The glass is
three millimetres thick, so a slot that's four deep goes through. A shallower one is a groove,
and that's how you'd draw the line round a car's door.

What you have may not be one of `warp`'s. Any shape can be cut once it's wrapped, with
`warp.FromShape(ball, "ball")`. But the cut is only as good as the shape's own `Distance`:
below nought inside, above it outside, and never more than there really is.

## Add something on

A ring would look well where the arm comes out of the foot.

```go
return warp.NewSolidGroup(warp.SolidGroupSpec{Name: "lamp", Parts: []warp.PartSpec{
	{Name: "lamp", Mate: table, Sub: lamp},
	{Name: "ring", Mate: arm.Mate, Solid: collar},
}})
```

The lamp goes into the new group whole, as one part of it, with the ring beside it. The ring
was made along the arm's own line, and it goes by the arm's own mate, so it can't help but sit
on the arm.

Is it the same stuff, or other stuff? If the foot wanted a brass rim, you'd melt it on with
`NewSmoothUnion`, and there would still be one foot. This ring is another metal. A thing is
made of one material, so the ring has to be a part of its own.

## Change one part

```go
for _, part := range lamp.Parts() {
	if part.Path == name {
		part.Solid = other
	}
	parts = append(parts, warp.PartSpec{Name: part.Path, Mate: part.Mate, Solid: part.Solid})
}
```

That's all there is to a red lamp. The cone was made round the same zero as the green shade,
with the hole for the arm in the same place. So it hangs from the same mate, and nothing else
in the lamp has to know.

## What mustn't move

Somebody else may be counting on what you have.

- **Its zero, and which way it faces.** Everything round it was placed from there. When a
  thing stands on something, that's where y is nought.
- **Its mates.** That's where the other parts go on.
- **The names of its parts and of its faces.** Paint goes by the name of a face. A new cut
  gets a name of its own, as `"rib"` did, and the old names stay as they are.
- **How much room it takes,** if it has to fit into something.
  `warp.CheckEnvelope(foot, box)` tells you which side sticks out, and by how many
  millimetres.

[Manufactory](https://github.com/slayer-engine/manufactory) keeps a fingerprint of everything
it makes, in `manufacture/testdata/`. Change a thing, and a test says that it isn't what it
was. The test is right. Look at the old one and the new one together. If the new one is what
you meant, renew the fingerprint in the same commit, and say why. Never renew one to make a
test be quiet.

And change one thing at a time. If you change three and it looks wrong, which one was it?

## Is it any better?

Ask before, ask after, and compare the two.

```go
tight, err := ringed(lamp, 0.005)
before, err := looked(tight)
right, err := ringed(lamp, 0.0062)
after, err := looked(right)
fmt.Println(before.Findings()[0].Message)
fmt.Println(before.Findings()[0].Hint)
fmt.Println("better:", after.Delta(before).Improved())
```

`ringed` puts a ring on the arm, with a hole of that radius in it. The arm's own is six
millimetres, so the first ring is too tight. `looked` is `Assess`, from step 7 of the lesson.

```text
parts "lamp/arm" and "ring" interpenetrate by 1.00 mm (limit 0.10 mm), which is how thick the piece they share is: only a face of each is inside the other
make what goes inside thinner, or the hole wider, by 1.00 mm all round; or move "ring" 15.49 mm towards (-1.00, 0.00, 0.00), which takes it off
better: true
```

It's a millimetre too tight all round, so that's the first thing to put right. You could take the
ring off instead, but look how far that is. From where it sits the shortest way off is out to the
side, past the whole of the arm.

`Improved` is strict. Something that was wrong has to be right now, and nothing may be wrong
that was right before.

## When it says no

| It says | What's wrong | What to do |
|---|---|---|
| `curve needs at least two knots` | There's only one | Say where the line ends |
| `knot has nonfinite vector` | One of its numbers isn't a number | Look for something divided by nought |
| `curve has degenerate tangent` | A tangent is nought, or it's so long on a straight run that the line stops and turns back | Make it about as long as the gap |
| `up is nearly collinear with start tangent` | The line sets off along the `up` you gave | Give another. For a line that starts straight up, `maths.ZAxis` |
| `bend radius pinches sweep wall` | The bend is too tight for a pipe that thick | Use a wider bend or a thinner pipe. The number in the brackets would do |
| `sweep overlaps itself` | Two runs of it are closer than one whole pipe | Move them apart, or make two pipes and join them |
| `curve re-enters end trim zone` | The pipe comes back past its own open end | Keep its middle two and a quarter times its outer radius away from there |
| `open ends require positive inner radius` | It's a rod, with no bore to leave open | `Ends: warp.ClosedEnds` |
| `too short for closed wall` | It's hollow, its ends are closed, and there's no room for the two end walls | Make it longer, or its wall thinner |
| `Coons boundary curves do not meet at corners` | One edge of the skin sets off from where its neighbour isn't | It says which corner, and how far apart |
| `reduce thickness to` | The skin is too thick for its tightest bend | The number that's there would do |
| `endpoints must lie in [0, 1]` | A slot has run off the edge of the skin, often the last one in a row | Take fewer of them, or closer together |
