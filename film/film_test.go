package film

import (
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

var up = maths.V(0, 1, 0)

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-12 }

// allowedImport is whether a file of film may import the path: the standard
// library, slayer's maths and extant kinds, celestial and libtheme; and
// from a test, film itself, its mocks and the library that drives them.
func allowedImport(file, path string) bool {
	switch {
	case !strings.Contains(path, "."): // standard library
		return true
	case strings.HasSuffix(file, "_test.go") &&
		(path == "github.com/slayer-engine/scrith/film" ||
			path == "github.com/slayer-engine/scrith/film/mocks" ||
			path == "go.uber.org/mock/gomock"):
		return true // external tests exercise this package's public API
	case path == "github.com/slayer-engine/scrith/maths":
		return true
	case path == "github.com/slayer-engine/scrith/trace/extant":
		return true
	case strings.HasPrefix(path, "github.com/janearc/celestial/"):
		return true
	case strings.HasPrefix(path, "github.com/janearc/libtheme-css/"):
		return true
	}
	return false
}

// TestFilmImportsOnlyOpticalDependenciesAndExtantKinds
//
//	tests: package
//	behaviour: film's files import only the standard library, slayer's maths and extant kinds, celestial, libtheme
//	added: 2026-12-06
func TestFilmImportsOnlyOpticalDependenciesAndExtantKinds(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil,
			parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range parsed.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if !allowedImport(f, path) {
				t.Errorf("%s imports %s", f, path)
			}
		}
	}
	if _, err := os.Stat("film.go"); err != nil {
		t.Fatal("the rule looked at nothing: ", err)
	}
}

// TestTheSunIsTheSameEverywhere
//
//	tests: Sun.Light
//	behaviour: a sun's light comes from its direction from infinitely far, the same at every point
//	added: 2026-11-01
func TestTheSunIsTheSameEverywhere(t *testing.T) {
	s := Sun{Toward: maths.V(0, 3, 0), Strength: maths.Grey(1.1)}
	for _, p := range []maths.Vec{{}, maths.V(100, 0, -40)} {
		toward, far, l := s.Light(p, up)
		if toward != up || !math.IsInf(far, 1) ||
			l != maths.Grey(1.1) {
			t.Errorf("at %v: %v, %v, %v", p, toward, far, l)
		}
	}
}

// TestASpotMakesAPool
//
//	tests: Spot.Light
//	behaviour: a spot is bright down its aim, falls off with the square of distance, and fades at its cone's edge
//	added: 2026-11-01
//
// A spot gives nothing past the edge of its cone.
func TestASpotMakesAPool(t *testing.T) {
	s := Spot{At: maths.V(0, 4, 0), Aim: maths.V(0, -1, 0),
		Strength: maths.Grey(16), Cone: 30 * maths.Degree,
		Soft: 10 * maths.Degree}
	light := func(p maths.Vec) float64 {
		_, _, l := s.Light(p, up)
		return l.R
	}
	toward, far, _ := s.Light(maths.V(0, 0, 0), up)
	if !toward.Near(up, 1e-12) || !near(far, 4) {
		t.Errorf("under the spot: toward %v, %v away", toward, far)
	}
	underSpot := maths.V(0, 0, 0)
	if !near(light(underSpot), 1) { // 16 over 4 squared
		t.Errorf("under the spot, %v", light(underSpot))
	}
	halfwayUp := maths.V(0, 2, 0)
	if !near(light(halfwayUp), 4) { // half as far, four times
		t.Errorf("halfway up, %v", light(halfwayUp))
	}
	edge := 4 * math.Tan(25*maths.Degree) // halfway through the soft
	if l := light(maths.V(edge, 0, 0)); !(l > 0 && l < 1) {
		t.Errorf("in the soft edge, %v", l)
	}
	pastEdge := 4 * math.Tan(31*maths.Degree)
	if l := light(maths.V(pastEdge, 0, 0)); l != 0 {
		t.Errorf("past the cone, %v", l)
	}
}

// TestAHardSpot
//
//	tests: Spot.Light
//	behaviour: a spot with no soft edge gives all its light to the cone and none past it
//	anti-test of: TestASpotsEdge
//	added: 2026-11-01
func TestAHardSpot(t *testing.T) {
	s := Spot{At: maths.V(0, 1, 0), Aim: maths.V(0, -1, 0),
		Strength: maths.Grey(1), Cone: 20 * maths.Degree}
	for _, c := range []struct {
		deg  float64
		want float64
	}{{19, 1}, {21, 0}} {
		x := math.Tan(c.deg * maths.Degree)
		_, d, l := s.Light(maths.V(x, 0, 0), up)
		if !near(l.R*d*d, c.want) {
			t.Errorf("%v degrees off: %v", c.deg, l.R*d*d)
		}
	}
}
