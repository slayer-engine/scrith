package slayerconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
)

// TestMain keeps every test here off the real settings file; each test
// that wants a file sets SLAYER_CONFIG itself.
func TestMain(m *testing.M) { os.Exit(configtest.Isolate(m)) }

// overrideCase is one setting that the file may name and a variable may
// override: the key and its line, the variable, and the file's and the
// environment's values.
type overrideCase struct {
	line     string
	variable string
	fromFile string
	fromEnv  string
}

// overrideCases are the settings the parts of the engine read through
// Find, Lookup, LookupEnv and Getenv: scrith's own, and each that azazel,
// ferruccio and slayer once read from an exported variable.
var overrideCases = []overrideCase{
	{"metrics-addr 127.0.0.1:9100\n", "SLAYER_METRICS_ADDR", "127.0.0.1:9100", "127.0.0.1:9200"},
	{"pprof-addr 127.0.0.1:6060\n", "SLAYER_PPROF_ADDR", "127.0.0.1:6060", "127.0.0.1:6061"},
	{"scrooge 1\n", "SLAYER_SCROOGE", "1", "0"},
	{"bands 64\n", "SLAYER_BANDS", "64", "32"},
	{"band-aim 5s\n", "SLAYER_BAND_AIM", "5s", "2s"},
	{"queue /srv/queue\n", "SLAYER_QUEUE", "/srv/queue", "/srv/other"},
	{"renders /srv/renders\n", "SLAYER_RENDERS", "/srv/renders", "/srv/more"},
	{"azazel-cpu-jobs 3\n", "SLAYER_AZAZEL_CPU_JOBS", "3", "5"},
	{"sets /srv/sets\n", "SLAYER_SETS", "/srv/sets", "/srv/sets2"},
	{"shelf /srv/shelf\n", "SLAYER_SHELF", "/srv/shelf", "/srv/shelf2"},
	{"cache /srv/cache\n", "SLAYER_CACHE", "/srv/cache", "/srv/cache2"},
	{"data /srv/data\n", "SLAYER_DATA", "/srv/data", "/srv/data2"},
	{"team nobody\n", "SLAYER_TEAM", "nobody", "somebody"},
	{"stars /srv/stars\n", "SLAYER_STARS", "/srv/stars", "/srv/stars2"},
	{"marble /srv/marble\n", "SLAYER_MARBLE", "/srv/marble", "/srv/marble2"},
	{"stats-interval 120\n", "AZAZEL_STATS_INTERVAL_SECONDS", "120", "60"},
	{"stats-barkeep http://127.0.0.1:7000\n", "AZAZEL_STATS_BARKEEP", "http://127.0.0.1:7000", "http://127.0.0.1:7001"},
	{"stats-barkeep-kind azazel\n", "AZAZEL_STATS_BARKEEP_KIND", "azazel", "other"},
	{"stats-vendetta-client /srv/vendetta\n", "AZAZEL_STATS_VENDETTA_CLIENT", "/srv/vendetta", "/srv/other"},
	{"stats-vendetta-room lodge\n", "AZAZEL_STATS_VENDETTA_ROOM", "lodge", "hall"},
	{"stats-vendetta-as azazel\n", "AZAZEL_STATS_VENDETTA_AS", "azazel", "azazel2"},
}

// unsetAll leaves none of the cases' variables in the environment for the
// test, and puts back whatever was there when it ends.
func unsetAll(t *testing.T) {
	t.Helper()
	for _, each := range overrideCases {
		t.Setenv(each.variable, "")
		if err := os.Unsetenv(each.variable); err != nil {
			t.Fatal(err)
		}
	}
}

// TestLookupReadsTheFileThenTheEnvironmentOverrides
//
//	tests: Lookup, Find, Getenv
//	behaviour: the file names a setting, and a variable of the same name wins over it, with the source told apart
//	added: 2026-12-10
func TestLookupReadsTheFileThenTheEnvironmentOverrides(t *testing.T) {
	unsetAll(t)
	for _, each := range overrideCases {
		settingsFile(t, each.line)
		got, err := Lookup(each.variable)
		if err != nil || got != each.fromFile {
			t.Errorf("%s: file gave %q, %v; want %q", each.variable, got,
				err, each.fromFile)
		}
		if got, source, _ := Find(each.variable); source != FromFile ||
			got != each.fromFile {
			t.Errorf("%s: source %v, value %q; want the file's",
				each.variable, source, got)
		}
		if got := Getenv(each.variable); got != each.fromFile {
			t.Errorf("%s: Getenv gave %q; want %q", each.variable, got,
				each.fromFile)
		}
		t.Setenv(each.variable, each.fromEnv)
		got, err = Lookup(each.variable)
		if err != nil || got != each.fromEnv {
			t.Errorf("%s: environment gave %q, %v; want %q", each.variable,
				got, err, each.fromEnv)
		}
		if _, source, _ := Find(each.variable); source != FromEnvironment {
			t.Errorf("%s: source %v; want the environment", each.variable,
				source)
		}
	}
}

// TestLookupOfAnUnnamedSettingIsEmpty
//
//	tests: Lookup, LookupEnv, Find
//	behaviour: a file that does not name a setting leaves it empty and unset; a variable set to empty still wins
//	anti-test of: TestLookupReadsTheFileThenTheEnvironmentOverrides
//	added: 2026-12-10
func TestLookupOfAnUnnamedSettingIsEmpty(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "incoming-days 3\n")
	for _, each := range overrideCases {
		got, err := Lookup(each.variable)
		if err != nil || got != "" {
			t.Errorf("%s is %q, %v; want empty", each.variable, got, err)
		}
		if _, set := LookupEnv(each.variable); set {
			t.Errorf("%s reads as set", each.variable)
		}
	}
	settingsFile(t, "scrooge 1\n")
	t.Setenv("SLAYER_SCROOGE", "")
	got, source, err := Find("SLAYER_SCROOGE")
	if err != nil || got != "" || source != FromEnvironment {
		t.Errorf("an empty variable gave %q, %v, %v; want the empty "+
			"override", got, source, err)
	}
}

// TestAMissingFileReadsAsNothingSet
//
//	tests: Check, Find
//	behaviour: a path with no file is no error and names nothing
//	anti-test of: TestARefusedFileSurfacesAnError
//	added: 2026-12-10
func TestAMissingFileReadsAsNothingSet(t *testing.T) {
	unsetAll(t)
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "absent"))
	if err := Check(); err != nil {
		t.Errorf("a missing file was refused: %v", err)
	}
	for _, each := range overrideCases {
		got, source, err := Find(each.variable)
		if err != nil || got != "" || source != Unset {
			t.Errorf("%s: %q, %v, %v; want empty, unset, no error",
				each.variable, got, source, err)
		}
	}
}

// TestARefusedFileSurfacesAnError
//
//	tests: Check, Lookup, Find, LookupEnv
//	behaviour: a file that exists and is refused is an error from every way of asking, naming the file and line
//	added: 2026-12-10
//
// The result is never an empty setting.
func TestARefusedFileSurfacesAnError(t *testing.T) {
	unsetAll(t)
	path := settingsFile(t, "bands 64\nbogus-key 2\n")
	for name, ask := range map[string]func() error{
		"Check":  Check,
		"Lookup": func() error { _, err := Lookup("SLAYER_BANDS"); return err },
		"Find":   func() error { _, _, err := Find("SLAYER_TEAM"); return err },
	} {
		err := ask()
		if err == nil || !strings.Contains(err.Error(), path) ||
			!strings.Contains(err.Error(), "bogus-key") {
			t.Errorf("%s: error is %v; want one naming %s and the line",
				name, err, path)
		}
	}
	if _, set := LookupEnv("SLAYER_BANDS"); set {
		t.Error("a refused file gave a setting through LookupEnv")
	}
}

// TestAnEnvironmentVariableNeedsNoFile
//
//	tests: Lookup
//	behaviour: a refused file does not stop a variable the environment holds, which never needed the file
//	anti-test of: TestARefusedFileSurfacesAnError
//	added: 2026-12-10
func TestAnEnvironmentVariableNeedsNoFile(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "bogus-key 2\n")
	t.Setenv("SLAYER_BANDS", "8")
	if got, err := Lookup("SLAYER_BANDS"); err != nil || got != "8" {
		t.Errorf("got %q, %v; want 8", got, err)
	}
}

// TestARelativeConfigPathIsAnError
//
//	tests: Lookup
//	behaviour: a SLAYER_CONFIG that is not absolute makes a lookup an error
//	anti-test of: TestLookupReadsTheFileThenTheEnvironmentOverrides
//	added: 2026-12-10
func TestARelativeConfigPathIsAnError(t *testing.T) {
	unsetAll(t)
	t.Setenv("SLAYER_CONFIG", "relative/config")
	if _, err := Lookup("SLAYER_BANDS"); err == nil {
		t.Error("a relative SLAYER_CONFIG was accepted")
	}
}

// TestLookupReadsAnotherFileWhenThePathChanges
//
//	tests: Lookup
//	behaviour: when SLAYER_CONFIG names another file the next lookup reads that one
//	added: 2026-12-10
func TestLookupReadsAnotherFileWhenThePathChanges(t *testing.T) {
	unsetAll(t)
	settingsFile(t, "bands 8\n")
	first, _ := Lookup("SLAYER_BANDS")
	settingsFile(t, "bands 16\n")
	if second, _ := Lookup("SLAYER_BANDS"); first != "8" || second != "16" {
		t.Errorf("got %q then %q; want 8 then 16", first, second)
	}
}

// TestAssetsEnvironmentOverridesTheFile
//
//	tests: Read
//	behaviour: SLAYER_ASSETS wins over the assets key, and a relative one is refused as the key is
//	added: 2026-12-10
func TestAssetsEnvironmentOverridesTheFile(t *testing.T) {
	settingsFile(t, "assets /srv/roots/assets\n")
	t.Setenv(AssetsVariable, "/srv/roots/other")
	got, _, err := Read()
	if err != nil || got.Assets != "/srv/roots/other" {
		t.Errorf("assets is %q, %v; want the variable's", got.Assets, err)
	}
	t.Setenv(AssetsVariable, "relative/assets")
	if _, _, err := Read(); err == nil {
		t.Error("a relative SLAYER_ASSETS was accepted")
	}
}

// TestAssetsWithoutTheVariableIsTheFiles
//
//	tests: Read
//	behaviour: with no SLAYER_ASSETS the file's assets stand
//	anti-test of: TestAssetsEnvironmentOverridesTheFile
//	added: 2026-12-10
func TestAssetsWithoutTheVariableIsTheFiles(t *testing.T) {
	settingsFile(t, "assets /srv/roots/assets\n")
	t.Setenv(AssetsVariable, "")
	got, _, err := Read()
	if err != nil || got.Assets != "/srv/roots/assets" {
		t.Errorf("assets is %q, %v", got.Assets, err)
	}
}

// TestTheNewKeysAreStillRefusedWhenMisspelled
//
//	tests: Read, Lookup
//	behaviour: a misspelt key beside the keys scrith owns is refused naming the file, and no lookup then answers
//	anti-test of: TestMachineSettingsAreReadFromTheFile
//	added: 2026-12-10
func TestTheNewKeysAreStillRefusedWhenMisspelled(t *testing.T) {
	for _, text := range []string{"metrics-address 1\n", "pprof 1\n",
		"scrooges 1\n", "metrics-addr 127.0.0.1:1\nbogus-key 2\n"} {
		unsetAll(t)
		path := settingsFile(t, text)
		_, _, err := Read()
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%q: error is %v; want one naming %s", text, err, path)
		}
		if _, err := Lookup("SLAYER_METRICS_ADDR"); err == nil {
			t.Errorf("%q: a refused file gave no error", text)
		}
	}
}
