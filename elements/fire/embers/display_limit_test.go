package embers

import (
	"math"
	"testing"
)

// TestTerminalSpeedPutsEveryDisplayShellAtItsHeight
//
//	tests: terminalFor, DisplayShell
//	behaviour: across two to twelve inches the speed found puts the shell at its burst height at fuse end
//	added: 2026-12-10
//
// So the search never needs to refuse.
func TestTerminalSpeedPutsEveryDisplayShellAtItsHeight(t *testing.T) {
	for inches := 2.0; inches <= 12; inches += 0.5 {
		shell, err := DisplayShell(inches, 1)
		if err != nil {
			t.Fatal(inches, err)
		}
		height, _ := shell.rise(shell.Fuse.Seconds())
		if want := displayPerInch * inches; math.Abs(height-want) > 1e-6 {
			t.Errorf("a %v inch shell is %v m up at its fuse, want %v", inches, height, want)
		}
	}
}

// TestTerminalSpeedForAHeightPastTheLiftIsTheFastestAllowed
//
//	tests: terminalFor
//	behaviour: a height past what the lift reaches in no air finds no speed, and the search ends at the fastest
//	anti-test of: TestTerminalSpeedPutsEveryDisplayShellAtItsHeight
//	added: 2026-12-10
func TestTerminalSpeedForAHeightPastTheLiftIsTheFastestAllowed(t *testing.T) {
	shell := Shell{Lift: displayLift, Gravity: displayGravity, Fuse: seconds(3)}
	// With no air at all the shell is at 111.76*3 - 9.80665*9/2 metres at
	// three seconds, about 291.1; the air only lowers that.
	reach := displayLift*3 - displayGravity*9/2
	shell.Terminal = terminalFor(shell, 250)
	if height, _ := shell.rise(3); math.Abs(height-250) > 1e-6 {
		t.Errorf("the shell is %v m up at the end of its fuse, want 250", height)
	}
	if past := terminalFor(shell, reach+1); past < 1e5 {
		t.Errorf("a height past the lift found speed %v, want the fastest allowed", past)
	}
}
