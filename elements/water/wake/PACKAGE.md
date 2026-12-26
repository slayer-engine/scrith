# wake

rg search terms: ship waves, bow wave, stern wave, Kelvin wake, Michell,
Havelock, thin ship, NewBody, Raise, Raised, Window, hull waves, boat speed,
strut, planing, moving body, water displacement, Voyage, turning ship, wake of
a boat that turns, speeding up, diving, rolling, wake foam, white water, bow
sheet, transom, stern, Stern, Churner, propeller wash, Seawater

And: rings, ripples, splash, Cauchy, Poisson, Pool, NewPool, Press, Takes,
Stands, Heap, Heaped, upwelling, boil, mound of water, Spot, Lather, foam that
stays, foam patch, Heights, plumb line, top of a body, Berth, Draught, Swings

**What it is.** The waves a body raises in the water it moves through, and the
foam it leaves, from its faces and its speed and nothing else. It cuts what is
under the water's mean level into thin level layers, and works out the steady
waves of linear theory for them in three windows laid one in another. It knows
no bow, keel or kind of craft.

Foam is made where a wave's front spills and along the line the water meets the
body on: thrown where that line comes on ahead, boiled where it draws in behind,
stirred along the side. The water carries it aft. What churns the water by
itself, as a propeller does, says so as a `Churner`.

`Body.Raise` is for a body that has always gone as it goes now, and `Voyage` for
one that turns, leans, dives, or goes faster and slower: its waves and its foam
lie along the way it came by. A `Pool` is for one that no pattern goes along
with, as it goes in and out of the water: each change in the room it takes up
there runs out in rings, by the law of waves on deep water. `Pool.Heaped` is for
water that something holds up over its level, as what wells up from below does.

`Lather` is foam by itself, in spots made at places and times of their own. It
lies where it was made when whatever made it has gone, in patterns that raise
nothing.

**Where it sits.** Imported by `elements/water/arid`, whose `Sea.Crossed` lays
the pattern on a sea. It leans on `elements/water/foam`, `maths` and
`simulation/spectral`. Not to be confused with `arid`'s surf, which is what the
bottom does to the sea's waves.

**Start reading at.** `doc.go`; `body.go` for what is given; `solve.go` for the
waves; `towed.go` for what a tank says of them; `mend.go` for what water will
not do; `edge.go` for the foam made beside the body and `white.go` for where it
goes; `raised.go` for how the pattern is read.

Then `berth.go` for the room the body takes up; `stern.go` for where its after
end is; `voyage.go`, with `track.go` and `trail.go`, for a body that goes its
own way; `pool.go` for one that goes in and out, and `heap.go` for water held
up; `lather.go` for foam that stays where it is; `plumb.go` for how high a
body's faces are at a place.

**Notes.** Behind a hull as full as a yacht the waves are lowered to what was
towed; behind a thin one they are theory's own. `Raised.Worn` says which, and
says so where no tank towed such a hull so fast. A hull that rides on top of
the water pushes it by its shape alone.

How much foam each part of a body makes is picked by eye between speeds that are
known, and each number says so; `Water` has it more or less by the caller's
wish. What is thrown up is reckoned here only where it comes down. While it is
in the air it is `elements/water/spray`'s.

A voyage takes each part of the wake as if the body had always gone as it went
there, so a body that stops has no waves that run on ahead of it.

A berth's `Low` and `High` extend beyond the wave envelope for surface
exclusion. Use `Deep` and `Room` for sampled hull dimensions and `Draught`
for depth below the mean plane in world metres.
