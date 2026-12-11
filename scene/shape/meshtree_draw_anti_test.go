//go:build draw

package shape

import (
	"math/rand/v2"
	"testing"
)

// TestAReferenceMissingAFaceDisagreesWithTheTree
//
//	tests: Mesh.nearest
//	behaviour: asking every face but one finds a farther nearest than the tree does at the dropped face's middle
//	anti-test of: TestTheTreeFindsWhatEveryFaceFinds
//	added: 2026-12-10
func TestAReferenceMissingAFaceDisagreesWithTheTree(t *testing.T) {
	rng := rand.New(rand.NewPCG(10, 11))
	vs, fs := soup(rng, 200)
	full := made(t, vs, fs, nil, false)
	short := made(t, vs, fs[1:], nil, false)
	first := fs[0]
	middle := vs[first[0]].Add(vs[first[1]]).Add(vs[first[2]]).Scale(1.0 / 3)
	_, _, got := full.nearest(middle)
	if want := nearestOfAll(short, middle); !(want > got) {
		t.Errorf("without the face %v is no farther than with it, %v", want,
			got)
	}
}
