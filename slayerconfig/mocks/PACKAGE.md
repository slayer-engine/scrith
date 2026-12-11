# slayerconfig/mocks

rg search terms: mock reader, MockReader, NewMockReader, gomock, mockgen, settings mock, slayerconfig mock, test settings

**What it is.** A mock package: the generated go.uber.org/mock mock of `slayerconfig.Reader` (`reader.go`), made by `generate.sh`. It is for tests of code that is handed a Reader: `reader := mocks.NewMockReader(gomock.NewController(t))`, then `reader.EXPECT().Lookup("SLAYER_BANDS").Return("64", nil)`. A test that uses it reads no settings file and no environment.

**Where it sits.** Beside the interface it mocks, in scrith, so every module of the engine may import it. It imports only gomock.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `reader.go` by hand. Regenerate with `go generate ./slayerconfig` after the interface changes.
