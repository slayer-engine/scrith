# dapple

rg search terms: caustics, caustic network, light net, dappled light, dancing
light, light under water, sun through water, refracted sunlight, reflected
sunlight, light off the water, glimmer on a hull, focus, focusing, irradiance,
Fresnel, Snell, NewSheet, Sheet, Square, Under, Over, Flat, Falls, Sun, Known,
Snell's window, critical angle, sky under water, Opens, Enters, Window, Dims

**What it is.** The light that waves gather and spread: the bright net on
whatever is just under the water, and the one that plays up a boat's side.

A `Sheet` is a surface of water over a rectangle at one moment, cut in squares.
`Sheet.Under` is how much of a sun's light lands at a place under it, and from
which way, and `Sheet.Over` how much the water throws back up at a place over
it. `Flat` is what flat water would let in.

Each square bends down what of the sun it lets in, by Snell's law and Fresnel's
share, or throws the rest back up as a mirror does. Its light spreads or draws
together as it goes, by how the square is hollowed, how rough it is and how wide
the sun looks. The light at a place is the sum of all that goes by there. So a
net has bright edges with nothing told of it, and none is made or lost.

The sky lights what is in the water too. From there all of it is seen through a
round window overhead, and past that the surface mirrors the water. `Opens` is
what a look up finds, `Enters` the same for light on its way in, and `Dims` how
bright what is so lit looks from the air.

**Where it sits.** `elements/water/arid` cuts a sheet round each body on a sea
(`Sea.Dappled`) and says which one a place is lit by. A renderer that reckons
the light on a device reads the squares (`Sheet.Level`) and the numbers
(`Known`), and does as `falls.go` does. It leans on `maths` alone.

Not to be confused with `elements/water/arid/oceantex`, whose glint is the sun
seen in the water, or with `scene/thing`'s clear media, which say what the water
takes of light on its way.

**Start reading at.** `doc.go`; `bend.go` for what one piece of water does to
light; `falls.go` for the sum; `strip.go` for which squares are asked;
`sheet.go` for how they are cut; `window.go` for the sky.

**Notes.** All of it is worked out, but for how many squares are asked, how
steep the steepest of them may be and how deep the net goes (`Shows`), which are
picked and say so. A sheet is cut again and again in squares twice as long, and
a place far from the water asks the long ones, for its light is blurred by then.

It leaves out: light that meets the water twice, the shadow one wave throws on
the next under a very low sun, and foam, which lets less light by. The sky is
seen as from under flat water, whatever the waves.
