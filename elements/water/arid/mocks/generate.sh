# the mocks of arid's two seams, made by uber's mockgen: a shaper that
# is told which of the shape package's calls fails, and a sea source that
# says its bands are none or its slope is not a number. run from the
# scrith module, as go generate does from arid.
cd "$(dirname "$0")/../../../.." &&
	go tool mockgen -source elements/water/arid/seams.go \
		-destination elements/water/arid/mocks/seams.go -package mocks
