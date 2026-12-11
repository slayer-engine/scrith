package slayerconfig

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// companionFolder points SLAYER_CONFIG at a file named config in a new
// folder, which holds no file yet, and gives the folder, where a
// companion may be written beside it.
func companionFolder(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	t.Setenv("SLAYER_CONFIG", filepath.Join(folder, "config"))
	return folder
}

// writeCompanion writes a companion file of the given name and text.
func writeCompanion(t *testing.T, folder, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(text),
		0o600); err != nil {
		t.Fatal(err)
	}
}

// captureStandardError sends what the program writes to standard error
// into a pipe, and gives a function that stops the capture and returns
// what was written.
func captureStandardError(t *testing.T) func() string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stderr
	os.Stderr = writer
	t.Cleanup(func() { os.Stderr = saved })
	return func() string {
		os.Stderr = saved
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		text, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
}

// TestRenderPreferencesAreReadFromTheCompanion
//
//	tests: ReadRenderPreferences
//	behaviour: the render companion beside the config names the CPU workers
//	added: 2026-12-10
func TestRenderPreferencesAreReadFromTheCompanion(t *testing.T) {
	folder := companionFolder(t)
	writeCompanion(t, folder, RenderPreferencesFile, "render-cpu-workers 4\n")
	got, err := ReadRenderPreferences()
	if err != nil || got.CPUWorkers != "4" {
		t.Fatalf("the companion gave %+v, %v; want 4 workers", got, err)
	}
}

// TestRenderPreferencesWithNoCompanionAreEmpty
//
//	tests: ReadRenderPreferences
//	behaviour: no companion file, or no config path at all, leaves the preferences empty
//	anti-test of: TestRenderPreferencesAreReadFromTheCompanion
//	added: 2026-12-10
func TestRenderPreferencesWithNoCompanionAreEmpty(t *testing.T) {
	companionFolder(t)
	if got, err := ReadRenderPreferences(); err != nil || got.CPUWorkers != "" {
		t.Errorf("no companion gave %+v, %v", got, err)
	}
	t.Setenv("SLAYER_CONFIG", "")
	if got, err := ReadRenderPreferences(); err != nil || got.CPUWorkers != "" {
		t.Errorf("no config path gave %+v, %v", got, err)
	}
}

// TestARenderCompanionThatCannotBeReadIsRefused
//
//	tests: ReadRenderPreferences
//	behaviour: a companion with an unknown key, a folder in its place, or a relative config path is an error
//	anti-test of: TestRenderPreferencesAreReadFromTheCompanion
//	added: 2026-12-10
func TestARenderCompanionThatCannotBeReadIsRefused(t *testing.T) {
	folder := companionFolder(t)
	writeCompanion(t, folder, RenderPreferencesFile, "bogus-key 2\n")
	if _, err := ReadRenderPreferences(); err == nil ||
		!strings.Contains(err.Error(), "bogus-key") {
		t.Errorf("an unknown key gave %v; want one naming it", err)
	}
	other := companionFolder(t)
	if err := os.Mkdir(filepath.Join(other, RenderPreferencesFile),
		0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRenderPreferences(); err == nil {
		t.Error("a folder in the companion's place was read")
	}
	t.Setenv("SLAYER_CONFIG", "relative/config")
	if _, err := ReadRenderPreferences(); err == nil {
		t.Error("a relative config path was accepted")
	}
}

// TestANativeCompanionThatCannotBeReadIsRefused
//
//	tests: ReadNative
//	behaviour: a folder in the companion's place, or a relative config path, is an error
//	anti-test of: TestNativeModelCompanionOverridesOnlyNativeKeys
//	added: 2026-12-10
func TestANativeCompanionThatCannotBeReadIsRefused(t *testing.T) {
	folder := companionFolder(t)
	if err := os.Mkdir(filepath.Join(folder, NativeModelFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadNative(Settings{}); err == nil {
		t.Error("a folder in the companion's place was read")
	}
	t.Setenv("SLAYER_CONFIG", "relative/config")
	if _, err := ReadNative(Settings{}); err == nil {
		t.Error("a relative config path was accepted")
	}
}

// TestNativeWithNoCompanionLeavesTheSettingsAsTheyAre
//
//	tests: ReadNative
//	behaviour: with no companion beside the config the settings come back unchanged
//	anti-test of: TestNativeModelCompanionOverridesOnlyNativeKeys
//	added: 2026-12-10
func TestNativeWithNoCompanionLeavesTheSettingsAsTheyAre(t *testing.T) {
	companionFolder(t)
	given := Settings{RashPlannerMode: "auto", Sets: "/srv/sets"}
	got, err := ReadNative(given)
	if err != nil || got.RashPlannerMode != "auto" || got.Sets != "/srv/sets" {
		t.Errorf("no companion changed the settings to %+v, %v", got, err)
	}
}

// TestASettingsFileThatCannotBeReadIsRefused
//
//	tests: Read
//	behaviour: a folder where the file should be is an error, and a file is not said to exist
//	anti-test of: TestNoFileIsTheDefault
//	added: 2026-12-10
func TestASettingsFileThatCannotBeReadIsRefused(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", t.TempDir())
	_, found, err := Read()
	if err == nil || found {
		t.Errorf("a folder read as %v, %v; want an error and no file", found, err)
	}
}

// TestARefusedFileIsSaidOnceOnStandardError
//
//	tests: LookupEnv
//	behaviour: a refused file is said on standard error once however often it is asked
//	added: 2026-12-10
func TestARefusedFileIsSaidOnceOnStandardError(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "bogus-key 2\n")
	finish := captureStandardError(t)
	for range 3 {
		if _, set := LookupEnv("SLAYER_BANDS"); set {
			t.Fatal("a refused file gave a setting")
		}
	}
	said := finish()
	if strings.Count(said, "bogus-key") != 1 {
		t.Errorf("standard error said %q; want the refusal once", said)
	}
}

// TestAnotherRefusedFileIsSaidAgain
//
//	tests: LookupEnv
//	behaviour: a different refused file is said again, once for each file
//	anti-test of: TestARefusedFileIsSaidOnceOnStandardError
//	added: 2026-12-10
func TestAnotherRefusedFileIsSaidAgain(t *testing.T) {
	unsetAll(t)
	finish := captureStandardError(t)
	settingsFile(t, "first-bogus 2\n")
	LookupEnv("SLAYER_BANDS")
	settingsFile(t, "second-bogus 2\n")
	LookupEnv("SLAYER_BANDS")
	LookupEnv("SLAYER_BANDS")
	said := finish()
	if strings.Count(said, "first-bogus") != 1 ||
		strings.Count(said, "second-bogus") != 1 {
		t.Errorf("standard error said %q; want each refusal once", said)
	}
}
