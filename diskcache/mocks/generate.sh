# the mock of a directory entry, made by uber's mockgen: a listing whose
# stat of one entry fails, with the real entry's name and type. Run from
# the scrith module.
go tool mockgen -destination diskcache/mocks/direntry.go -package mocks \
	io/fs DirEntry
