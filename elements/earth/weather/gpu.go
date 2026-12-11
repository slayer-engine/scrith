//go:build darwin

package weather

//go:generate sh mocks/generate.sh

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/slayer-engine/scrith/metal"
)

//go:embed weather.metal
var kernels string

// Compute is the gpu session the weather's steps run on: metal's
// Session as an interface, so that a generated mock can make one of its
// calls fail.
type Compute interface {
	// Buffer is a new buffer of so many numbers, all zero.
	Buffer(count int) (metal.Buffer, error)
	// Dispatch adds a kernel to the batch over width by height threads.
	Dispatch(kernel string, width, height int, params []byte,
		buffers ...metal.Buffer) error
	// Grouped adds a kernel to the batch as height groups of width threads.
	Grouped(kernel string, width, height int, params []byte,
		buffers ...metal.Buffer) error
	// Commit runs the batch.
	Commit() error
	// Close gives the session's buffers back.
	Close()
}

// Opener opens a session from the weather's kernels: metal's
// OpenSession as an interface, so that a generated mock can say there
// is no device, or that the kernels do not compile.
type Opener interface {
	OpenSession(source string, kernels ...string) (*metal.Session, error)
}

// metalOpener opens sessions on metal itself.
type metalOpener struct{}

// OpenSession is metal.OpenSession.
func (metalOpener) OpenSession(source string,
	kernels ...string) (*metal.Session, error) {
	return metal.OpenSession(source, kernels...)
}

// a device is the weather's state on the gpu, in float32 on a sphere of
// radius one: each field, its stage and its change; the stream function
// and its wavenumbers; and the laplacians the fields are smoothed by.
type device struct {
	session                    Compute
	now, stage, change         [fields]metal.Buffer
	psi, modes, ahead, means   metal.Buffer
	thrice, twice, once, older metal.Buffer
}

// widest is the most cells a row may hold on the gpu: its kernels' own
// limit, in the threadgroup memory a row's transform uses.
const widest = 2048

// onDevice opens a session with the weather's kernels and its buffers.
func (made *Weather) onDevice() (*device, error) {
	return made.deviceFrom(metalOpener{})
}

// deviceFrom is onDevice with a session from an opener, which is
// refused for a row wider than the kernels hold before it is asked.
func (made *Weather) deviceFrom(open Opener) (*device, error) {
	if made.grid.across > widest {
		return nil, fmt.Errorf("the gpu holds rows of %d cells at most, "+
			"not %d", widest, made.grid.across)
	}
	session, err := opened(open)
	if err != nil {
		return nil, err
	}
	return made.deviceOn(session)
}

// deviceOn is the weather's buffers on a session, which is closed if
// any of them cannot be made.
func (made *Weather) deviceOn(session Compute) (*device, error) {
	var err error
	cells := made.grid.cells()
	on := &device{session: session}
	wanted := []*metal.Buffer{&on.psi, &on.ahead, &on.thrice, &on.twice,
		&on.once, &on.older, &on.means}
	for f := range fields {
		wanted = append(wanted, &on.now[f], &on.stage[f], &on.change[f])
	}
	for _, into := range wanted {
		if *into, err = session.Buffer(cells); err != nil {
			session.Close()
			return nil, err
		}
	}
	if on.modes, err = session.Buffer(2 * cells); err != nil {
		session.Close()
		return nil, err
	}
	return on, nil
}

// opened is a session with the weather's kernels from an opener; a
// machine with no metal device is ErrNoGPU.
func opened(open Opener) (Compute, error) {
	session, err := open.OpenSession(kernels, "laplacian", "tendency",
		"combine", "forward", "back", "sweep", "filter", "means")
	if errors.Is(err, metal.ErrNoDevice) {
		return nil, fmt.Errorf("%w: %w", ErrNoGPU, err)
	}
	if err != nil {
		return nil, err
	}
	return session, nil
}

// HasGPU is whether the weather's kernels open on this machine: a metal
// device, and the kernels compiled for it.
func HasGPU() bool { return opens(metalOpener{}) }

// opens is whether an opener gives a session, which it closes again.
func opens(open Opener) bool {
	session, err := opened(open)
	if err != nil {
		return false
	}
	session.Close()
	return true
}

// sky is the kernels' sky struct for a step and its weights, packed as
// weather.metal lays it out.
func (made *Weather) sky(step, keep, weigh float64) []byte {
	grid := made.grid
	r := grid.radius
	packed := binary.LittleEndian.AppendUint32(nil, uint32(grid.across))
	packed = binary.LittleEndian.AppendUint32(packed, uint32(grid.rows))
	packed = binary.LittleEndian.AppendUint32(packed,
		uint32(bits.TrailingZeros(uint(grid.across))))
	packed = binary.LittleEndian.AppendUint32(packed, 0)
	for _, value := range []float64{grid.limit, grid.rise(), grid.run(),
		made.spin, made.drag, made.relax,
		made.smoothed(4) / math.Pow(r, 8), made.smoothed(2) / math.Pow(r, 4),
		step, keep, weigh, math.Cos(filtered), upwelling, fresh} {
		packed = binary.LittleEndian.AppendUint32(packed,
			math.Float32bits(float32(value)))
	}
	return packed
}

// laplacian adds a laplacian of one buffer into another to the batch.
func (on *device) laplacian(made *Weather, params []byte, from,
	into metal.Buffer) error {
	return on.session.Dispatch("laplacian", made.grid.across,
		made.grid.rows, params, from, into)
}

// stream adds the stream function of a vorticity to the batch: each row
// forward, the sweep across the rows, each row back.
func (on *device) stream(made *Weather, params []byte,
	vorticity metal.Buffer) error {
	grid, s := made.grid, on.session
	if err := s.Grouped("forward", grid.across/2, grid.rows, params,
		vorticity, on.modes); err != nil {
		return err
	}
	if err := s.Dispatch("sweep", grid.across, 1, params, on.modes,
		on.ahead); err != nil {
		return err
	}
	return s.Grouped("back", grid.across/2, grid.rows, params, on.modes,
		on.psi)
}

// stageOf adds to the batch one stage of the step: the change of the
// fields in from, and keep of the step's start and weigh of from
// carried on by it, written into into.
func (on *device) stageOf(made *Weather, from, into [fields]metal.Buffer,
	step, keep, weigh float64) error {
	grid := made.grid
	params := made.sky(step, keep, weigh)
	if err := on.stream(made, params, from[0]); err != nil {
		return err
	}
	for _, pair := range [][2]metal.Buffer{{from[0], on.thrice},
		{on.thrice, on.twice}, {on.twice, on.thrice},
		{from[1], on.once}, {from[2], on.older}} {
		if err := on.laplacian(made, params, pair[0], pair[1]); err != nil {
			return err
		}
	}
	if err := on.session.Grouped("means", grid.across/2, grid.rows, params,
		from[0], on.means); err != nil {
		return err
	}
	if err := on.session.Dispatch("tendency", grid.across, grid.rows,
		params, on.psi, from[0], from[1], from[2], on.thrice, on.once,
		on.older, on.means, on.change[0], on.change[1],
		on.change[2]); err != nil {
		return err
	}
	for f := range fields {
		if err := on.session.Dispatch("combine", grid.cells(), 1, params,
			on.now[f], from[f], on.change[f], into[f]); err != nil {
			return err
		}
	}
	return nil
}

// stepOn is Weather.step on the gpu: the three stages of shu and osher,
// the last written into the state, and the filter, as one batch.
func (on *device) stepOn(made *Weather, seconds float64) error {
	stages := []struct {
		from, into  [fields]metal.Buffer
		keep, weigh float64
	}{{on.now, on.stage, 0, 1},
		{on.stage, on.stage, 0.75, 0.25},
		{on.stage, on.now, 1.0 / 3, 2.0 / 3}}
	for _, one := range stages {
		err := on.stageOf(made, one.from, one.into, seconds, one.keep,
			one.weigh)
		if err != nil {
			return err
		}
	}
	params := made.sky(seconds, 0, 0)
	for f := range fields {
		err := on.session.Grouped("filter", made.grid.across/2,
			made.grid.rows, params, on.now[f])
		if err != nil {
			return err
		}
	}
	return on.session.Commit()
}

// RunOnGPU is Run on the gpu: the weather carried on until so many
// seconds have passed since it began, in float32, and how many steps it
// took. its storms are stamped and its next step measured on the cpu,
// in the memory the two share, between the gpu's steps.
func (made *Weather) RunOnGPU(until float64) (int, error) {
	on, err := made.onDevice()
	if err != nil {
		return 0, err
	}
	defer on.session.Close()
	return made.runOn(on, until)
}

// runOn is RunOnGPU on a device that is already open.
func (made *Weather) runOn(on *device, until float64) (int, error) {
	on.load(made)
	zeta, age := on.now[0].Numbers(), on.now[2].Numbers()
	add := func(k int, spin, core float64) {
		zeta[k] += float32(spin)
		age[k] *= float32(1 - core)
	}
	if made.next == 0 {
		made.next = made.stepFor()
	}
	taken := 0
	for made.clock < until {
		step := made.next
		if err := on.stepOn(made, step); err != nil {
			return taken, err
		}
		made.stir(step, add)
		made.clock += step
		taken++
		made.next = on.stepFor(made)
	}
	on.store(made)
	return taken, nil
}

// load copies the weather's fields onto the device.
func (on *device) load(made *Weather) {
	for f, field := range made.fields() {
		numbers := on.now[f].Numbers()
		for k, value := range field {
			numbers[k] = float32(value)
		}
	}
}

// store copies the device's fields back into the weather.
func (on *device) store(made *Weather) {
	for f, field := range made.fields() {
		for k, value := range on.now[f].Numbers() {
			field[k] = float64(value)
		}
	}
}

// stepFor is Weather.stepFor from the stream function the gpu last
// found, on a sphere of radius one, so its slopes are scaled by the
// radius back to metres a second.
func (on *device) stepFor(made *Weather) float64 {
	psi := make([]float64, made.grid.cells())
	for k, value := range on.psi.Numbers() {
		psi[k] = float64(value)
	}
	fastest := made.fastestIn(made.grid.walled(psi), made.grid.radius)
	if fastest == 0 {
		return longest
	}
	return math.Min(longest, courant*made.cell()/fastest)
}
