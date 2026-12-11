//go:build draw && darwin

package flow

import "testing"

// TestDeviceOpenerRefusesASourceTheDeviceCannotCompile
//
//	tests: deviceOpener.Session
//	behaviour: the default device refuses a source that is not Metal
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestDeviceOpenerRefusesASourceTheDeviceCannotCompile(test *testing.T) {
	session, err := (deviceOpener{}).Session("this is not a Metal source",
		"nothing")
	if err == nil || session != nil {
		test.Fatalf("Session gave (%v, %v)", session, err)
	}
}
