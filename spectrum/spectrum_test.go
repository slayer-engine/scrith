package spectrum

import (
	"bytes"
	"math"
	"testing"
)

// TestASpectrumsBytesAreItsNumbersInOrder
//
//	tests: Spectrum.Bytes
//	behaviour: one spectrum said in two orders gives one byte string, two bytes' worth for each nanometre
//	added: 2026-12-07
func TestASpectrumsBytesAreItsNumbersInOrder(t *testing.T) {
	one := Spectrum{500: 1, 400: 2}
	if !bytes.Equal(one.Bytes(), Spectrum{400: 2, 500: 1}.Bytes()) {
		t.Fatal("one spectrum said two ways gave two byte strings")
	}
	if len(one.Bytes()) != 2*2*float64Bytes {
		have := len(one.Bytes())
		t.Fatalf("%d bytes for two nanometres", have)
	}
}

// TestSpectraOneBitApartAreOtherBytes
//
//	tests: Spectrum.Bytes
//	behaviour: spectra one bit, one nanometre or one empty entry apart give other byte strings
//	anti-test of: TestASpectrumsBytesAreItsNumbersInOrder
//	added: 2026-12-07
func TestSpectraOneBitApartAreOtherBytes(t *testing.T) {
	one := Spectrum{500: 1}
	for _, other := range []Spectrum{{500: math.Nextafter(1, 2)},
		{501: 1}, {500: 1, 600: 0}} {
		if bytes.Equal(one.Bytes(), other.Bytes()) {
			t.Errorf("%v gave the bytes of %v", other, one)
		}
	}
}
