# the mocks the thing tests stand in with, made by uber's mockgen: a Motion
# that places by a function of time, and a Texture that paints by a function
# of the point. Run from scrith/scene/thing. The Shape the census cannot
# count is scene/shape/shapemock's.
go tool mockgen -destination mocks/motion.go -package mocks \
	github.com/slayer-engine/scrith/scene/thing Motion
go tool mockgen -destination mocks/texture.go -package mocks \
	github.com/slayer-engine/scrith/scene/texture Texture
