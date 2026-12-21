# Agent guidance for Scrith

Guidance for coding agents working in `github.com/slayer-engine/scrith` or
consuming its geometry and simulation packages from sibling `slayer-engine`
repositories.

## Read first

- [README.md](README.md): repository overview, coordinate conventions and
  ecosystem map.
- [PACKAGES.md](PACKAGES.md): every package's responsibility and starting
  file.
- [CONTRIBUTING.md](CONTRIBUTING.md): provenance, testing and review rules.
- [doc/sculpting-prompts.md](doc/sculpting-prompts.md): compile-checked,
  assembly-first sculpting prompt templates aligned with `scene/shape/warp`
  and Scrooge LOD.
- [doc/warp-authoring.md](doc/warp-authoring.md): creating new assets with
  `scene/shape/warp`.
- [doc/warp-refining-assets.md](doc/warp-refining-assets.md): adding detail
  to and refining extant assets with `scene/shape/warp`.

Exported Go declarations and each directory's `PACKAGE.md` are the source of
truth for live interfaces. Do not infer unimplemented capabilities from
future-phase notes.

## Repository boundaries

Keep each layer in its proper module:

- **`scrith`:** reusable local-space geometry (`maths`, `mesh`, `scene/shape`,
  `scene/shape/warp`, `scene/voxel`), materials, spectra, elements,
  simulations, Metal bridge and runtime infrastructure.
- **`manufactory`:** authored procedural recipes, specimen makers, growth
  rules, feature-to-material mapping and route generation.
- **`slayer`:** scene staging, backend dispatch (`CPU` / Metal), job
  execution, rendering and CLI verbs.
- **`assets`:** sets, model data, rigs, icons and golden test fixtures.

## Required checks and test conventions

Every Go change in Scrith must satisfy four gates before handoff:

1. **Tests and race check:** `go test -race -count=1 ./path/to/pkg/...` and
   `game run test-hot` when touching shared base packages.
2. **100% statement coverage:** `go test -count=1 -cover ./path/to/pkg`.
   Match sibling packages at 100.0% without excluding real branches or
   weakening constructor refusals.
3. **Paired tests and nomenclature:** `go tool testaudit lint ./...` must
   report `0 unpaired, 0 findings`. Every test carries a doc header with
   tab-indented `tests:`, `behaviour:` (at most 100 characters), `added:`
   and, for anti-tests, `anti-test of:` in a strict 1:1 ratio.
4. **Lint and sweep:** `game lint` (`lint: clean`) and `game sweep`
   (`sweep: HEAD is clean`).

Exact test header template:

```go
// TestNameDescribingBehaviour
//
//	tests: ExportedFunc, Type.Method
//	behaviour: plain sentence under 100 chars stating what the body proves
//	added: YYYY-MM-DD
```

Anti-tests add `anti-test of: TestNameDescribingBehaviour` and must genuinely
contrast the same behaviour so a broken implementation cannot pass both.

## Mocks and Metal lane

- Generate mocks only at real consumer interfaces with `go tool mockgen`,
  register the generator command in `.game5/runs/30-mocks.game`, commit the
  generated file, and exercise it in tests.
- Run Metal coverage and GPU tests serially through `game run cover-metal`
  (see `scripts/metal-cover.sh`). Never run concurrent GPU test suites on a
  shared machine.
