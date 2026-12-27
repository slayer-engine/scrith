//go:build draw && darwin

package metal

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/janearc/celestial/hole"
)

// A pinhole camera twelve mass units out. Each pixel records the entire
// ray after the same affine interval, before even the central ray falls in.
const rayGrid = `
kernel void rays(device float4 *out [[buffer(0)]],
 constant float &spin [[buffer(1)]], uint2 i [[thread_position_in_grid]],
 uint2 size [[threads_per_grid]]) {
 float2 uv=(float2(i)+0.5f)/float2(size)-0.5f;
 float4 x=float4(0,12,0,0), xe=0, pe=0;
 float4 p=kerr_arriving(x.yzw,float3(-1,uv),1,spin);
 for (int j=0;j<64;j++) kerr_step_held(x,p,xe,pe,1,spin,0.125f);
 uint slot=2*(i.y*size.x+i.x);
 out[slot]=x;
 out[slot+1]=p;
}
`

// gridRun sets up once so the benchmark measures only repeated draws.
func gridRun(t testing.TB, width int, spin float32) (*Session, Buffer, func()) {
	t.Helper()
	s, err := OpenSession(GeodesicLibrary()+rayGrid, "rays")
	if errors.Is(err, ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	out, err := s.Buffer(8 * width * width)
	if err != nil {
		t.Fatal(err)
	}
	params := binary.LittleEndian.AppendUint32(nil, math.Float32bits(spin))
	return s, out, func() {
		if err := s.Dispatch("rays", width, width, params, out); err != nil {
			t.Fatal(err)
		}
		if err := s.Commit(); err != nil {
			t.Fatal(err)
		}
	}
}

// BenchmarkRayGrid reports device time per 256-square image.
func BenchmarkRayGrid(b *testing.B) {
	for name, spin := range map[string]float32{"static": 0, "spinning": 0.75} {
		b.Run(name, func(b *testing.B) {
			s, _, draw := gridRun(b, 256, spin)
			draw()
			start := s.GPUTime()
			for b.Loop() {
				draw()
			}
			b.ReportMetric(float64(s.GPUTime()-start)/float64(b.N), "gpu-ns/frame")
		})
	}
}

// TestStaticRayGrid
//
//	tests: GeodesicLibrary
//	behaviour: a stationary hole bends a camera grid as in the double precision integrator
//	added: 2026-12-26
func TestStaticRayGrid(t *testing.T) { checkGrid(t, 0) }

// TestSpinRayGrid
//
//	tests: GeodesicLibrary
//	behaviour: nonzero spin retains the asymmetric motion of the rotating solution
//	anti-test of: TestStaticRayGrid
//	added: 2026-12-26
func TestSpinRayGrid(t *testing.T) { checkGrid(t, 0.75) }

// checkGrid compares all eight components, including the central ray.
func checkGrid(t *testing.T, spin float32) {
	const width = 17
	_, out, draw := gridRun(t, width, spin)
	draw()
	h, err := hole.NewHole(1, float64(spin))
	if err != nil {
		t.Fatal(err)
	}
	at := hole.NewVec3(12, 0, 0)
	frame := h.FrameOf(at, h.Static(at))
	offset := func(i int) float64 { return (float64(i)+0.5)/width - 0.5 }
	worst := 0.0
	for i := range width * width {
		dir := hole.NewVec3(-1, offset(i%width), offset(i/width))
		ray := h.Arriving(at, frame, dir)
		for range 64 {
			ray = h.Step(ray, 0.125)
		}
		for j, v := range []hole.Vec4{ray.Position(), ray.Momentum()} {
			for k, want := range []float64{v.Time(), v.AlongX(), v.AlongY(), v.AlongZ()} {
				got := out.Numbers()[8*i+4*j+k]
				worst = math.Max(worst, math.Abs(float64(got)-want))
			}
		}
	}
	t.Logf("maximum absolute error %g", worst)
	if !(worst < 0.000005) {
		t.Fatal("ray grid diverged")
	}
}
