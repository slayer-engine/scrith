# wet

rg search terms: wet surface, wet hull, wet topsides, wetness, water film,
running water, rivulets, drips, runoff, draining, drying, damp, waterline, tide
mark, glossy when wet, darker when wet, Reach, Look, On, Films, Damps

**What it is.** The water that clings to a body in the sea. A `Reach` is how
high up each side of a body the water has come of late, station by station: a
film that runs off in seconds, and what is wet through and takes the better part
of a minute to dry.

`Reach.On` is what that makes of one place on the body, a `Look`: how much of it
the film covers, how the film leans as it runs down in threads, and how much is
damp. `Look` then says what becomes of a surface's gloss, its satin and its own
light. It knows no hull and no paint. A deck, a boot or a sail is as wet as the
height it is at.

**Where it sits.** Made by `elements/water/spray`, whose `Flanks` find how high
the sea and the spray came at a moment, and by whoever stages a set, who keeps
those moments and lets them dry with `Drying.Over`. A body on a sea carries its
own (`arid.Passage`), and `arid.Sea.Clings` finds which body a place is on. A
renderer that works a `Look` out on a device reads its numbers from `Known`. It
leans on `maths`, `maths/noise` and `scene/texture`.

Not to be confused with `elements/water/foam`, which lies on the sea.

**Start reading at.** `doc.go`; `reach.go` for how high the water is and how it
goes; `look.go` for what it looks like.

**Notes.** That water sends some of a rough surface's light back into it, and so
darkens it, is known, and about how much. How fast a film runs off, how broad
its threads are and how steeply they lean are picked by eye, and each number
says so.

Heights are all it has: water that runs down off a deck leaves no streak of its
own, a place under an overhang is as wet as one in the open, and nothing drips.

When one endpoint is dry, interpolation keeps the interior dry and
returns each endpoint exactly. Film and damp heights are independent,
so a surface can stay damp after its film dries.
