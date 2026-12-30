# Drawing it on the graphics card

![Three lit desk lamps in a row. The first has a red enamel shade that's cream on the inside, the second a shade of clear glass, and the third a paper one with the light coming through it.](media/lamp-dressed.jpg)

Those are three more of [the lamp](warp-authoring.md), and the card drew all of them.

A graphics card is quick because it only knows how to do a few things, and it does them for
every pixel at once. This page is about what those are, how to find out before you've waited
for a picture, and what to do if the answer is no. The code is run with the tests, in
[example_card_test.go](../scene/shape/warp/example_card_test.go).

## What becomes of a solid

The card draws triangles. It doesn't know what a solid is. So the first time it has to draw
one, [Slayer](https://github.com/slayer-engine/slayer) cuts its surface into triangles, big ones
where it's flat and small ones where it bends, until they lie within a three-thousandth of the
solid's own length of where the surface is. On the foot of the lamp that's a twentieth of a
millimetre. You don't have to ask for it.

That takes a moment, and only once. So make a solid once, and put the same one in as many
places and as many pictures as you like. If you make it again for each picture, it's cut again
for each, and so is anything with a `FromShape` in it.

There are three things to know about the cutting:

- **It can miss something very small on something very big.** It's sure to find a pit or a stud
  that's a 250th as wide as the solid is long. For the lamp's foot that's half a millimetre. For
  the body of a car it's two centimetres. So make the badge a part of its own, and it's cut to
  its own size.
- **It leaves out a hollow with no way in.** Nobody can see in there, unless the thing is made
  of clear glass.
- **It says so when it can't.** `a warp solid too thin to be cut` wants a thicker wall.
  `a warp solid with more surface than can be cut` wants to be split into parts.

## Ask first

The shade could be made of all sorts of things. Which of them will the card draw?

```go
for _, look := range shades(shade.Solid) {
	placed := thing.Thing{Shape: shade.Solid, Material: look, Motion: thing.Still(shade.Space)}
	if err := drawable.Check(&placed); err != nil {
		fmt.Println("no:", err)
		continue
	}
	fmt.Println("yes:", look.Name)
}
```

```text
yes: enamel
yes: glass
yes: paper
no: "old mirror": CPU-only rough mirror (leave Bumps at nought, and spread the highlight with Satin)
```

When it's no, you get the reason, and in the brackets what to do about it. `CPU-only` means that
the processor could draw it, but slowly, a pixel at a time.

`Check` doesn't need a card, so ask as soon as you've made a thing, on any machine, or in its
test. It asks about one thing on its own. What depends on the whole scene, like how many lamps
there are, only Slayer can tell you.

## What it can draw

- **Any solid and any mesh,** and balls, tubes and flat ground just as they are.
- **Paint that you've worked out yourself.** A paint is anything with an `At`: it's given a
  place, and it gives back a colour. This one goes by the names of a solid's faces, and it's how
  the red shade is cream on the inside:

  ```go
  func (paint byFace) At(place maths.Vec) maths.Light {
  	if colour, found := paint.named[paint.solid.Surface(place).Feature]; found {
  		return colour
  	}
  	return paint.rest
  }
  ```

- **Glass.** `Through` is how much of the light gets through, and `Index` is how far it bends:
  1.5 for glass, 1.49 for perspex. Set `Clear` in the thing's `Attrs` too, or a lamp's light
  stops at it as it would at a board.
- **Paper, cloth and leaves,** that you can't see through but the light comes through. `Sheet`
  is how much of each colour does.
- **Skin and wax,** where the light goes in and comes out again a little way off. `Subsurface` is how
  far each colour gets, and a relief of pores or weave goes with it. Slayer draws both from v0.2.4.
- **Metal, lacquer, and anything that glows.** The metals are in
  [`materials`](../materials/PACKAGE.md), and the rest is in
  [`scene/thing`](../scene/thing/PACKAGE.md).

## What it can't

| It says | You wanted | Have this instead |
|---|---|---|
| `CPU-only rough mirror` | A mirror with bumps in it | `Bumps` at nought, and the shine spread with `Satin` |
| `CPU-only fibre scattering` | Hair, or velvet, by `Fibre` | A `Colour` and some `Satin` |
| `CPU-only procedural surface finish` | Marks that you could feel, by a `Finish` of your own | How shiny it is in `Satin`, and the marks in the paint; or a finish that gives its numbers, by `KernelRelief` |
| `a voxel grid` | Cubes, straight from a `voxel.Grid` | The meshes that its `Surface` gives you |
| `not a mesh, which is CPU-only` | A window, by `Pane`, that's a solid | A mesh, or `Clear` |

There are a few more, to do with ground cover and with the foam behind a ship. `Check` knows
them all.

## Say you want the card

In a scene's file, that's `renderer: gpu-native`. You can also say it as you draw:

```sh
slayer draw lamp.yaml --renderer gpu-native
```

## The lamp from a file

You can do all of this without writing any Go.
[Manufactory](https://github.com/slayer-engine/manufactory) reads solids from a file, in the same
words. This is the lamp's foot with its socket, and it's the same foot to the last digit:

```yaml
parts:
  - name: foot
    shape: warp-tube
    finish: lacquer
    start: [0, 0, 0]
    end: [0, 0.014, 0]
    start-radius: 0.075
    end-radius: 0.070
    combine:
      - op: smooth-union
        shape: warp-tube
        start: [0, 0.008, 0]
        end: [0, 0.060, 0]
        start-radius: 0.026
        end-radius: 0.011
        smooth-radius: 0.04
    subtract:
      - shape: warp-tube
        start: [0, 0.012, 0]
        end: [0, 0.10, 0]
        start-radius: 0.0065
        feature: socket
```

There's `warp-tube` for a straight one, `warp-sweep` for a bent one, `warp-coons` for a skin,
`warp-profile` for a rounded box pushed along a line, and `warp-wheel`. Give something in
`subtract` a `smooth-radius`, and the edge it leaves is rounded.

## If you want the triangles yourself

A printer wants triangles too. `voxel` finds them: it lays a grid of cells over the solid, and
draws the surface wherever a cell has one corner inside and another one outside.

```go
grid, err := voxel.New(maths.V(cells(size.X), cells(size.Z), cells(size.Y)), cell)
field, err := warp.SurfaceField(solid, func(warp.Feature) voxel.Voxel { return 1 }, 1)
upright := maths.NewSubspace(box.Min.Add(box.Max).Scale(0.5), maths.Rotation(maths.XAxis, -90*maths.Degree), 1)
made, err := grid.FieldSurfacePainted(func(place maths.Vec) (float64, voxel.Voxel) {
	return field(upright.Out(place))
}, voxel.FieldFinish{})
```

A grid's zero is in the middle of it, and a printer has z up where we have y, so `upright` moves
the solid and stands it up. The 1 is a paint. It can't be nought, for that means there's nothing
there.

Only the corners of the cells are looked at. A wall that fits between them isn't seen, and nobody
tells you: you get a thing with holes in it, or in several pieces. Asking for a finer `Tolerance`
doesn't help, since that only moves the triangles it has found. So make the cells half as wide as
the thinnest wall, and then ask [`printcheck`](../printcheck/PACKAGE.md). Here's a hoop with a
wall of two millimetres:

```text
in cells of 2 mm: 8 disconnected exterior solid shells found
in cells of 1 mm: 0.3% of surface area exceeds 45 deg overhang threshold
```

The first is in eight pieces. The second is whole, and a little of it overhangs.
