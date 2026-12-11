package maths_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestFresnelSharesByHand
//
//	tests: Fresnel
//	behaviour: the share for unpolarised light at an index of 1.33 is as worked by hand in fresnel.csv
//	added: 2026-11-14
//
// The cases are square on, at 45 degrees, by reciprocity, and total past the
// critical angle.
func TestFresnelSharesByHand(test *testing.T) {
	rows := read(test, fresnelFile)
	if len(rows) == nought {
		test.Fatal("there are no worked shares")
	}
	for _, row := range rows {
		got := maths.Fresnel(float(test, row, "cosine"), float(test, row, "index"))
		want, tolerance := float(test, row, "want"), float(test, row, "tolerance")
		if !(math.Abs(got-want) <= tolerance) {
			test.Errorf("%s: share %v, want %v", row["name"], got, want)
		}
	}
}

// TestFresnelClampsTheCosine
//
//	tests: Fresnel
//	behaviour: a cosine outside zero to one is held at the nearest end of it
//	anti-test of: TestFresnelSharesByHand
//	added: 2026-11-14
func TestFresnelClampsTheCosine(test *testing.T) {
	water := picked(test, "water-index")
	past, below := picked(test, "cosine-past-one"), picked(test, "cosine-below-zero")
	if got, want := maths.Fresnel(past, water), maths.Fresnel(unity, water); got != want {
		test.Errorf("a cosine of %v gives %v, want %v", past, got, want)
	}
	if got := maths.Fresnel(below, water); got != unity {
		test.Errorf("a cosine of %v gives %v, want 1", below, got)
	}
}

// TestFresnelIntoNoMediumIsNoNumber
//
//	tests: Fresnel
//	behaviour: an index of zero or less, no index, or an infinite index is no medium; its share is no number
//	added: 2026-11-14
//
// The share is no number at any cosine.
func TestFresnelIntoNoMediumIsNoNumber(test *testing.T) {
	rows := read(test, refusedIndexesFile)
	if len(rows) == nought {
		test.Fatal("there are no indexes to refuse")
	}
	for _, row := range rows {
		cosine, index := float(test, row, "cosine"), float(test, row, "index")
		if got := maths.Fresnel(cosine, index); !math.IsNaN(got) {
			test.Errorf("%s: share %v, want no number", row["name"], got)
		}
	}
}

// TestFresnelIntoAMediumIsAShare
//
//	tests: Fresnel
//	behaviour: at the cosines the refused indexes are asked at, a real medium gets a share from nought to one
//	anti-test of: TestFresnelIntoNoMediumIsNoNumber
//	added: 2026-11-14
//
// A Fresnel that is no number everywhere fails this.
func TestFresnelIntoAMediumIsAShare(test *testing.T) {
	water := picked(test, "water-index")
	for _, row := range read(test, refusedIndexesFile) {
		got := maths.Fresnel(float(test, row, "cosine"), water)
		if math.IsNaN(got) || got < nought || got > unity {
			test.Errorf("%s: into the water the share is %v", row["name"], got)
		}
	}
}
