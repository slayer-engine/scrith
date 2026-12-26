# foam

rg search terms: sea foam, white water, froth, foam lace, foam decay, bubbles,
foam cover, foam reflectance, whitecap fading, foam layers, milky water,
aerated water, turquoise wake, foam streaks, wind streaks, Laced, Cover, Sheet,
Seen

**What it is.** White water once it is made: how much of it lies at a place, how
it goes with time, and the lace it opens into as it goes. Foam is counted in
layers of two kinds, one soon gone and one that stays, and a place is covered by
all but 1/e of the water for each layer. The lace is holes of four sizes, ranked
so that it is as white on the mean as was asked for, and it fades out where a
pixel is wider than its holes.

It also says how milky the water under the foam is with fine bubbles, which
stay in it for minutes after the foam on it has gone.

A `Sheet` is foam over a square of water that repeats without end, kept so that
a pixel of any width finds at once how much it covers. `Sheet.Seen` is that
foam as a wind has it lie, torn into streaks down the wind.

**Where it sits.** Imported by `elements/water/wake`, which says how much foam a
body makes and where, by `elements/water/whitecap`, which says the same of the
sea's own breakers, and by `elements/water/arid`, whose `Sea.White` reads both
on a sea. A renderer works them out on a device from `Lace` and `Blown`, the
numbers they are made of. It leans on `maths` alone. Not to be confused with
`arid`'s surf, which keeps a foam of its own on a shore.

**Start reading at.** `doc.go`; `foam.go` for how much there is; `lace.go` for
what of it a pixel shows; `milky.go` for the bubbles under it; `sheet.go` and
`blown.go` for foam over a wide water.

**Notes.** How fast foam goes and how much light it sends back are from what was
measured at sea; the lace's sizes and shapes are picked by eye, and each says so
where it is.
