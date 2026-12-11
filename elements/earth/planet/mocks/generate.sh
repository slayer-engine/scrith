# the mocks of planet's Flow and GridFlow, made by uber's mockgen: weather
# that is told what it will be asked and what it answers, so a test can give
# a face weather that is still, sloped, fronted, recording or gridded. Run
# from scrith's directory.
go tool mockgen -destination elements/earth/planet/mocks/flow.go \
	-package mocks -write_package_comment=false \
	github.com/slayer-engine/scrith/elements/earth/planet Flow,GridFlow
