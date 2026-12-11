//go:build draw

package planet

import (
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestACoarserChartIsFurtherFromItsFace
//
//	tests: Chart.Within
//	behaviour: a chart of a coarser cell is further from its face
//	anti-test of: TestAChartIsItsFace
//	added: 2026-12-10
func TestACoarserChartIsFurtherFromItsFace(t *testing.T) {
	face, radius := chartFace(t)
	fine, _ := NewChart(face, radius, picked(t, "chart-fine-cell")*maths.Degree)
	coarse, _ := NewChart(face, radius, picked(t, "chart-coarse-cell")*maths.Degree)
	near, _ := apartOf(t, face, fine, radius)
	rough, _ := apartOf(t, face, coarse, radius)
	if !(rough > near) {
		t.Errorf("coarse %g, fine %g", rough, near)
	}
}

// TestAChartAskedByOneRayReadsTheSameLight
//
//	tests: Chart.Within
//	behaviour: one ray alone reads the light the first read of a fresh chart gave
//	anti-test of: TestAChartIsSafeForManyRays
//	added: 2026-12-10
func TestAChartAskedByOneRayReadsTheSameLight(t *testing.T) {
	face, radius := chartFace(t)
	cell := picked(t, "chart-rays-cell") * maths.Degree
	first, _ := NewChart(face, radius, cell)
	alone, _ := NewChart(face, radius, cell)
	point := face.ways.toward(picked(t, "chart-rays-down"),
		picked(t, "chart-rays-along")).Scale(radius)
	var group sync.WaitGroup
	group.Add(single)
	reader := &rayReader{t: t, face: face, chart: alone, radius: radius,
		point: point, want: first.Within(point, nothing), group: &group,
		draws: pickedCount(t, "chart-ray-draws")}
	reader.run()
	group.Wait()
}

// TestALaidFaceIsNotAnotherFace
//
//	tests: Face.Laid, Face.Within
//	behaviour: a face laid from one grid is not the face of another weather
//	anti-test of: TestALaidFaceIsTheFace
//	added: 2026-12-10
func TestALaidFaceIsNotAnotherFace(t *testing.T) {
	gridded := stormyBody(t, false).Flowing(newGrid(t))
	other := stormyBody(t, false).Flowing(realWeather(t))
	pole, star, eye := look(t, "laid pole"), look(t, "laid star"),
		look(t, "laid eye")
	exposure := picked(t, "laid-exposure")
	laid, ok := NewFace(gridded, pole, star, eye, wide(), exposure).Laid()
	if !ok {
		t.Fatal("the face was not laid")
	}
	elsewhere := NewFace(other, pole, star, eye, wide(), exposure)
	paint := &painter{laid: laid, floor: picked(t, "painter-floor")}
	latSeed, lonSeed := pickedSeed(t, "laid-lat-seed"), pickedSeed(t, "laid-lon-seed")
	for k := range pickedCount(t, "laid-points") {
		point := pointOf(gridded.Radius(), latSeed, lonSeed, k)
		if lightApart(paint.within(point, 0, whole), elsewhere.Within(point, 0)) > 0 {
			return
		}
	}
	t.Error("the laid face matched another weather's face everywhere")
}
