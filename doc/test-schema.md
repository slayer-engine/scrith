# Slayer-Engine Test Documentation & Fine-Tuning Schema (v1)

Every `*_test.go` file in the stack declares this schema in a file-level comment
near the top of the file (before or immediately after `package ...`):

```go
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1
```

This is a comment-only contract (never a Go import), so any parser or agent can
discover and validate the schema independently of module boundaries.

## Per-Test Header Format

Keep the first line as a valid Go doc comment (`// TestName...` or
`// BenchmarkName...`). Follow it with a blank comment line and tab-indented
key-value fields:

```go
// TestNativeMaturityCountsSharedLooks
//
//	tests: Maturity.measure
//	behaviour: shared native material pointers are counted once in Maturity.Looks
//	ft:id=manufacture.maturity.shared_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
```

For an anti-test, include `anti-test of: <TestName>` pointing at the paired
positive test (1:1 ratio):

```go
// TestNativeMaturityCountsDistinctLooksSeparately
//
//	tests: Maturity.measure
//	behaviour: distinct native material pointers are counted separately
//	anti-test of: TestNativeMaturityCountsSharedLooks
//	ft:id=manufacture.maturity.distinct_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
```

## Required & Optional Fields

### Contract Fields (Existing Stack Convention)
- `tests:` — comma-separated list of functions, methods, or types exercised.
- `behaviour:` — plain single sentence (<100 chars) stating what the body proves.
- `anti-test of:` — required on every anti-test; names the exact positive test.
- `added:` — ISO date (`YYYY-MM-DD`).

### Fine-Tuning Metadata (`ft:*`)
- `ft:id=<key>` — stable dot-delimited contract key (e.g. `manufacture.city_batch_placement.allocs`).
- `ft:role=<role>` — one of `correctness`, `regression`, `hot-path`, `property`, `fuzz`.
- `ft:inputs=<provenance>` — e.g. `inline`, `fixture:<path|func>`, `seeded-rng:<seed>`.
- `ft:constraints=<list>` — semicolon-separated invariants (e.g. `deterministic`, `race-safe`, `preserve-retained-geometry`, `build-tags:...`, `logs-telemetry-in-loop`).
- `ft:objective=<axis>` — one of `none`, `latency`, `allocs`, `throughput+compactness`.
- `ft:no-antitest=<reason>` — optional explicit exemption when a separate anti-test would be redundant (e.g. `benchmark`, `covered-in-table`, `already-negative-case`, `census`). Prevents bloating the suite with hollow rubber-stamp anti-tests.

## Non-Negotiable Rules
1. **No invented metrics.** Never record `ns/op`, allocation counts, speedups, or
   zero-alloc claims unless backed by a cited benchmark artifact or `benchstat`
   output.
2. **Minimal synthetic fixtures first.** Exercise API contracts forwards from
   small inline fixtures; gate full-resolution assets/cities behind
   `testing.Short()` or `//go:build slow`.
3. **No brittle wall-clock timeouts.** Use deterministic `assess.EvalAssemblyHealth`
   budgets (`MaxFaces`, `MaxSteps`, `no-progress`, finiteness) rather than
   arbitrary `time.Second` child-process deadlines.
4. **Separate contract from telemetry.** Flag any benchmark or test that reads
   environment variables, wall clocks, temp files, or sibling paths outside the
   module.
5. **Generated mocks only.** Consumers use generated mocks (`go tool mockgen`),
   not hand-written fakes.

## Extractor
Validate and export structured JSONL records with:

```sh
go run ./cmd/testschema ./path/to/pkg
```
