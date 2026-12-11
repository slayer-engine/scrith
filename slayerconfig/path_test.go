package slayerconfig

import "testing"

// TestPathUnderTestNamesNoFile
//
//	tests: Path, Read
//	behaviour: under test with SLAYER_CONFIG unset there is no file, so a test never reads the runner's settings
//	added: 2026-12-10
func TestPathUnderTestNamesNoFile(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", "")
	path, err := Path()
	if err != nil || path != "" {
		t.Fatalf("Path() = %q, %v; want no file under test", path, err)
	}
	settings, found, err := Read()
	if err != nil || found {
		t.Fatalf("Read() found=%v err=%v; want no file", found, err)
	}
	if settings.IncomingDays != DefaultIncomingDays {
		t.Fatalf("IncomingDays = %d; want the default %d", settings.IncomingDays, DefaultIncomingDays)
	}
}

// TestPathOverrideStillWinsUnderTest
//
//	tests: Path
//	behaviour: an explicit SLAYER_CONFIG is still the path under test, so a test that writes a file reads it
//	anti-test of: TestPathUnderTestNamesNoFile
//	added: 2026-12-10
func TestPathOverrideStillWinsUnderTest(t *testing.T) {
	want := t.TempDir() + "/config"
	t.Setenv("SLAYER_CONFIG", want)
	path, err := Path()
	if err != nil || path != want {
		t.Fatalf("Path() = %q, %v; want %q", path, err, want)
	}
}
