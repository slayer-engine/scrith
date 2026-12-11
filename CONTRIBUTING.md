# Contributing to Scrith

Welcome. Scrith is the shared mathematical and physical foundation of the
[Slayer](https://github.com/slayer-engine/slayer) engine: local geometry,
materials, spectra, elements, simulations, Metal bindings, music clocks and
runtime infrastructure. You do not need to touch the whole repository to
improve one package.

## Get oriented

Start with [README.md](README.md) and [PACKAGES.md](PACKAGES.md) to find the
right package boundary before adding code. Every package carries a
`PACKAGE.md` describing what it owns, what it leans on and where to start
reading. If you work with a coding agent, also read [AGENTS.md](AGENTS.md),
[creating assets with Warp](doc/warp-authoring.md) and
[refining extant assets with Warp](doc/warp-refining-assets.md).

Keep reusable geometry, physics and numerical routines in Scrith. Authored
recipes and asset policy belong in
[Manufactory](https://github.com/slayer-engine/manufactory); scene staging,
backend dispatch and CLI commands belong in
[Slayer](https://github.com/slayer-engine/slayer).

Use the Go version in `go.mod` and a compatible Game setup. Work on a branch
and keep changes scoped enough to review. For a new physical or geometric
model, state its equations, source data, units, domain, tolerances and
refusals before adding a large exported surface.

## Provenance and units

Named physical constants, optical measurements and authored defaults need
clear provenance. Distinguish measured values, mathematical derivations and
picked thresholds beside their declarations (for example, `sources.yaml` in
`elements/water/arid/oceantex` or `research-derived-data.yml` in `research`).

Keep geometry in local coordinates, right-handed, metres, Y up and negative
Z forward unless a package explicitly documents its coordinate frame and
converts at its boundary. Validate invalid inputs, degeneracies and domain
violations at constructors; return no partially constructed success value.

## Develop with evidence

Write the behavioral test and its paired counterexample before or alongside
the implementation. Check against an independent expected result: an analytic
formula, a geometric invariant or a separately computed reference rather than
replaying the implementation's algorithm.

Every test in Scrith follows the paired header convention checked by
`go tool testaudit lint ./...`:

- Each test carries a structured comment header naming `tests:`, `behaviour:`
  (at most 100 characters) and `added: YYYY-MM-DD`.
- Positive tests are paired with an anti-test carrying `anti-test of: Name`
  that proves the guard or distinction can fail meaningfully.
- Interfaces at real consumer seams use pinned `mockgen` mocks registered in
  `.game5/runs/30-mocks.game` (`game run mocks`). Never replace real physics
  or numerical proofs with mocks.

Keep generated output deterministic from explicit inputs and seeds. Never let
wall-clock time or global random state affect geometry, noise or simulation
results.

Aim for complete statement coverage of changed Go code, and report the actual
scope. Go coverage does not instrument Metal shaders; run Metal checks and
coverage on the serialized GPU lane via `game run cover-metal` rather than in
parallel with other GPU jobs.

## Prepare the contribution

Before proposing a change, run the focused package tests, paired-test audit
and lint:

```sh
go test -race -cover -count=1 ./path/to/package/...
go tool testaudit lint ./path/to/package
game lint
```

Check `game run test-hot` when modifying shared base packages such as
`maths`, `mesh`, `scene/shape`, `scene/thing` or `scene/medium`.

Update `PACKAGE.md` and `PACKAGES.md` whenever you add a package or change a
public contract. Run `game sweep` before handing off a branch; publication
and release are separate maintainer steps.
