# the mocks of the texture package's interfaces, made by uber's mockgen:
# Footprinted is a paint that is told what point and what pixel width it
# will be asked about and what it answers; Painter is what a tile is
# painted. Run from scrith/scene/texture.
go tool mockgen -destination mocks/footprinted.go -package mocks \
	github.com/slayer-engine/scrith/scene/texture Footprinted
go tool mockgen -destination mocks/painter.go -package mocks \
	github.com/slayer-engine/scrith/scene/texture Painter
