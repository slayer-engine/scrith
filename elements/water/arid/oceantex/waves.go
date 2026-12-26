package oceantex

import (
	"errors"
	"math"
	"sync"
)

// drawnWaves is a sea's waves as they are drawn from its seed, before any
// time has turned them: a patch for each band of WaveCascades, and the slope
// variance each carries.
type drawnWaves struct {
	bands         []*patch
	along, across []float64
}

// drawWaves draws the waves of a sea, its bands side by side, each carrying
// the waves too short for the next larger one.
func drawWaves(sea Sea, seed uint64) (*drawnWaves, error) {
	count := len(cascadeExtents)
	waves := &drawnWaves{bands: make([]*patch, count),
		along: make([]float64, count), across: make([]float64, count)}
	problems := make([]error, count)
	var workers sync.WaitGroup
	for index := range cascadeExtents {
		workers.Go(func() {
			band, err := bandOf(sea, seed, index)
			if err != nil {
				problems[index] = err
				return
			}
			waves.bands[index] = band
			waves.along[index], waves.across[index] = band.resolved()
		})
	}
	workers.Wait()
	for _, err := range problems {
		if err != nil {
			return nil, err
		}
	}
	return waves, nil
}

// bandOf is one of a sea's patches, by its place among them, the longest
// first: the waves too short for the one before it, down to the shortest its
// own grid takes.
func bandOf(sea Sea, seed uint64, band int) (*patch, error) {
	from := 0.0
	if band > 0 {
		from = stopsAt(band - 1)
	}
	return newBand(sea, cascadeGrid, cascadeExtents[band], seed+uint64(band),
		from, stopsAt(band))
}

// stopsAt is the wave number, radians a metre, that one of a sea's patches
// stops short of: the cut's share of the most its grid can hold.
func stopsAt(band int) float64 {
	return cascadeCut * math.Pi / (cascadeExtents[band] / float64(cascadeGrid))
}

// at is the sea's patches at a moment.
func (waves *drawnWaves) at(seconds float64) *surface {
	made := &surface{}
	for index, field := range fieldsAt(waves.bands, seconds) {
		one := layer{field: field, texel: field.Extent / float64(field.N),
			gotAlong: waves.along[index], gotAcross: waves.across[index]}
		for _, height := range field.Height {
			one.reach = math.Max(one.reach, math.Abs(height))
		}
		made.layers = append(made.layers, one)
		made.reach += one.reach
	}
	return made
}

// cascades is a sea's patches as WaveCascades gives them, refused where any
// value of them is not finite.
func (s *surface) cascades() ([]WaveCascade, error) {
	whole := make([]bool, len(s.layers))
	var workers sync.WaitGroup
	for index, layer := range s.layers {
		workers.Go(func() { whole[index] = layer.field.finite() })
	}
	workers.Wait()
	result := make([]WaveCascade, len(s.layers))
	for index, layer := range s.layers {
		if !whole[index] {
			return nil, errors.New("oceantex: nonfinite wave field")
		}
		result[index] = WaveCascade{Field: layer.field, Reach: layer.reach,
			ResolvedAlong: layer.gotAlong, ResolvedAcross: layer.gotAcross}
	}
	return result, nil
}

// finite is whether every value of a field is a finite number.
func (f *Field) finite() bool {
	for _, values := range [fieldGrids][]float64{f.Height, f.SlopeX, f.SlopeY,
		f.PushX, f.PushY, f.StretchXX, f.StretchXY, f.StretchYY} {
		for _, value := range values {
			if !finite(value) {
				return false
			}
		}
	}
	return true
}
