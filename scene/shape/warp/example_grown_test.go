package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// This is the antler of doc/warp-mechanical-and-organic.md.

// branch is a round rod along a line, as thick as it's told to be at each end.
func branch(line *warp.Curve, thick, thin float64) (warp.Solid, error) {
	return warp.NewProfileSweep(warp.ProfileSweepSpec{
		Curve:        line,
		StartProfile: warp.RoundedRect{HalfWidth: thick, HalfHeight: thick, CornerRadius: thick},
		EndProfile:   warp.RoundedRect{HalfWidth: thin, HalfHeight: thin, CornerRadius: thin},
	})
}

// branches is an antler in five pieces: the beam, and the four tines that set off from it.
func branches() (warp.Solid, []warp.Solid, error) {
	along, err := warp.NewCurve([]warp.Knot{ // back, up, and forward again
		{Point: maths.V(0, 0, 0), Tangent: maths.V(-0.18, 0.36, 0.08)},
		{Point: maths.V(-0.13, 0.42, 0.06), Tangent: maths.V(0.06, 0.42, 0)},
		{Point: maths.V(0.08, 0.80, 0.01), Tangent: maths.V(0.32, 0.24, -0.08)},
	}, maths.ZAxis)
	if err != nil {
		return nil, nil, err
	}
	beam, err := branch(along, 0.027, 0.006)
	if err != nil {
		return nil, nil, err
	}
	var tines []warp.Solid
	for _, next := range []struct {
		from, thick     float64 // how far up the beam it sets off, and how thick it is there
		setsOff, to, in maths.Vec
	}{
		{0.05, 0.011, maths.V(0.30, -0.02, 0.06), maths.V(0.25, 0.16, 0.07), maths.V(0.04, 0.28, 0)},
		{0.17, 0.010, maths.V(0.26, 0.04, 0.08), maths.V(0.15, 0.36, 0.11), maths.V(0.02, 0.26, 0)},
		{0.47, 0.009, maths.V(0.26, 0.10, 0.06), maths.V(0.13, 0.68, 0.10), maths.V(0.02, 0.26, 0)},
		{0.72, 0.008, maths.V(-0.08, 0.24, 0.04), maths.V(-0.08, 0.98, 0.05), maths.V(0.08, 0.20, 0)},
	} {
		start, err := along.AtLength(next.from) // on the beam's own line, so well inside it
		if err != nil {
			return nil, nil, err
		}
		line, err := warp.NewCurve([]warp.Knot{
			{Point: start.Origin, Tangent: next.setsOff}, {Point: next.to, Tangent: next.in},
		}, maths.ZAxis)
		if err != nil {
			return nil, nil, err
		}
		tine, err := branch(line, next.thick, 0.0025)
		if err != nil {
			return nil, nil, err
		}
		tines = append(tines, tine)
	}
	return beam, tines, nil
}

// antler is the five of them grown together.
func antler() (warp.Solid, error) {
	grown, tines, err := branches()
	if err != nil {
		return nil, err
	}
	for _, tine := range tines {
		grown, err = warp.NewSmoothUnion(grown, tine, 0.020)
		if err != nil {
			return nil, err
		}
	}
	return grown, nil
}

func Example_grown() {
	grown, err := antler()
	if err != nil {
		log.Fatal(err)
	}
	beam, tines, err := branches()
	if err != nil {
		log.Fatal(err)
	}
	put, err := warp.NewUnion(beam, tines[2])
	if err != nil {
		log.Fatal(err)
	}
	fork := maths.V(-0.114, 0.443, 0.075) // in the fork, where the third tine leaves the beam
	fmt.Printf("put together: %+.1f mm\n", put.Distance(fork)*1000)
	fmt.Printf("melted: %+.1f mm\n", grown.Distance(fork)*1000)
	// Output:
	// put together: +3.4 mm
	// melted: -1.5 mm
}
