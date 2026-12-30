// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package thing_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// cast is the share of light a frosted surface's picked faces send on after
// shadowing, seen at a cosine to its normal: the mean over count faces,
// with no Fresnel.
func cast(frost, cosine float64, count int) float64 {
	surface := &thing.Material{Frost: frost}
	normal := maths.V(0, 1, 0)
	eye := maths.V(math.Sqrt(1-cosine*cosine), cosine, 0)
	var sum float64
	for sample := range count {
		face := surface.FrostFace(normal, eye,
			float64(sample)/float64(count),
			math.Mod(float64(sample)*.6180339887498949, 1))
		way := face.Scale(2 * eye.Dot(face)).Sub(eye)
		sum += surface.FrostShadow(way.Dot(normal))
	}
	return sum / float64(count)
}

// spread is the same share worked out from the highlight's own lobe: all
// the light a lamp of one in every way above the surface would send the
// eye, which is Microfacet summed over the hemisphere.
func spread(frost, cosine float64) float64 {
	const polar, round = 1500, 1500
	eye := maths.V(math.Sqrt(1-cosine*cosine), cosine, 0)
	var sum float64
	for i := range polar {
		tilt := (float64(i) + .5) / polar * math.Pi / 2
		for k := range round {
			turn := (float64(k) + .5) / round * 2 * math.Pi
			way := maths.V(math.Sin(tilt)*math.Cos(turn), math.Cos(tilt),
				math.Sin(tilt)*math.Sin(turn))
			half := way.Add(eye).Unit()
			sum += thing.Microfacet(half.Y, way.Y, cosine, frost*frost) *
				math.Sin(tilt)
		}
	}
	return sum * (math.Pi / 2 / polar) * (2 * math.Pi / round)
}

// TestFrostSpreadsAWindowAsSatinSpreadsALamp
//
//	tests: Material.FrostFace, Material.FrostShadow, Microfacet
//	behaviour: the faces send on, at each roughness and angle, what the highlight's lobe sums to
//	added: 2026-12-28
//
//	ft:id=thing.frost.spreads_as_the_highlight_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFrostSpreadsAWindowAsSatinSpreadsALamp(t *testing.T) {
	t.Parallel()
	for _, frost := range []float64{.3, .6, 1} {
		for _, cosine := range []float64{1, .7, .3, .1} {
			got := cast(frost, cosine, 40000)
			want := spread(frost, cosine)
			t.Logf("frost %v, cosine %v: %.4f, the lobe %.4f", frost,
				cosine, got, want)
			if math.Abs(got-want) > .004 {
				t.Errorf("frost %v at cosine %v: the faces send %.4f, the "+
					"lobe %.4f", frost, cosine, got, want)
			}
		}
	}
}

// TestAFrostedFaceNeverGivesBackMoreThanItGot
//
//	tests: Material.FrostFace, Material.FrostShadow
//	behaviour: no face is mirrored by more than one, at any roughness, angle or pick
//	added: 2026-12-28
//
//	ft:id=thing.frost.no_face_gives_back_more
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFrostedFaceNeverGivesBackMoreThanItGot(t *testing.T) {
	t.Parallel()
	normal := maths.V(.3, .8, -.5).Unit()
	side := normal.Cross(maths.V(0, 1, 0)).Unit()
	for _, frost := range []float64{1e-3, .3, .6, 1, 7} {
		surface := &thing.Material{Frost: frost}
		// from straight on, through grazing, to a normal that faces away
		for _, cosine := range []float64{1, .5, .01, 0, -.2} {
			eye := normal.Scale(cosine).Add(side.Scale(
				math.Sqrt(1 - cosine*cosine)))
			for i := range 64 {
				for k := range 64 {
					face := surface.FrostFace(normal, eye,
						float64(i)/63.0001, float64(k)/64)
					way := face.Scale(2 * eye.Dot(face)).Sub(eye)
					shadow := surface.FrostShadow(way.Dot(normal))
					if !(math.Abs(face.Len()-1) < 1e-9) ||
						!(face.Dot(normal) > 0) || !(shadow >= 0) ||
						!(shadow <= 1) {
						t.Fatalf("frost %v, cosine %v: face %v, shadow %v",
							frost, cosine, face, shadow)
					}
				}
			}
		}
	}
}

// TestASurfaceHardlyFrostedMirrorsByItsOwnNormal
//
//	tests: Material.FrostFace, Material.FrostShadow
//	behaviour: with next to no frost every face is the surface's normal and nothing is shadowed
//	added: 2026-12-28
//
//	ft:id=thing.frost.hardly_frosted_mirrors_by_its_normal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASurfaceHardlyFrostedMirrorsByItsOwnNormal(t *testing.T) {
	t.Parallel()
	surface := &thing.Material{Frost: 1e-4}
	for _, normal := range []maths.Vec{maths.V(0, 0, 1), maths.V(1, 0, 0),
		maths.V(.6, .8, 0)} {
		eye := normal.Add(maths.V(.1, -.2, .3)).Unit()
		face := surface.FrostFace(normal, eye, .37, .81)
		if face.Sub(normal).Len() > 1e-4 {
			t.Errorf("about %v the face is %v", normal, face)
		}
		if shadow := surface.FrostShadow(.5); shadow < 1-1e-9 {
			t.Errorf("it shadows: %v", shadow)
		}
	}
	for _, cosine := range []float64{0, -1, math.NaN()} {
		if shadow := surface.FrostShadow(cosine); shadow != 0 {
			t.Errorf("a way at %v leaves by %v", cosine, shadow)
		}
	}
}
