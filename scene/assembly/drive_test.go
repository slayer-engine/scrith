// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assembly

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// TestGadgetMechanismDriveUsesEpochAndSignedRatios
//
//	tests: Spin.At
//	behaviour: joints turn from the drive's epoch, one at ratio -0.5 going backwards at half the rate
//	ft:id=scene.assembly.drive.gadget_mechanism_drive_uses_epoch_and_signed_ratios
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestGadgetMechanismDriveUsesEpochAndSignedRatios(t *testing.T) {
	drive := Drive{Hertz: 1, PhaseDeg: 40, EpochMS: 400}
	first := Spin{Drive: drive, Ratio: 1, PhaseDeg: -40}
	second := Spin{Drive: drive, Ratio: -0.5, PhaseDeg: 20}
	epoch := 400 * time.Millisecond
	target := epoch + 250*time.Millisecond
	for _, at := range []time.Duration{target, epoch, epoch - 90*time.Millisecond, target} {
		want := 2 * math.Pi * (at - epoch).Seconds()
		for _, check := range []struct {
			joint Spin
			angle float64
		}{{first, want}, {second, -want / 2}} {
			axis := maths.Rotation(maths.ZAxis, check.angle).Out(maths.XAxis)
			if after := check.joint.At(at).Orientation.X; after.Sub(axis).Len() > 1e-12 {
				t.Fatalf("joint at %v: got %v, want %v", at, after, axis)
			}
		}
	}
}

// TestGadgetMechanismSliderCrankClosesAcrossSceneTime
//
//	tests: SliderCrank.Validate, SliderCrank.Pins
//	behaviour: at every time the crank keeps its throw, the rod its length and the piston its bore line
//	ft:id=scene.assembly.drive.gadget_mechanism_slider_crank_closes_across_scene_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestGadgetMechanismSliderCrankClosesAcrossSceneTime(t *testing.T) {
	link := SliderCrank{
		Drive:  Drive{Hertz: 1.3, EpochMS: 310},
		ThrowM: .045, LengthM: .128, PhaseDeg: 12, BoreDeg: -60,
	}
	if err := link.Validate(); err != nil {
		t.Fatal(err)
	}
	perp := maths.Rotation(maths.ZAxis, link.BoreDeg*maths.Degree).Out(maths.XAxis)
	for phase := -64; phase <= 64; phase++ {
		at := time.Duration(phase) * 17 * time.Millisecond
		big, small := link.Pins(at)
		if math.Abs(big.Len()-link.ThrowM) > 1e-12 ||
			math.Abs(small.Sub(big).Len()-link.LengthM) > 1e-12 ||
			math.Abs(small.Dot(perp)) > 1e-12 {
			t.Fatalf("open kinematic loop at %v: %v, %v", at, big, small)
		}
	}
}
