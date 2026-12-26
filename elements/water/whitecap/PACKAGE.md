# whitecap

rg search terms: whitecap, whitecaps, white horses, breaking waves, breaker,
spilling breaker, wind foam, sea state, foam streaks, New, At, Caps, Lying

**What it is.** The white a wind makes of the open sea: which of its waves
break, and when, and the foam they leave where they did. It places no breakers.
A crest breaks where the sea's own waves come together and fall hardest, so
whitecaps ride on crests, run on with them, and come one behind another as a
group of waves goes by. There are as many as cover the share of the sea that
was counted under a wind as strong.

`New` is a sea's whitecaps at every time, `Whitecaps.At` what they are at one,
and `Caps.Lying` the foam at a place in the water.

**Where it sits.** Imported by `elements/water/arid`, whose `Sea.Capped` lays
them on the sea that is drawn, and by whoever stages one. It leans on
`elements/water/arid/oceantex` for how hard the sea's waves fall and how much of
it a wind whitens, on `elements/water/foam` for how foam goes and lies, and on
`maths`.

Not to be confused with `wake`, which has the foam a body leaves, or with
`arid`'s surf, which breaks waves on a shore by the depth under them.

**Start reading at.** `doc.go`; `caps.go` for which waves count and how many
whitecaps there are; `breaker.go` for where a band breaks and what it leaves.

**Notes.** How much of the sea is white under a wind is measured, and so is how
fast foam goes. Which waves count, how thick a breaker is and how it tears are
picked by eye, and each number says so.

Whitecaps are worked out from the last fifteen seconds of the sea alone, so a
frame of a film has what the same frame drawn by itself has. They lie on the
water and do not raise it: no lip curls over, and none throws spray.

The breaker cache retains only the requested frame's history window,
including when frames are requested in reverse or shuffled order.
