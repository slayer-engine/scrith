//go:build draw

package oceantex

import (
	"testing"
)

// TestDeepFloorIsNotLand
//
//	tests: Shore.Height
//	behaviour: the sea floor far from the wall is below the sea, not land
//	anti-test of: TestShoreIsTitansGround
//	added: 2026-12-10
func TestDeepFloorIsNotLand(t *testing.T) {
	shore := rampShore(t)
	if !(shore.Height(-280, 0) < 0 && shore.Height(50, 0) > 0) {
		t.Errorf("the floor is %g and the land %g", shore.Height(-280, 0), shore.Height(50, 0))
	}
}

// TestWavesInDeepWaterDoNotBreak
//
//	tests: Shore.foam
//	behaviour: a tall wave in twenty metres of water is not white
//	anti-test of: TestWavesShoalAndBreak
//	added: 2026-12-10
func TestWavesInDeepWaterDoNotBreak(t *testing.T) {
	shore := rampShore(t)
	sea, err := seaState(4).Raise(300e3, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	shore.meet(sea)
	if got := shore.foam(-280, 0, 1.0); got != 0 {
		t.Errorf("a wave in deep water is %g white", got)
	}
}

// TestShoreWithNoWallDoesNotMirror
//
//	tests: Shore.mirror
//	behaviour: a shore that was given no wall returns no mirror
//	anti-test of: TestWallMirrors
//	added: 2026-12-10
func TestShoreWithNoWallDoesNotMirror(t *testing.T) {
	if _, _, _, faces := rampShore(t).mirror(-3, 5); faces {
		t.Error("a shore with no wall mirrors")
	}
}

// TestViewOverOpenSeaIsNotRock
//
//	tests: View
//	behaviour: with no shore a view straight down is water, bluer than red
//	anti-test of: TestViewOfAShore
//	added: 2026-12-10
func TestViewOverOpenSeaIsNotRock(t *testing.T) {
	scene := Scene{Sea: north, Salinity: 35, Celsius: 15, Sun: Vec{-0.5, -0.3, 0.6}}
	picture, err := View(scene, Camera{Eye: Subspace{Origin: Vec{X: 60, Z: 80}},
		Lens: NewLens(200, Gauge{}, 0), Width: 8, Height: 8, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	var red, blue float64
	for _, pixel := range picture.Light {
		red, blue = red+pixel[0], blue+pixel[2]
	}
	if !(blue > red) {
		t.Errorf("open sea is red %g, blue %g", red, blue)
	}
}
