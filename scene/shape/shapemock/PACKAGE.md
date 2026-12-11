# scrith/scene/shape/shapemock

rg search terms: mock shape, MockShape, MockGeometricNormaler, gomock,
mockgen, scene/shape mock, geometric normal mock

**What it is.** Generated mocks of `scrith/scene/shape`'s `Shape` and
`GeometricNormaler` interfaces: `MockShape` and `MockGeometricNormaler`,
each with its recorder.

**Where it sits.** Imported by `scene/shape`'s `geometric_normal_test.go`.
It leans on `maths`. Generated with `go tool mockgen`.

**Start reading at.** `shape.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
