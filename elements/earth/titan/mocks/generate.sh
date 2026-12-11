# the mock of titan's Provider, made by uber's mockgen: a map that is told
# what it will be asked and what it answers, so a test can give titan a map
# that is flat, slanted, patchy, holed or failing. Run from titan's directory.
go tool mockgen -source titan.go -destination mocks/provider.go \
	-package mocks -write_package_comment=false
