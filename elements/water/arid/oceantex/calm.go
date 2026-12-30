package oceantex

import "errors"

// A sea no wind raised and no swell reached is flat at every moment: its every
// wave has a height of nought, and every transform of them comes to nought. So
// none is made.

// Calm is whether a sea has no waves at all: no swell, and no wind or nowhere
// for one to have blown over.
func (s Sea) Calm() bool {
	return s.Swell == nil && (s.Wind <= 0 || s.Fetch <= 0)
}

// CalmCascades is a calm sea's patches at the moment seconds: flat water, with
// no push and no stretch said, so that nothing is carried. Their heights and
// slopes are nought, as those WaveCascades works out for such a sea are, though
// not always nought of the same sign. It refuses what WaveCascades does, and a
// sea with waves.
func CalmCascades(sea Sea, seconds float64) ([]WaveCascade, error) {
	if !finite(seconds) || seconds < 0 {
		return nil, errors.New("oceantex: invalid wave time")
	}
	if !sea.sound() || !sea.Calm() {
		return nil, errors.New("oceantex: invalid sea state")
	}
	made := make([]WaveCascade, len(cascadeExtents))
	for index, extent := range cascadeExtents {
		cells := cascadeGrid * cascadeGrid
		made[index].Field = &Field{N: cascadeGrid, Extent: extent,
			Height: make([]float64, cells), SlopeX: make([]float64, cells),
			SlopeY: make([]float64, cells)}
	}
	return made, nil
}
