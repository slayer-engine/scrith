# scrith/scene/medium/mediummock

rg search terms: mock medium, MockMedium, MockTimed, gomock, mockgen,
scene/medium mock, participating medium mock

**What it is.** Generated mocks of `scrith/scene/medium`'s `Medium` and
`Timed` interfaces: `MockMedium` and `MockTimed`, each with its recorder.

**Where it sits.** Imported only by tests: `gpu/beam_integral_test.go` and
`scrith/scene/medium/forwarding_test.go` (measured). It leans on
`scrith/maths` and `scrith/scene/medium`. Made from
`burning-trousers/mocks/generate.sh`.

**Start reading at.** `medium.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
