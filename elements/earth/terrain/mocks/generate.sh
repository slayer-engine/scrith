# the mock of terrain's sizedFile, made by uber's mockgen: an opened file
# that is told what it will be asked and what it answers, so a raster can
# be read from a file that cannot say how big it is. Run from terrain's
# directory.
go tool mockgen -source raster.go -destination mocks/sized_file.go \
	-package mocks -mock_names sizedFile=SizedFile
