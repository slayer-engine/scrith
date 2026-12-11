package slayerconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoSettingOutsideThePathsIsAVariable
//
//	tests: Settings.Variables
//	behaviour: a context, a day count and a dispatch log are not paths or machine values and give no variable
//	anti-test of: TestVariablesNameEachPathSetting
//	added: 2026-12-10
func TestNoSettingOutsideThePathsIsAVariable(t *testing.T) {
	settings := Settings{RashCrushConfig: "crush.json", RashOllamaContext: 4096,
		IncomingDays: 3, DispatchLog: "decisions.log"}
	for _, variable := range settings.Variables() {
		if strings.Contains(variable.Value, "crush.json") ||
			strings.Contains(variable.Value, "decisions.log") || variable.Value == "4096" {
			t.Errorf("%s carries %q, a setting that is no variable", variable.Name,
				variable.Value)
		}
	}
}

// TestNoRashOllamaContextLineLeavesItNought
//
//	tests: Read
//	behaviour: a file that does not name rash-ollama-context leaves it at nought, and is not refused
//	anti-test of: TestRashOllamaContextIsATokenCount
//	added: 2026-12-10
func TestNoRashOllamaContextLineLeavesItNought(t *testing.T) {
	settingsFile(t, "shelf /somewhere\n")
	got, _, err := Read()
	if err != nil || got.RashOllamaContext != 0 {
		t.Errorf("the context is %d, %v; want nought and no error",
			got.RashOllamaContext, err)
	}
}

// TestLookupKeepsWhatItReadForTheSamePath
//
//	tests: Lookup
//	behaviour: a file changed under the same SLAYER_CONFIG path is not read again, so a run sees one settings file
//	anti-test of: TestLookupReadsAnotherFileWhenThePathChanges
//	added: 2026-12-10
func TestLookupKeepsWhatItReadForTheSamePath(t *testing.T) {
	unsetAll(t)
	path := settingsFile(t, "bands 8\n")
	first, _ := Lookup("SLAYER_BANDS")
	if err := os.WriteFile(path, []byte("bands 16\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if second, _ := Lookup("SLAYER_BANDS"); first != "8" || second != "8" {
		t.Errorf("got %q then %q; want 8 then 8", first, second)
	}
}

// TestSettingsPathUnderAHomeIsItsConfigFile
//
//	tests: settingsPath
//	behaviour: with no override and no test the path is the config file in the home folder
//	added: 2026-12-10
func TestSettingsPathUnderAHomeIsItsConfigFile(t *testing.T) {
	folder := t.TempDir()
	home := func() (string, error) { return folder, nil }
	got, err := settingsPath("", false, home)
	if want := filepath.Join(folder, ".config", "slayer", "config"); err != nil || got != want {
		t.Errorf("the path is %q, %v", got, err)
	}
}

// TestSettingsPathWithNoHomeIsAnError
//
//	tests: settingsPath
//	behaviour: with no override and no home folder to be found the path is the home error
//	anti-test of: TestSettingsPathUnderAHomeIsItsConfigFile
//	added: 2026-12-10
func TestSettingsPathWithNoHomeIsAnError(t *testing.T) {
	missing := errors.New("no home")
	home := func() (string, error) { return "", missing }
	if got, err := settingsPath("", false, home); !errors.Is(err, missing) || got != "" {
		t.Errorf("the path is %q, %v; want none and the home error", got, err)
	}
}

// TestTheSettingsStructsMakeTheirSchemas
//
//	tests: mustSchema
//	behaviour: the settings, native companion and render preference structs each make a schema at start
//	added: 2026-12-10
func TestTheSettingsStructsMakeTheirSchemas(t *testing.T) {
	if settingsSchema == nil || nativeSchema == nil || renderSchema == nil {
		t.Error("a settings struct made no schema")
	}
}

// TestAStructPuzzlemouthRefusesStopsTheProgram
//
//	tests: mustSchema
//	behaviour: a type that is not a struct, which puzzlemouth refuses, stops the program saying why
//	anti-test of: TestTheSettingsStructsMakeTheirSchemas
//	added: 2026-12-10
func TestAStructPuzzlemouthRefusesStopsTheProgram(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a schema that could not be made did not stop the program")
		}
	}()
	mustSchema[int]()
}
