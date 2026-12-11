# the mock of hexes.Tiling, made by uber's mockgen: a tiling that is told
# which tile it names and how far from an edge a point is, so a test can
# work a line's width by hand. Run from scrith/maths/hexes.
go tool mockgen -destination mocks/tiling.go -package mocks \
	github.com/slayer-engine/scrith/maths/hexes Tiling
