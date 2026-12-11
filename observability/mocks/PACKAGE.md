# scrith/observability/mocks

rg search terms: mock, MockWriter, mockgen, gomock, io.Writer mock,
failing writer, blocked writer

**What it is.** A mock package, generated with go.uber.org/mock
(mockgen). `MockWriter` mocks `io.Writer`, `MockContext` mocks
`context.Context`, and `MocksummarySink` mocks the summary's unexported
sink, made from the source by `generate.sh`. Do not edit by hand:
regenerate with the command at the top of each file, which the `mocks`
run in `.game5` makes.

**Where it sits.** Imported by `scrith/observability`'s tests only, so
the kernel's tests need nothing above the kernel. The engine's tests use
the same mock from `interfaces/terminal/mocks`.

**Start reading at.** `writer.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
