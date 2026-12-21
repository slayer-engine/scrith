# Adopting `test-schema` v1 & `ft:*` Annotations in Other Repos

This guide is the companion to [`test-schema.md`](test-schema.md). It explains
how to annotate every `*_test.go` file in any `slayer-engine` repository
(`scrith`, `ninjafilm`, `omnipositor`, `ferruccio`, `assets`, `slayer`,
`lustre`) without breaking `godoc`, `go tool testaudit`, or fabricating claims.

## 1. File-Level Schema Reference

Place this exact comment once near the top of every `*_test.go` file, before
`package <name>` (or immediately after it, before `import`/`func`):

```go
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1
```

It is a **comment-only contract** — never a Go import — so modules at any
level of the stack (including `lustre` and `ferruccio`) can adopt it with zero
dependency cycles.

## 2. Per-Function Header Format

Keep the existing first-line Go doc summary (`// TestName...` or
`// BenchmarkName...`). Follow it with a blank comment line and tab-indented
fields:

### Standard correctness test (with paired anti-test)

```go
// TestNativeMaturityCountsSharedLooks
//
//	tests: Maturity.measure
//	behaviour: shared native material pointers are counted once in Maturity.Looks
//	ft:id=manufacture.maturity.shared_looks
//	ft:role=correctness
//	ft:inputs=inline;seeded-rng:17(non-short)
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNativeMaturityCountsSharedLooks(t *testing.T) { ... }

// TestNativeMaturityCountsDistinctLooksSeparately
//
//	tests: Maturity.measure
//	behaviour: distinct native material pointers are each counted separately in Maturity.Looks
//	anti-test of: TestNativeMaturityCountsSharedLooks
//	ft:id=manufacture.maturity.distinct_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNativeMaturityCountsDistinctLooksSeparately(t *testing.T) { ... }
```

### Benchmark (hot path, explicit trade-off)

```go
// BenchmarkCityBatchPlacementAllocations compares the old nested-surface path
// with the fused append on the same bounded 192-building fixture. It measures
// transient construction allocations; retained mesh geometry is equivalent.
//
//	tests: cityBatch.add, cityBatch.finish, legacyCityBatchAdd
//	behaviour: compares transient construction allocations across batch placement modes
//	ft:id=manufacture.city_batch_placement.allocs
//	ft:role=hot-path
//	ft:inputs=fixture:cityBatchPlacementFixture
//	ft:constraints=deterministic;preserve-retained-geometry
//	ft:objective=allocs
//	ft:no-antitest=benchmark
//	added: 2026-12-20
func BenchmarkCityBatchPlacementAllocations(b *testing.B) { ... }
```

### Benchmark or test that mixes telemetry / environment assumptions

Flag it honestly rather than hiding it:

```go
// BenchmarkCityDetailMeasures records the building and city face census.
//
//	tests: cityBuildingFaces, measureCity, cityLevelCases
//	behaviour: logs building and city face counts across complexity levels
//	ft:id=manufacture.city_detail.face_census
//	ft:role=hot-path
//	ft:inputs=seeded-rng:measuredSeeds
//	ft:constraints=deterministic;logs-telemetry-in-loop
//	ft:objective=none
//	ft:no-antitest=census
//	added: 2026-12-20
func BenchmarkCityDetailMeasures(b *testing.B) { ... }
```

### Test with a redundant anti-test exemption

Do **not** write hollow rubber-stamp anti-tests solely to hit a 1:1 count.
Use `ft:no-antitest=<reason>` when a separate function would add no signal:

- `benchmark` — `Benchmark*` performance/allocation harness
- `census` — counts or logs coverage/inventory across a catalog
- `covered-in-table` — single table-driven test asserting both valid and invalid rows
- `already-negative-case` — standalone refusal/error test with no paired positive needed

## 3. Allowed Field Values (Deterministic Inference Rules)

When running a batch annotator over a repo, infer tags **strictly from code
signals** and never fabricate metrics:

| Field | Rule |
| :--- | :--- |
| `ft:id` | `<pkg_path>.<file_stem>.<snake_func_name>` (stable across line shifts) |
| `ft:role` | `hot-path` (`Benchmark*`), `fuzz` (`Fuzz*`), `property` (calls `rapid.Check`), else `correctness` (or `regression` when explicitly pinned to a bug) |
| `ft:inputs` | `;`-joined signals: `seeded-rng` (`Sow(`/PRNG), `env-gated` (`os.Getenv`/`t.Setenv`), `fixture:yaml` / `fixture:<name>`, else `inline` |
| `ft:constraints` | `deterministic` plus any present: `short-gated` (`testing.Short()`), `clock-sensitive` (`time.Now`/`time.Sleep`/`WithTimeout`), `logs-telemetry-in-loop`, `build-tags:<tag>` |
| `ft:objective` | `allocs` (`Benchmark*` calling `ReportAllocs()`), `latency`, `throughput+compactness`, else `none` |

Never write `ns/op`, allocation counts, speedup claims, or "zero-alloc" in
comments unless backed by a checked-in benchmark or `benchstat` artifact.

## 4. Rollout Workflow (Per Repository)

1. **Baseline scan** with the extractor from `scrith`:
   ```sh
   go -C ../scrith-road run ./cmd/testschema -out /tmp/<repo>-before.jsonl .
   ```
2. **Respect dirty worktrees.** Skip any `*_test.go` file with uncommitted edits
   owned by another task.
3. **Add `// test-schema:` + `ft:*` headers** preserving all existing `godoc`,
   `tests:`, `behaviour:`, `anti-test of:`, and `added:` lines verbatim.
4. **Compile-check** each package (`go test -c -o /dev/null ./...`).
5. **Re-run the extractor** and confirm:
   ```sh
   go -C ../scrith-road run ./cmd/testschema -out /tmp/<repo>-after.jsonl .
   ```
   Use `-strict` in CI once a repo reaches 100% header coverage.
6. **Commit and push** on the working branch with `game push`.

## 5. Reference Implementation

- Schema: [`doc/test-schema.md`](test-schema.md)
- Extractor: [`cmd/testschema/main.go`](../cmd/testschema/main.go)
- First full rollout: `manufactory-road` (`rc-v0.2.2`, 601/604 files, 3,805/3,812 functions)
