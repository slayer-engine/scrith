# water/arid/oceantex/mocks

rg search terms: mock provider, MockProvider, NewMockProvider, gomock, mockgen,
oceantex test mock, generated mock, titan map

**What it is.** A mock package: the generated go.uber.org/mock mock of
`titan.Provider` (`provider.go`), made by `generate.sh`. It is for tests of
shores that must meet a map that fails.

**Where it sits.** Imported by `elements/water/arid/oceantex`'s tests only. It
imports `titan` and `mesh`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `provider.go` by hand.
