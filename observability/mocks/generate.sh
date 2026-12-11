# the mock of the summary's sink, made by uber's mockgen from the source
# because the interface is not exported; run from the scrith module.
go tool mockgen -source=observability/summary.go \
	-destination=observability/mocks/sink.go -package mocks
