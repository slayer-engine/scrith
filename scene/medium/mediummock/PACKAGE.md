# scrith/scene/medium/mediummock

rg search terms: mock medium, MockMedium, MockTimed, gomock, mockgen,
scene/medium mock, participating medium mock

**What it is.** Generated mocks of `scrith/scene/medium`'s `Medium` and
`Timed` interfaces: `MockMedium` and `MockTimed`, each with its recorder.

**Where it sits.** Imported by tests in `slayer/gpu` and
`scene/medium/forwarding_test.go`. It leans on `maths` and `scene/medium`.
Generated with `go tool mockgen`.

**Start reading at.** `medium.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
