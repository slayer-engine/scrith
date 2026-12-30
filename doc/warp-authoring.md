# Making something new

![A desk lamp on a dark violet floor: a heavy brass foot with a button and a flex, a bent brass arm, and a shade of green glass that glows with the bulb under it. A warm pool of light lies beside the foot.](media/lamp.jpg)

You're going to make that lamp. It begins as a line in the air and it ends as parts that
fit together, and each step on the way adds one thing to what you know.

The tools are in the package `warp`. What they make are **solids**: shapes that know what's
inside them and what isn't. You describe one and ask for it. `warp` looks over what you
asked for, and then you get either the solid or an error that says what's wrong with it.

Three things before you start:

- Everything is in metres. x is right, y is up, and z comes toward you.
- The lamp's foot is at zero, so it stands on the floor.
- Any of these calls can say no, so after each one comes `if err != nil { return err }`.
  That's left out below, to leave room for the lamp. The whole of it is in
  [example_lamp_test.go](../scene/shape/warp/example_lamp_test.go), and it's run with the
  tests.

## 1. A line

The arm is a bent pipe, and a bent pipe begins as a line. You say where the line goes. Each
place it goes through is called a **knot**, and at each knot you also say which way it's
going by then. That's the knot's **tangent**.

```go
line, err := warp.NewCurve([]warp.Knot{
	{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.50, 0)},        // the foot, going up
	{Point: maths.V(0.09, 0.40, 0), Tangent: maths.V(0.25, 0, 0)},  // the top, going over
	{Point: maths.V(0.18, 0.31, 0), Tangent: maths.V(0, -0.14, 0)}, // the tip, going down
}, maths.ZAxis)
```

![The line as a brass wire: up from the floor, over, and down. There's a red bead at each of the three knots, with a white arrow from each for its tangent.](media/lamp-line.jpg)

A tangent has a length too, and that's the part to get a feeling for. Think of it as speed.
Every gap takes the same time to cross, so a long tangent goes through its knot fast and
swings out wide before it can turn. Here is one quarter turn, made four times. Only the
lengths of the tangents are different.

![Four wires, each between two red beads. The first is almost straight, the second is a round bend, the third goes up, turns a sharp corner and goes along, and the fourth has a loop in it.](media/lamp-bends.jpg)

About as long as the gap between the knots gives you a round bend: that's the second one.
Four times too short, and the line runs nearly straight and does its turning in a hurry at
the ends. Three times too long, and the bend is pulled out to a corner. By six times, it has
tied itself in a loop. (The top of our arm has a gap of 41 centimetres on one side of it and
13 on the other, and one tangent for both, so its 25 is something in between.)

`NewCurve` lets you have all four of those. A line has no thickness, and can go where it
likes. It's the pipe that will mind.

The last thing you give is which way is **up**. It's carried along the line from the start,
without twisting, so that whatever goes on the line later knows which way round it is. Any
direction will do that isn't along the line where it starts. This one starts straight up, so
it can't have `maths.YAxis`:

```text
warp: invalid initial up direction: up is nearly collinear with start tangent
```

## 2. A pipe

Push a circle along a line and you have a **sweep**.

```go
pipe, err := warp.NewSweep(warp.SweepSpec{
	Curve: line, OuterRadius: 0.006, InnerRadius: 0.0045, Ends: warp.OpenEnds,
})
```

![The arm as a brass pipe, lying on the floor like a walking stick, with both of its open ends toward you.](media/lamp-pipe.jpg)

That's a pipe twelve millimetres across. It's hollow, because the flex, the cable that
brings the electricity, has to run up the middle of it.

A pipe can't go round a bend that's tighter than the pipe is thick. Ask for this arm ten
centimetres across, and you're told:

```text
warp: bend radius pinches sweep wall: kappa*R = 1.2240 reaches limit 0.95 (increase bend radius above 0.05263m or reduce outer radius)
```

`kappa*R` is the pipe's radius over the bend's. At 1 the inside of the bend would have no
length at all, and you're stopped a little before that. The number in the brackets is the
bend that would do. You can also ask beforehand: the tightest bend in a line has a radius of
`1/line.MaxCurvature()`, and here it's 4.1 centimetres.

A pipe can't run into itself either. That loop, as a pipe, gets this:

```text
warp: sweep overlaps itself: non-adjacent curve spans within 0.012 m
```

The two runs came closer than one whole pipe, 0.012 metres. Move them apart, or make two
pipes and join them.

And a rod isn't a pipe. Leave out `InnerRadius` and you get a solid rod, and then its ends
have to be `warp.ClosedEnds`.

## 3. A hole

The flex has to get into the arm somewhere, and near the foot is a good place. You make the
shape of the hole, and then you take it away from the pipe.

```go
place, err := line.AtLength(0.065) // six and a half centimetres up the arm
drill, err := warp.NewTube(warp.TubeSpec{
	Start: place.Origin, End: place.Origin.Add(maths.V(-0.02, 0, 0)),
	StartRadius: 0.003, Ends: warp.ClosedEnds, Up: maths.YAxis,
})
arm, err := warp.NewDifference(pipe, drill, "flex-hole")
```

![The foot of the arm, close: the open end of the pipe, and a little way up it a clean round hole in the side.](media/lamp-hole.jpg)

`AtLength` goes along the line as a tape measure would, and gives you the place there. A
**tube** is a pipe or a rod that goes straight from one place to another, and it makes a
good drill. This one starts in the middle of the pipe, so it goes out through the back and
leaves the front alone.

It's longer than it needs to be, and that's on purpose. A drill that stops exactly level
with a surface leaves a film over the hole, of no thickness at all, and `Distance` still
counts that as a surface. Let your drills stick out.

`"flex-hole"` is a name for the new faces. Every face of a solid has a name: the outside of
this pipe is `outer`, and its bore is `inner`. That's how you can tell later which one has
been hit, and give the inside of a hole a colour of its own.

What goes wrong here goes wrong quietly. If the drill misses the pipe, nothing is taken away
and nobody says a word. So ask. `Distance` is how far a point is from the surface, and it's
below nought when the point is inside.

```go
wall := place.Origin.Add(maths.V(-0.00525, 0, 0)) // the middle of the wall, at the back
fmt.Println("brass there before:", pipe.Distance(wall) < 0)
fmt.Println("brass there now:", arm.Distance(wall) < 0)
```

```text
brass there before: true
brass there now: false
```

## 4. A skin

The shade isn't a pipe. It's something thin and curved, and for that you draw its four edges
and stretch a skin between them.

```go
south, err := arch(0.12)
north, err := arch(-0.12)
west, err := side(-0.065, -0.04)
east, err := side(0.065, 0.04)
shade, err := warp.NewCoonsShell(warp.CoonsShellSpec{
	South: south, North: north, West: west, East: east,
	Thickness: 0.003, Direction: warp.ShellInward,
})
```

`arch` and `side` are step 1 again, each in a function: `arch` is a line over the top at one
end of the shade, and `side` is a line along one of its long edges, bowed out a little.

![The green shade lying on the floor like half a barrel. Brass wires show the two arched ends, and red ones the two long sides.](media/lamp-shade.jpg)

Read it like a map, looking at it from outside: north at the top, west on the left. South
and north run from west to east, and west and east run from south to north. That's how it
knows which side is out. If you draw the map back to front, the inside is out, and nobody
will tell you. So ask what's on top:

```go
fmt.Println("on top of the shade:", shade.Surface(maths.V(0, 0.01, 0)).Feature)
```

```text
on top of the shade: outer
```

`ShellInward` says that the lines you drew are the outside, and that the three millimetres
of glass go inward from there.

The corners have to meet, to a tenth of a millimetre. If the west side sets off half a
centimetre from where the south end did, you're told which corner it is, and how far apart
they are:

```text
warp: Coons boundary curves do not meet at corners at SW (0,0): gap 5.000 mm exceeds 0.100 mm
```

It's called a Coons shell after Steven Coons, who worked out in the sixties how to fill in
four curves.

## 5. Two things melted into one

The foot is a plate with a neck standing on it. A tube will do for each of them, since a tube
can be wider at one end than at the other.

```go
plate, err := warp.NewTube(warp.TubeSpec{
	Start: maths.V(0, 0, 0), End: maths.V(0, 0.014, 0),
	StartRadius: 0.075, EndRadius: 0.070, Ends: warp.ClosedEnds, Up: maths.ZAxis,
})
neck, err := warp.NewTube(warp.TubeSpec{
	Start: maths.V(0, 0.008, 0), End: maths.V(0, 0.060, 0),
	StartRadius: 0.026, EndRadius: 0.011, Ends: warp.ClosedEnds, Up: maths.ZAxis,
})
melted, err := warp.NewSmoothUnion(plate, neck, 0.04)
```

![Two brass feet side by side. On the left the neck stands on the plate with a hard corner between them, and on the right it flows out into the plate like a trumpet.](media/lamp-foot.jpg)

`NewUnion` would have stood one on the other, and that's the foot on the left. The one on the
right is melted. The 0.04 is how far from the join the melting begins: four centimetres out
across the plate, and four up the neck. The corner fills in by about a quarter of that.

Nobody stops you from asking for too much. Once it reaches past the end of the smaller part,
that swells up as well:

```text
melted by 0.04, the foot is 60 mm tall
melted by 0.08, the foot is 64 mm tall
melted by 0.12, the foot is 71 mm tall
```

`NewSmoothDifference` is the same idea for a hole: it takes something away, and rounds the
edge that it leaves.

## 6. One thing in another

There's a button to switch it on, and it sits in a well in the top of the foot. The foot
slopes there now, so first find out where its surface is.

```go
top := maths.V(0, 0.1, 0.052) // in the air, over the front of the foot
for range 40 {
	top.Y -= stand.Distance(top) // down, by as far as there's nothing in the way
}
well, err := warp.NewMateFrame("well", top, stand.Surface(top).Normal, maths.ZAxis, 0)
```

`Distance` never says that there's more room than there is, so you can always go that far and
not hit anything. Go that far forty times over and you've come to rest on the foot.

`well` is a **mate**: a place on one part where another one goes. It's a point, the way that
faces out of it, and which way is up. What goes there is made round its own zero, with its
own z pointing out, and then it can go anywhere.

```go
stand, err = bored(stand, well.ToWorld(maths.V(0, 0, -0.008)), well.ToWorld(maths.V(0, 0, 0.02)), 0.0093, "well")
button, err := warp.NewTube(warp.TubeSpec{
	Start: maths.V(0, 0, -0.006), End: maths.V(0, 0, 0.004),
	StartRadius: 0.009, EndRadius: 0.008, Ends: warp.ClosedEnds, Up: maths.YAxis,
})
```

`bored` is step 3 in a function. The well and the button both get their place from the one
mate, so they can't miss each other, and if you move it they move together.

`ProbeSeat` feels round a hole the way you would with a finger. Is it open? Is there a wall
beside it, all the way down? Is anything sticking up in front? Give it the mate, how far from
the middle to feel for the wall, and how deep the hole should be.

```go
seat := warp.ProbeSeat(stand, well, 0.012, 0.008)
fmt.Println("room for the button:", seat.OK())
```

```text
room for the button: true
```

## 7. All of it together

There's a socket in the foot for the arm to stand in, and a hole in the top of the shade for
the other end of it, both made as the well was. Now the parts go in a group, each with a
name, the mate it goes by, and the solid itself.

```go
lamp, err := warp.NewSolidGroup(warp.SolidGroupSpec{Name: "lamp", Parts: []warp.PartSpec{
	{Name: "foot", Mate: table, Solid: stand},
	{Name: "arm", Mate: socket, Solid: arm},
	{Name: "shade", Mate: tip, Solid: shade},
	{Name: "button", Mate: well, Solid: button},
	{Name: "flex", Mate: table, Solid: cable},
}})
```

![The lamp pulled apart: the foot with a socket in its neck and a well in front, the button over the well, the arm over the socket, the shade under the end of the arm with a hole in its top, and the flex to one side.](media/lamp-parts.jpg)

Does any of it run into any other part of it? Ask:

```go
overlap, err := warp.SeamOverlapCriterion(0.0001, assess.SeverityViolation)
suite, err := assess.NewSuite("does it fit", overlap)
report, err := lamp.Assess(context.Background(), suite)
for _, found := range report.Findings() {
	fmt.Println(found.Message)
	fmt.Println(found.Hint)
}
```

If you'd forgotten the socket, this is what you'd hear:

```text
parts "foot" and "arm" interpenetrate by 38.01 mm (limit 0.10 mm), which is how far one must move to be clear: "arm" has all 1.50 mm of its thickness inside "foot"
move "arm" 38.01 mm towards (0.93, 0.28, 0.26), trim with Difference or SmoothDifference, or fuse with SmoothUnion
```

The arm is a pipe, and a millimetre and a half is the whole of its wall, so it's buried in solid
brass. The second line says how to be rid of that. You could move the arm about four
centimetres, out through the side of the neck. Or you could cut the brass away to let it in,
with `Difference`, and that's what the socket is.

The limit is two things: how much too tight a fit may be, and how far from clear a buried part
may be, however thin it is. Something very thin can still slip past. When it finds something,
believe it. When it finds nothing, ask `ProbeSeat` about the holes that matter.

## 8. Into a picture

Scrith draws nothing, and this is where [Slayer](https://github.com/slayer-engine/slayer)
comes in. Each part becomes a thing: a shape, something to be made of, and a place to be.

```go
world := thing.NewWorld()
for _, part := range lamp.Parts() {
	placed := thing.Thing{
		Shape: part.Solid, Material: looks[part.Path], Motion: thing.Still(part.Space),
	}
	if err := drawable.Check(&placed); err != nil {
		return nil, err // the graphics card can't draw this one, and it says why
	}
	world.Add(placed)
}
```

`looks` is a map from a part's name to what it's made of, which is
[another page](../scene/thing/PACKAGE.md). The glass lets some of the light through, by its
`Sheet`, and that's why it glows. Put a bulb under it, and that's the picture at the top.

## After the lamp

- [Adding detail to something you have](warp-refining-assets.md): cut into it, add on to it,
  or change one part and leave the rest alone.
- [Machines, and things that grew](warp-mechanical-and-organic.md): which piece of `warp`
  suits what you're making.
- [Drawing it on the graphics card](warp-on-gpu.md): what the card can draw, and what it
  can't.
- [Asking for a sculpture](sculpting-prompts.md), if an agent is going to do it.
- [`warp`'s own page](../scene/shape/warp/PACKAGE.md), for finding your way in the code.
