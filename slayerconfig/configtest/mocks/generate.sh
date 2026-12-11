# the mocks of configtest's Failer and Runner, made by uber's mockgen: a
# test that is told what it will be asked and is seen to fail or not, and
# a run of the tests that is seen to run or not.
go tool mockgen -destination mocks/failer.go -package mocks \
	github.com/slayer-engine/scrith/slayerconfig/configtest Failer
go tool mockgen -destination mocks/runner.go -package mocks \
	github.com/slayer-engine/scrith/slayerconfig/configtest Runner
