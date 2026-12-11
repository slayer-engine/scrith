#!/bin/sh
# The coverage of scrith's four Metal packages, the plain tier and the draw
# tier merged, so a statement either run covers counts. Each package is
# measured by its own tests only (no -coverpkg).
#
#   usage: sh scripts/metal-cover.sh [outdir]
#
# From scrith's top, with GOWORK and GAME_HOME set as for any game call and
# the signed game on the path. It prints every function under 100%, then
# each package's figure, then where the merged profile is. The draw tier
# runs on the gpu lane, one package at a time (-p 1), as the other draw
# tests do. Failing tests do not stop the measure: what they did not reach
# is what the figure says.
set -e
packages="./metal ./simulation/internal/metalfft ./simulation/internal/metalfield ./simulation/internal/metalwave"
out=${1:-$(mktemp -d)}
mkdir -p "$out/plain" "$out/draw"
# the plain tier: no tag
go test -count=1 -cover $packages -args -test.gocoverdir="$out/plain" || true
# the draw tier: on the gpu lane
game lane gpu -- go test -count=1 -tags draw -p 1 -timeout 30m -cover \
	$packages -args -test.gocoverdir="$out/draw" || true
go tool covdata textfmt -i="$out/plain,$out/draw" -o "$out/merged.txt"
go tool cover -func="$out/merged.txt" | awk '$NF != "100.0%"'
# each package's figure: statements covered over statements, from the
# profile's own lines (path:range statements count)
for package in $packages; do
	awk -v want="scrith/${package#./}" '
		NR > 1 {
			split($1, at, ":")
			directory = at[1]
			sub(/\/[^\/]*$/, "", directory)
			if (substr(directory, length(directory) - length(want) + 1) == want) {
				total += $2
				if ($3 > 0) { covered += $2 }
			}
		}
		END {
			if (total > 0) {
				printf "%s %.1f%% (%d of %d)\n", want, 100 * covered / total, covered, total
			}
		}' "$out/merged.txt"
done
echo "profile: $out/merged.txt"
