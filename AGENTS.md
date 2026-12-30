# If you're an agent

There are two parts to this page. The first is for when you want to use Scrith, and the second
is for when you want to change it. Read the [front page](README.md) before either. It's short,
and it says what's here.

## You want to use it

**Find the package.** [PACKAGES.md](PACKAGES.md) has all of them, in plain words. Each has a
`PACKAGE.md` in its folder, which begins with words to search for:

```sh
grep -rl "gear" --include=PACKAGE.md .
```

**Then ask Go, and believe it.** What's there is what `go doc` says. If a page tells you that
something is coming, it isn't there yet.

```sh
go doc ./scene/shape/warp              # everything in it, a line for each
go doc ./scene/shape/warp NewSweep     # one thing, in full
go doc -ex ./maths ExampleFresnel      # an example, and what it prints
```

Start from an example when there is one. They're in `example_test.go`, they run with the tests,
and you can copy them.

**Know which way is up.** Metres, seconds and radians. x is right, y is up, and negative z is
forward. Only where something goes to a printer or into a `.vox` file is z up: that's
`printcheck`, `repair` and `scene/voxel/carve`.

**Read it when it says no.** A call that can't do what you asked gives you an error, and not
something nearly right:

```text
warp: bend radius pinches sweep wall: kappa*R = 1.2240 reaches limit 0.95 (increase bend radius above 0.05263m or reduce outer radius)
```

There's what is wrong, by how much, and what would do instead. So change the shape. Don't go
round the check, for it's telling you about something you'd have seen in the picture. If a
program has to know which it was, there's a name for it: `errors.Is(err, warp.ErrCurvaturePinch)`.

**Be told what's wrong with what you've made.** Some things aren't errors. They're only wrong,
like a cup that has sunk into the table. [`assess`](assess/PACKAGE.md) looks a thing over and
gives you findings, and each says where, how much, and what you could do about it. Keep the
report. Change one thing. Look again, and ask if that was any better:

```go
fmt.Println("better:", after.Delta(before).Improved())
```

It's better if something was mended and nothing was broken. The whole of that is in
[its example](assess/example_test.go).

**Ask if the graphics card will draw it,** before you've waited for a picture. That's
`drawable.Check(&placed)`. It gives you nothing if all's well, and otherwise what's in the way
and [what to have instead](doc/warp-on-gpu.md).

**If it's a shape you're making,** begin with [the lamp](doc/warp-authoring.md). Then there's
[adding detail to something](doc/warp-refining-assets.md),
[which piece to reach for](doc/warp-mechanical-and-organic.md), and
[two prompts](doc/sculpting-prompts.md) for bigger things.

## You want to change it

**Does it belong here?** Scrith knows shapes, and what they can be made of, and what light, air,
water and fire do. It doesn't know any particular thing.

| | Goes in |
|---|---|
| Something that would do as well for a teapot as for a planet | here |
| A teapot: how it's made, and what of | [manufactory](https://github.com/slayer-engine/manufactory) |
| The room it stands in, the camera, and how it's drawn | [slayer](https://github.com/slayer-engine/slayer) |
| Sets, models and rigs, as files | [assets](https://github.com/slayer-engine/assets) |

**Say where a number comes from.** If it was measured, say where. If you worked it out, show how.
If you picked it because it looked right, say that. And take no time from the clock and no luck
from the machine: whatever looks like chance has to come from a number that the caller gave.

**Write the test, and then one that shows it can fail.** Each has a header, and
[doc/test-schema.md](doc/test-schema.md) says how to write it. Test against something you know by
another road, like a formula or a measurement, and not against the same sum done again.

No mock is written by hand. They're listed in `.game5/runs/30-mocks.game`, and `game run mocks`
makes them. [`game`](https://github.com/the-vorrh/game) is what we build, check and release with.
Its `lint` goes over the code and the words, and its `sweep` looks for what mustn't be published.

**Before you hand it over,** all of these have to pass:

```sh
go vet ./that/package
go test -race -count=1 ./that/package
go test -count=1 -cover ./that/package    # every line you changed has been run
go tool testaudit lint ./that/package     # every test has its opposite, and its header
game run test-hot                         # if you changed maths, scene/thing or scene/shape
game lint
game sweep                                # it reads the commit, so commit first
```

Anything that draws goes through `game run cover-metal`, one at a time, because there's only one
card.

**Keep the pages true.** If you add a package or change what one does, say so in its `PACKAGE.md`
and in [PACKAGES.md](PACKAGES.md). If somebody will meet it early, give it an example that asks
something people would like to know. The code in the guides is held to the examples by
[a test](scene/shape/warp/guides_test.go), so change the two of them together.
