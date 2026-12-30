# Machines, and things that grew

![A red Ferrari 288 GTO from the front and one side: its pop-up lamps are shut, and it has louvres in the bonnet, a long duct sunk into its side, and wheels with five spokes.](media/288gto-front-quarter.png)

Ask how it was made, and reach for the piece that does the same.

A machine was turned, bent, pressed, cast, drilled and bolted together. There's a piece of
[`warp`](../scene/shape/warp/PACKAGE.md) for each of those. A thing that grew was never put
together at all, and that takes other pieces, or the same ones used another way.

If you haven't made anything with `warp` yet, make [the lamp](warp-authoring.md) first.

## Machines

| How it was made | Reach for | For example |
|---|---|---|
| Turned on a lathe | `NewTube`. It's straight and round. It can be hollow, and thinner at one end. | A rim, a lamp's socket, the tip of an exhaust |
| Pipe or rod, bent | `NewSweep`, along a `NewCurve` | The desk lamp's arm |
| Flat sides, and thinner at one end | `NewProfileSweep`, of a `RoundedRect` | A spoke, a spoiler, the frame of a window |
| Sheet, pressed to a shape | `NewCoonsShell`, a skin stretched between four edges | A door, a bonnet, a wing |
| Lines and slots in the sheet | `Groove` and `SlotArray`, on the skin itself | The gap round a door, louvres, gills |
| Drilled, or milled | `NewDifference` | The well for the desk lamp's button |
| Cast or moulded, with no sharp corners | `NewSmoothUnion` and `NewSmoothDifference` | A wheel arch, a duct that sinks into a door |
| Bolted together | `NewSolidGroup`, each part on its `NewMateFrame` | The whole car |

The car came out of that table. The room it stands in, with its lights, is
[a scene's file](media/assets/288gto-studio.yaml), and you can put something of your own in it.

![The back of the Ferrari, close: two buttresses running down to the tail, a louvred engine cover between them, three gills behind the wheel, round lamps deep in their sockets and four exhausts.](media/288gto-rear-quarter-detail.png)

Four things come ready made, because they're a nuisance to make by hand.

![Four engine parts on a dark violet floor, each to its own scale: the snail of a turbocharger, a wheel with eleven swept blades, a star of twenty-eight cylinders in four rows, and a Wankel housing with its front taken off, so that you can see the waisted chamber inside.](media/engines.jpg)

- **`NewVolute`** is the snail of a turbocharger. It gets fatter all the way round, and you can
  ask for a straight piece where it comes out.
- **`NewImpeller`** is the wheel that spins inside it, a cone with swept blades. Sixty blades
  take hardly longer to ask about than three.
- **`NewPistonBlock`** is cylinders in rows, round one crank or several, and you say where the
  rows go. Three kinds are laid out for you: `NewBoxerWBlock` lies flat, `NewRadialBlock` is a
  star, or a few of them one behind another, and `NewPolygonOpposedBlock` has a crank at every
  corner. Three corners make a Napier Deltic.
- **`NewRotaryBlock`** is the housing of a Wankel engine, for as many rotors as you like. It
  comes closed. We took the front off this one with `NewDifference`.

A block knows where things go on it, and each place has a name:

```go
star, err := warp.NewRadialBlock(4, 7, 0.20, bore, stroke, rod, deck, wall)
head := star.Frames()["bank-r1-c1-deck"] // with its z pointing out of the cylinder
```

That's the star in the picture, the engine of a big aeroplane: 28 cylinders and 71 litres. The
first cylinder's head goes on at `head`. To see what the other places are called, go through
`Frames()` and print the names.

## Things that grew

![A stag's antler lying on its side on a dark violet floor. Four tines rise from a long curved beam and run smoothly into it, brown where they begin and pale at the tips.](media/antler.jpg)

A branch gets thinner all the way along, and it's never quite straight. And nobody stuck it on.
Where it leaves the trunk, the one runs into the other.

So this antler is five bent rods, each thick at one end and thin at the other:

```go
return warp.NewProfileSweep(warp.ProfileSweepSpec{
	Curve:        line,
	StartProfile: warp.RoundedRect{HalfWidth: thick, HalfHeight: thick, CornerRadius: thick},
	EndProfile:   warp.RoundedRect{HalfWidth: thin, HalfHeight: thin, CornerRadius: thin},
})
```

When the corners of a square are as round as they can be, it's a circle. Each tine starts well
inside the beam, and then it's melted in:

```go
for _, tine := range tines {
	grown, err = warp.NewSmoothUnion(grown, tine, 0.020)
}
```

The last number is how far the melting reaches, in metres. Here it's about as thick as the
tine is, and that's a good place to start. This is one spot in a fork of the antler, with the
two pieces only put together, by `NewUnion`, and then melted:

```text
put together: +3.4 mm
melted: -1.5 mm
```

Put together, it's more than three millimetres out in the air. Melted, there's bone there. An
eye goes straight to a join, and without the melting you'd see five rods. The arches over that
Ferrari's wheels are melted into its body the same way.

| What it is | Reach for |
|---|---|
| A branch, a horn, a finger, a tentacle | `NewProfileSweep`, thick at one end and thin at the other, along a bent `NewCurve` |
| Where it joins on | `NewSmoothUnion` |
| An eye socket, a nostril, a navel | `NewSmoothDifference`. It takes away, and rounds the rim. |
| A leaf, a petal, an ear, a fin | `NewCoonsShell`, with all four of its edges bent |

`warp` is for the body. It won't grow you any hair, and it knows nothing about bones. For a
whole animal go to [Manufactory](https://github.com/slayer-engine/manufactory), where
`bioforms` has skeletons, muscles, fur and feathers.

The code here is run with the tests: [the antler](../scene/shape/warp/example_grown_test.go)
and [the engine](../scene/shape/warp/example_engines_test.go). And if you'd sooner push a shape
about with a mouse,
[Ferruccio has a clay table](https://github.com/slayer-engine/ferruccio/blob/clay/viewport-prototype/clay/README.md)
where you can, with every engine on this page to play with.
