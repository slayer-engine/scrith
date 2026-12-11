# the mock of slayerconfig's Reader, made by uber's mockgen: a reader that
# is told which settings it will be asked for and what it answers.
go tool mockgen -destination mocks/reader.go -package mocks \
	github.com/slayer-engine/scrith/slayerconfig Reader
