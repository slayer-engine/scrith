# maths

rg search terms: Vec, Ray, Box, Orientation, Subspace, Light, RGB, linear light, LookAt, View, Fresnel, Bisect, Smooth, Portion, Percent, Band, nanometres, right-handed y up

**What it is.** Points and directions, rays, boxes and turns, and light as so much red, green and blue. Nearly everything else in Scrith is written with it. x goes to the right, y goes up, and forward is negative z. A place can sit inside another place, the way a button sits on a lamp and the lamp on a desk. Turn the desk, and you can still ask where the button is. [The example](example_test.go) does that, and then it looks along a shop window and sees the street.

**By name.** `Vec` is a point or a direction. There are `Ray`, `Box`, `Orientation` (a turn), `Subspace` (a place inside another: where its nought is, which way it's turned and how big its units are), `Light`, `Band` (a stretch of wavelengths) and `Portion` (a fraction), and small functions such as `Fresnel`, `Bisect`, `Smooth` and `CountBetween`. It reads no files and keeps no state.

**Where it sits.** The base of the module: 2533 files import it (measured with rg), nearly every package that does geometry. It imports no other slayer package. `scrith/maths/hexes`, `scrith/maths/noise` and `scrith/maths/strategies` are separate packages that this one does not import.

**Start reading at.** `README.md` for the contract; `space.go` for `Vec`, rays and boxes; `light.go` for `Light`; `view.go` for cameras.

**Notes.** The README says package values (the axes, `Up`, `Identity`) and fields are publicly writable, by design for now.
