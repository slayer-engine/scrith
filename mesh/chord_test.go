package mesh

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// metOn is where a ray from a point toward a direction first meets a
// mesh, or the test fails.
func metOn(t *testing.T, made *Mesh, from, toward maths.Vec) Met {
	t.Helper()
	met, found := made.Meet(maths.Ray{At: from, Dir: toward}, 0, 100)
	if !found {
		t.Fatalf("the ray from %v toward %v met nothing", from, toward)
	}
	return met
}

// TestInteriorChordCrossesACubeFaceToFace
//
//	tests: Mesh.InteriorChord
//	behaviour: from a hit on one face of a closed cube a chord runs straight across to the opposite face
//	added: 2026-12-10
func TestInteriorChordCrossesACubeFaceToFace(t *testing.T) {
	made := cube(t)
	across := maths.V(1, 0, 0)
	met := metOn(t, made, maths.V(-2, .1, .2), across)
	chord, ok := made.InteriorChord(ChordQuery{From: met, Toward: across, Limit: 10})
	if !ok {
		t.Fatal("no chord across the cube")
	}
	if math.Abs(chord.Exit.Along()-1) > 1e-12 || math.Abs(chord.Start.X+.5) > 1e-12 ||
		math.Abs(chord.End.X-.5) > 1e-12 || math.Abs(chord.End.Y-.1) > 1e-12 {
		t.Errorf("the chord runs %v to %v, %v long", chord.Start, chord.End, chord.Exit.Along())
	}
}

// TestInteriorChordsAcrossABallAreItsChords
//
//	tests: Mesh.InteriorChord
//	behaviour: from hits all round a ball, a chord straight in is as long as the ball is deep there
//	added: 2026-12-10
func TestInteriorChordsAcrossABallAreItsChords(t *testing.T) {
	made, _, _ := ball(t, 2)
	const around = 60
	missed := 0
	defer func() {
		if missed > around/10 {
			t.Errorf("%d of %d hits gave no chord", missed, around)
		}
	}()
	for step := range around {
		angle := 2 * math.Pi * float64(step) / around
		from := maths.V(3*math.Cos(angle), 3*math.Sin(angle), .37*float64(step%7-3)/3)
		inward := maths.V(0, 0, 0).Sub(from).Unit()
		met := metOn(t, made, from, inward)
		chord, ok := made.InteriorChord(ChordQuery{From: met, Toward: inward, Limit: 10})
		if !ok {
			missed++
			continue
		}
		if length := chord.End.Sub(chord.Start).Len(); length < 1.5 || length > 2.0001 {
			t.Fatalf("at step %d the chord is %v long across a unit ball", step, length)
		}
	}
}

// TestInteriorChordRefusesWhatIsNotAClearCrossing
//
//	tests: Mesh.InteriorChord
//	behaviour: an open mesh, a stray face, a bad direction or limit, or a start or exit on an edge give no chord
//	anti-test of: TestInteriorChordCrossesACubeFaceToFace
//	added: 2026-12-10
func TestInteriorChordRefusesWhatIsNotAClearCrossing(t *testing.T) {
	made := cube(t)
	across := maths.V(1, 0, 0)
	met := metOn(t, made, maths.V(-2, .1, .2), across)
	edge := metOn(t, made, maths.V(-2, -.5, .1), across)
	towardEdge := metOn(t, made, maths.V(-2, -.25, .125), across)
	query := func(from Met, toward maths.Vec, limit float64) ChordQuery {
		return ChordQuery{From: from, Toward: toward, Limit: limit}
	}
	stray := Met{face: 99, weights: met.weights}
	rows := map[string]ChordQuery{
		"a face past the mesh":       query(stray, across, 10),
		"a direction not a number":   query(met, maths.V(math.NaN(), 0, 0), 10),
		"a limit of nought":          query(met, across, 0),
		"a limit not a number":       query(met, across, math.NaN()),
		"a way out of the surface":   query(met, maths.V(-1, 0, 0), 10),
		"a limit short of the exit":  query(met, across, .5),
		"a limit under roundoff":     query(met, across, 1e-20),
		"a start on an edge":         query(edge, across, 10),
		"an exit on an edge of cube": query(towardEdge, maths.V(1, .75, 0), 10),
	}
	for name, ask := range rows {
		if _, ok := made.InteriorChord(ask); ok {
			t.Errorf("%s: a chord was found", name)
		}
	}
	sheet := mustMesh(t, []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)},
		[][triangleCorners]int{{0, 1, 2}}, nil, false)
	down := maths.V(0, 0, -1)
	onSheet := metOn(t, sheet, maths.V(.2, .2, 1), down)
	if _, ok := sheet.InteriorChord(query(onSheet, down, 10)); ok {
		t.Error("an open sheet has a chord")
	}
}
