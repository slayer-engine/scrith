//ninja:vow dojo rangeOf's refusal is reached only by ends libtheme never gives, so it is held from inside
package observer

import "testing"

// the ends the inside tests give a range: a short and a long, defined,
// and the two the other way round
const (
	short = 1 // defined: a short end
	long  = 2 // defined: a long end past it
)

// TestBackwardEndsHoldNothing
//
//	tests: rangeOf
//	behaviour: two ends the wrong way round give the zero range, which holds neither end
//	added: 2026-11-01
func TestBackwardEndsHoldNothing(t *testing.T) {
	if backwards := rangeOf(long, short); backwards.Holds(short) ||
		backwards.Holds(long) {
		t.Errorf("a range from %v back to %v holds a wavelength", long,
			short)
	}
}

// TestForwardEndsHoldTheirShortEnd
//
//	tests: rangeOf
//	behaviour: two ends the right way round are a range that holds its short end
//	anti-test of: TestBackwardEndsHoldNothing
//	added: 2026-11-01
func TestForwardEndsHoldTheirShortEnd(t *testing.T) {
	if !rangeOf(short, long).Holds(short) {
		t.Errorf("a range from %v to %v does not hold %v", short, long,
			short)
	}
}
