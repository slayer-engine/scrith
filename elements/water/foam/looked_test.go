package foam

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// This file's tests hold the foam to the way it lay when it was looked at and
// found good. Nearly all it is made of was picked by eye, so no law says when it
// is wrong: whoever changes it has to look again, and then write down here what
// they saw. A film that is drawn half before a change and half after it would
// have its foam jump.

// drawnTo is how near the foam at a place has to be to what is written down.
const drawnTo = 1e-9

// TestTheLaceIsTheOneThatWasLookedAt
//
//	tests: Foam.Laced, Shown.pierced, patched, web, sway, drawn, Lace
//	behaviour: fresh foam and old show as they did, near by and from far off, in the colour that was measured
//	anti-test of: TestTheStreaksAreTheOnesThatWereLookedAt
//	added: 2026-12-24
func TestTheLaceIsTheOneThatWasLookedAt(t *testing.T) {
	fresh, old := Foam{Brief: 1.032, Lasting: 0.168}, Foam{Lasting: 0.5}
	for _, each := range []struct {
		lies               Foam
		east, south, width float64
		want               Shown
	}{
		{fresh, 3.21, 7.65, 0.01, Shown{0.0549652332, -0.4029274553,
			0.0041370518, 0.4096637168}},
		{fresh, -8.4, 1.9, 0.02, Shown{0.9219414164, 0.3152936671,
			-0.3518701201, 0.6724222431}},
		{fresh, -2.6, -61.2, 0.2, Shown{0.8876609558, 0.3395104822,
			0.3241460852, 0.8623825121}},
		{fresh, 0.37, 0.81, 0.4, Shown{0, 0.2124875722, -0.0616358152,
			0.1682435575}},
		{old, 40.7, -33.3, 0.05, Shown{0.8854646526, -0.0249979284,
			-0.0873442398, 0.6640441954}},
		{old, -2.6, -61.2, 0.2, Shown{0.1101399841, 0.1018531447,
			0.0972438255, 0.9922792901}}} {
		got := each.lies.Laced(each.east, each.south, each.width)
		near(t, "the share that is foam", got.Share, each.want.Share, drawnTo)
		near(t, "its lean east", got.East, each.want.East, drawnTo)
		near(t, "its lean south", got.South, each.want.South, drawnTo)
		near(t, "how pale the water is", got.Milky, each.want.Milky, drawnTo)
	}
	// here the second nearest middle is two cells off, a row or a column on,
	// and is not looked for: nor does a card look for it
	near(t, "a place with another a row on", web(413.6833, 195.8554, 7),
		0.9530530804, drawnTo)
	near(t, "a place with another a column on", web(1464.9517, -204.9812, 7),
		0.7517456345, drawnTo)
	if Reflectance != maths.RGB(0.52, 0.55, 0.56) {
		t.Errorf("foam sends back %v", Reflectance)
	}
}

// TestTheStreaksAreTheOnesThatWereLookedAt
//
//	tests: Sheet.Seen, Sheet.aside, Sheet.read, torn, Blown
//	behaviour: blown foam lies as it did, near by and from far off, on a sheet with foam here and there
//	anti-test of: TestTheLaceIsTheOneThatWasLookedAt
//	added: 2026-12-24
func TestTheStreaksAreTheOnesThatWereLookedAt(t *testing.T) {
	sheet, _ := strewnSheet()
	for _, each := range []struct {
		east, south, width float64
		want               Foam
	}{
		{12.3, -4.5, 0.001, Foam{1.4862389509, 0.4105898180}},
		{303.21, 7.65, 0.05, Foam{0.1934769548, 0.0614245283}},
		{-88.4, 1.9, 0.1, Foam{0.0118273653, 0.0499481492}},
		{40.7, -333.3, 0.2, Foam{0.6233192029, 0.1539158336}},
		{-2.6, -61.2, 0.25, Foam{0.5478907131, 0.1238162207}},
		{0.37, 0.81, 0.4, Foam{0.1705422825, 0.1082865839}},
		{155, 66, 0.9, Foam{0.0608723107, 0.0689479933}}} {
		nearFoam(t, "blown foam", sheet.Seen(each.east, each.south, blowing,
			each.width), each.want, drawnTo)
	}
}
