# scrith/scene/gas/gasmock

rg search terms: mock emitter, MockEmitter, lamp mock, gomock, mockgen,
scene/gas mock, a lamp that gives what it is told

**What it is.** A generated mock of `scrith/film`'s `Emitter` interface
(`thing.Lamp` is an alias of it): `MockEmitter` with its recorder.

**Where it sits.** Imported only by the tests of `scrith/scene/gas`. Made
by `go tool mockgen -destination gasmock/emitter.go -package gasmock
github.com/slayer-engine/scrith/film Emitter`, run in `scene/gas`. The
medium stand-ins of those tests are `scene/medium/mediummock`'s.

**Start reading at.** `emitter.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand. Regenerate it
with the command above.
