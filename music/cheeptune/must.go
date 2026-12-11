package cheeptune

// ensure panics with the error it is given, and does nothing for none.
//
// It is for a thing that is true of everything this package compiles in or
// builds itself: a font in the binary, a score the sheet writes out of a
// note it knows is in range. A test holds that none of them fails. A document
// a person wrote never goes through it; that is read, and refused, with an
// error.
func ensure(err error) {
	if err != nil {
		panic(err)
	}
}

// must is the value, panicking as ensure does if there is an error with it.
func must[T any](value T, err error) T {
	ensure(err)
	return value
}
