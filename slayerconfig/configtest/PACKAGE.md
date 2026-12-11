# slayerconfig/configtest

rg search terms: configtest, Isolate, SLAYER_CONFIG, test settings,
settings isolation, TestMain

**What it is.** Test helper that isolates package tests from the user's real
Slayer settings file (`~/.config/slayer/config`) by pointing `SLAYER_CONFIG`
at a nonexistent path in a temporary directory for the duration of `TestMain`.

**Where it sits.** Imported by test suites across `scrith` and sibling
`slayer-engine` modules. Leans only on the Go standard library; its `mocks`
subpackage holds generated mocks for its own tests.

**Start reading at.** `configtest.go`.
