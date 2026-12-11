# the mocks of the weather's gpu session and its opener, made by uber's
# mockgen: a session that is told what it will be asked and which call
# fails, and an opener that says there is no device. metal is the mac's,
# so the mocks are too.
go tool mockgen -destination mocks/compute.go -package mocks \
	-build_constraint darwin \
	github.com/slayer-engine/scrith/elements/earth/weather Compute,Opener
