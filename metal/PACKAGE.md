# metal

rg search terms: Apple Metal, cgo, GPU kernel, Open, Kernel, Buffer,
Acceleration, ray tracing acceleration, GridStream, Noise, water library,
geodesic, ErrNoDevice, device memory

**What it is.** Go talking to Apple's graphics card. You write a kernel, a small
program that the card runs thousands of times at once, and hand it over as text. It's
compiled when you open it, so there's nothing else to install.
[The example](example_test.go) gives the card three points and asks how far each of them
is from the middle.

It goes through cgo to Apple's Metal (`bridge.m`, `library.m`, `session.m`). It also
holds the shared kernels (`noise.go`, `water.go`, `geodesic.metal`), the
acceleration structure for hardware ray tracing (`acceleration.go`), grid streaming in
bands (`grid*.go`, `band_*.go`) and device-memory reporting. CPU versions serve as the
reference for kernel tests.

**Where it sits.** Imported by `gpu`, `fuelbed`, `weather`, `catalogue`,
`improv/cmd/orbital` and the `improv/moonlake/omnipositor/gpu*` packages. It leans on
`scrith/observability`. Not to be confused with `gpu`, which uses it to draw.

**Start reading at.** `metal.go` for the types; `function.go` and `library.go`
for compiling a kernel; `acceleration.go` for ray tracing.

**Notes.** `ErrNoDevice` and `ErrNoRayTracing` are the refusals when the
machine has no Metal device or no native ray tracing.

**Waiting for a turn.** Two variables let several programs share one device. Both
are read when work is about to be sent, so a program makes its scene ready first.
With neither set, nothing waits and nothing is written.

`METAL_TURN=FILE`: the program makes FILE when it first wants the device, and sends
nothing until FILE is taken away. It does this once. Whoever keeps the queue removes
the file to let it go: `rm /tmp/shot-3.turn`.

`METAL_WORD=FILE`: before each piece of work the program reads FILE, and waits while
its text begins with `hold`. Any other text, or no file, lets work go. A film run with
it gives way between its frames: `echo hold > /tmp/card.word`, later `echo go`.

With both, the turn comes first and then the word. A turn file that cannot be written
is an error, and so is a turn or a word not given in six hours; nothing is sent then.
A file nobody took away is left where it is.

A waiting program still hears that it is to stop. A context given to `StopOn`, as
`gpu.Watched` gives the one a drawing stops on, ends either wait when it is done, within
a twentieth of a second, with an error that wraps the context's.
