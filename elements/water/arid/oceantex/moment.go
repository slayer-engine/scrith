package oceantex

// Moment is all that decides how a sea stands at a time: the sea itself, the
// seed its waves are drawn from and the time. It is a key for keeping what is
// worked out of one. The sea's swell is held by what it says and not by where it
// is.
type Moment struct {
	sea     Sea
	swell   Swell
	swells  bool
	seed    uint64
	seconds float64
}

// MomentOf is the moment of a sea of a seed at a time in seconds.
func MomentOf(sea Sea, seed uint64, seconds float64) Moment {
	made := Moment{sea: sea, seed: seed, seconds: seconds}
	if sea.Swell != nil {
		made.swell, made.swells, made.sea.Swell = *sea.Swell, true, nil
	}
	return made
}
