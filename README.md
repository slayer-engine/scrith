# Scrith

![Scrith: the foundation of your universe.](doc/media/banner.png)

Scrith is what the worlds in [Slayer](https://github.com/slayer-engine/slayer) are
made of: shapes and the stuff they're made from, light, air, water, fire, and the
ground under it all. It's a Go library, and it's worked out from the physics.

It's named for the floor of Larry Niven's Ringworld. You don't look at it much, and
everything stands on it.

Scrith draws nothing. It answers questions. Where does this ray meet that pipe? What
does gold do with blue light? How high will the sea be here in three seconds? Slayer
asks a few hundred million of them and makes a picture of the answers. You can ask
them too.

## Ask it something

**Why is gold yellow?**

```go
gold, err := materials.ByName("gold")
blue := gold.Optics().At(materials.Blue)
back := thing.Conductor(1, blue.N(), blue.K()) // 0.40
```

It gives back four tenths of the blue light that falls on it, and more than nine
tenths of the red. Nobody picked a yellow. It comes out of two measured numbers, and
each of them says where it was measured.

**How red is a poker?**

```go
red := radiance.Planck(measure.Kelvin(1100), measure.Metres(650e-9))
blue := radiance.Planck(measure.Kelvin(1100), measure.Metres(450e-9))
```

It gives off twelve hundred times as much red light as blue. Put 5,772 in there
and you have the sun, with nearly the same of both.

**How high is the sea?**

```go
blown := oceantex.Sea{Wind: 9, Fetch: 80_000} // 9 m/s, over 80 km of open water
sea, err := arid.NewSea(blown, 3, 7)          // three seconds in; 7 says which sea
height := sea.Height(0, 0)                    // 0.59
```

That wind makes waves of 1.7 metres, and right now you're on top of one. Come back
to sea number 7 tomorrow and the same wave will come by at the same moment.

**Where's the hole in this pipe?**

```go
bend, err := warp.NewCurve(knots, up)
pipe, err := warp.NewSweep(warp.SweepSpec{
	Curve: bend, OuterRadius: 0.10, InnerRadius: 0.09, Ends: warp.OpenEnds,
})
holed, err := warp.NewDifference(pipe, drill, "window")
far := holed.Distance(point) // below nought in the metal, above it in the air
```

These are cut short to fit. The whole of each is run with the tests, so none of it
has gone out of date: [gold](materials/example_test.go),
[the poker](radiance/example_test.go), [the sea](elements/water/arid/example_test.go),
[the pipe](scene/shape/warp/example_test.go).

## Make something

A **shape** says where a surface is. A **material** says what light does when it gets
there. A **thing** is the two of them together, somewhere, and maybe on the move.
A wine glass is made that way, and so is a planet.

```go
ring := thing.Thing{
	Shape:    shape.Tube{Radius: 1, Thick: 0.05, Height: 0.3},
	Material: look, // titanium, with a satin finish
	Motion:   thing.Spin{In: maths.Local(), Axis: maths.YAxis, Period: time.Minute},
}
```

[That one](scene/thing/example_test.go) turns round once a minute. The rings on the
banner are its bigger sisters.

When a tube won't do, there's [warp](scene/shape/warp/PACKAGE.md). It bends pipes,
stretches skins between curves, cuts holes, melts one thing into another, and won't
hand you a shape that it can't vouch for. This 288 GTO is all warp, from the louvres
to the sockets of the tail lamps.

<table>
<tr>
<td width="50%"><img src="doc/media/288gto-front-quarter.png" alt="A red Ferrari 288 GTO from the front, with vents in the bonnet, a duct behind each door and star wheels."></td>
<td width="50%"><img src="doc/media/288gto-rear-quarter-detail.png" alt="The back of it, close: two buttresses down to the tail, the louvred engine cover, three gills behind the wheel and four exhausts."></td>
</tr>
</table>

![A titanium pipe with a gentle double bend, a window cut in its side, and two gold collars.](doc/media/warp-duct.jpg)

An agent can do this. Start it on [asking for a sculpture](doc/sculpting-prompts.md),
and then there's [making something new](doc/warp-authoring.md),
[adding detail to something you have](doc/warp-refining-assets.md),
[machines, and things that grew](doc/warp-mechanical-and-organic.md), and
[drawing it on the graphics card](doc/warp-on-gpu.md).

## What do you want to do?

| | Start with |
|---|---|
| Put a shape somewhere and shine a light at it | [`scene/shape`](scene/shape/PACKAGE.md), [`maths`](maths/PACKAGE.md) |
| Bend it, cut it, melt it into another | [`scene/shape/warp`](scene/shape/warp/PACKAGE.md) |
| Build with cubes, or carve them | [`scene/voxel`](scene/voxel/PACKAGE.md), [`scene/voxel/carve`](scene/voxel/carve/PACKAGE.md) |
| Mend a mesh, and find out if it will print | [`mesh`](mesh/PACKAGE.md), [`repair`](repair/PACKAGE.md), [`printcheck`](printcheck/PACKAGE.md) |
| Make it of something | [`materials`](materials/PACKAGE.md), [`scene/thing`](scene/thing/PACKAGE.md), [`scene/texture`](scene/texture/PACKAGE.md) |
| Hang parts together so that they move | [`scene/assembly`](scene/assembly/PACKAGE.md) |
| Know what colour a light is | [`radiance`](radiance/PACKAGE.md), [`spectrum`](spectrum/PACKAGE.md), [`observer`](observer/PACKAGE.md) |
| Give it a sky, and weather | [`elements/air`](elements/air/PACKAGE.md), [`scene/sky`](scene/sky/PACKAGE.md), [`scene/medium`](scene/medium/PACKAGE.md) |
| Put it in the sea | [`elements/water/arid`](elements/water/arid/PACKAGE.md), and its [wake](elements/water/wake/PACKAGE.md), [spray](elements/water/spray/PACKAGE.md) and [foam](elements/water/foam/PACKAGE.md) |
| Set fire to it | [`elements/fire/flame`](elements/fire/flame/PACKAGE.md), [`elements/fire/plume`](elements/fire/plume/PACKAGE.md) |
| Stand it on real ground | [`elements/earth/titan`](elements/earth/titan/PACKAGE.md), [`elements/earth/strew`](elements/earth/strew/PACKAGE.md) |
| Send it somewhere | [`waypoints`](waypoints/PACKAGE.md) |
| Give it a tune | [`music/cheeptune`](music/cheeptune/PACKAGE.md), [`music/cuesheet`](music/cuesheet/PACKAGE.md) |
| Do a million of them at once, on the graphics card | [`metal`](metal/PACKAGE.md) |
| Be told what's wrong with it | [`assess`](assess/PACKAGE.md) |

[Every package, in plain words](PACKAGES.md).

## What you can count on

- **One way up.** Everything is in metres and seconds. Coordinates are right-handed:
  x is right, y is up, and negative z is forward. A colour is an amount of light, so
  twice the number is twice the light.
- **The same question gets the same answer.** Whatever looks like chance comes from a
  number that you gave it.
- **Numbers come from somewhere.** One that was measured says where. One that somebody
  chose by eye says that too.
- **It says no.** A pipe bent tighter than it is wide, a face with a corner missing, a
  metal it has no measurements for: you get an error that says what's wrong, there and
  then, and not a strange picture later.

## Get it

```sh
go get github.com/slayer-engine/scrith@latest
```

Most of it runs wherever Go does. What goes to the graphics card needs a Mac.

If you're an agent, or you've brought one, read [AGENTS.md](AGENTS.md). If you want to
change something in here, read [CONTRIBUTING.md](CONTRIBUTING.md). What's new is in the
[changelog](CHANGELOG.md).

## The rest of the studio

- [Slayer](https://github.com/slayer-engine/slayer) draws it. That's where to go for
  pictures and films.
- [Manufactory](https://github.com/slayer-engine/manufactory) makes the things in a
  scene, from trees to towns, and makes them out of this.
- [Ninjafilm](https://github.com/slayer-engine/ninjafilm) is the film stock and the
  darkroom.
- [Everybody else](https://github.com/slayer-engine).

Apache License 2.0; see [LICENSE.txt](LICENSE.txt).

<!-- firehouse: bottom -->
![say it. shoot it. keep it.](doc/media/closing.png)
<!-- /firehouse: bottom -->
