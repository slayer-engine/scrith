# the mock of titan's Provider, made by uber's mockgen: a map that is
# told what it will be asked and what it answers, so a shore can be
# tried against a map that fails.
go tool mockgen -destination mocks/provider.go -package mocks \
	github.com/slayer-engine/scrith/elements/earth/titan Provider
