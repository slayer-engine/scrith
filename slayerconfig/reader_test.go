package slayerconfig

import (
	"strings"
	"testing"
)

// TestNewReaderReadsTheFileAndTheEnvironmentOverrides
//
//	tests: NewReader
//	behaviour: the real reader answers from the settings file, and a variable of the setting's name wins over it
//	added: 2026-12-10
func TestNewReaderReadsTheFileAndTheEnvironmentOverrides(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "bands 64\n")
	reader := NewReader()
	if got, err := reader.Lookup("SLAYER_BANDS"); err != nil || got != "64" {
		t.Errorf("the file gave %q, %v; want 64", got, err)
	}
	t.Setenv("SLAYER_BANDS", "32")
	if got, err := reader.Lookup("SLAYER_BANDS"); err != nil || got != "32" {
		t.Errorf("the environment gave %q, %v; want 32", got, err)
	}
}

// TestNewReaderNamesNothingAndRefusesABadFile
//
//	tests: NewReader
//	behaviour: the real reader gives nothing for a setting nothing names, and an error naming the file when refused
//	anti-test of: TestNewReaderReadsTheFileAndTheEnvironmentOverrides
//	added: 2026-12-10
func TestNewReaderNamesNothingAndRefusesABadFile(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "bands 64\n")
	if got, err := NewReader().Lookup("SLAYER_BAND_AIM"); err != nil || got != "" {
		t.Errorf("an unnamed setting gave %q, %v", got, err)
	}
	path := settingsFile(t, "bogus-key 2\n")
	if _, err := NewReader().Lookup("SLAYER_BANDS"); err == nil ||
		!strings.Contains(err.Error(), path) {
		t.Errorf("a refused file gave %v; want an error naming %s", err, path)
	}
}
