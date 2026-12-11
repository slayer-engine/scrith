//go:build draw && darwin

package spectral

import "testing"

// TestDeviceOpenerRefusesASourceTheDeviceCannotCompile
//
//	tests: deviceOpener.Session, deviceOpener.Probe
//	behaviour: the default device refuses a source that is not Metal, for a session and for a probe
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestDeviceOpenerRefusesASourceTheDeviceCannotCompile(test *testing.T) {
	const notMetal = "this is not a Metal source"
	if session, err := (deviceOpener{}).Session(notMetal, "nothing"); err == nil ||
		session != nil {
		test.Fatalf("Session gave (%v, %v)", session, err)
	}
	if probe, err := (deviceOpener{}).Probe(notMetal, "nothing"); err == nil ||
		probe != nil {
		test.Fatalf("Probe gave (%v, %v)", probe, err)
	}
}
