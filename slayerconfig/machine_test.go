package slayerconfig

import (
	"os"
	"strings"
	"testing"
)

// machineText names every machine setting once.
const machineText = "bands 64\nband-aim 5s\ncheckout /srv/slayer\n" +
	"stars /data/stars\nmarble /data/marble\nstats-interval 120\n" +
	"stats-barkeep http://127.0.0.1:7000\nstats-barkeep-kind azazel\n" +
	"stats-vendetta-client /usr/local/bin/vendetta\n" +
	"stats-vendetta-room lodge\nstats-vendetta-as azazel\n"

// TestMachineSettingsAreReadFromTheFile
//
//	tests: Read
//	behaviour: the machine's keys, bands, band-aim, checkout, stars, marble and stats lines, are read from the file
//	added: 2026-12-10
func TestMachineSettingsAreReadFromTheFile(t *testing.T) {
	settingsFile(t, machineText)
	got, _, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	if got.Bands != 64 || got.BandAim != "5s" || got.Checkout != "/srv/slayer" ||
		got.Stars != "/data/stars" || got.Marble != "/data/marble" ||
		got.StatsInterval != 120 || got.StatsBarkeepKind != "azazel" ||
		got.StatsVendettaRoom != "lodge" || got.StatsVendettaAs != "azazel" ||
		got.StatsBarkeep != "http://127.0.0.1:7000" ||
		got.StatsVendettaClient != "/usr/local/bin/vendetta" {
		t.Errorf("got %+v", got)
	}
}

// TestMachineSettingsBecomeTheirVariables
//
//	tests: Settings.Variables
//	behaviour: the machine's values come out under the names the readers look for, but not checkout
//	added: 2026-12-10
//
// Checkout, which only slash reads, does not become a variable.
func TestMachineSettingsBecomeTheirVariables(t *testing.T) {
	settingsFile(t, machineText)
	got, _, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	named := make(map[string]string)
	for _, variable := range got.Variables() {
		named[variable.Name] = variable.Value
	}
	want := map[string]string{
		"SLAYER_BANDS": "64", "SLAYER_BAND_AIM": "5s",
		"SLAYER_STARS": "/data/stars", "SLAYER_MARBLE": "/data/marble",
		"AZAZEL_STATS_INTERVAL_SECONDS": "120",
		"AZAZEL_STATS_BARKEEP":          "http://127.0.0.1:7000",
		"AZAZEL_STATS_BARKEEP_KIND":     "azazel",
		"AZAZEL_STATS_VENDETTA_CLIENT":  "/usr/local/bin/vendetta",
		"AZAZEL_STATS_VENDETTA_ROOM":    "lodge",
		"AZAZEL_STATS_VENDETTA_AS":      "azazel",
	}
	for name, value := range want {
		if named[name] != value {
			t.Errorf("%s is %q; want %q", name, named[name], value)
		}
	}
	if _, found := named["SLAYER_CHECKOUT"]; found {
		t.Error("SLAYER_CHECKOUT is a variable; slash reads it itself")
	}
}

// TestAMachineVariableAlreadySetWinsOverTheFile
//
//	tests: Lookup
//	behaviour: a machine variable already set wins over the file, as the older keys do, and nothing is copied
//	anti-test of: TestMachineSettingsBecomeTheirVariables
//	added: 2026-12-10
//
// Nothing is copied into the environment.
func TestAMachineVariableAlreadySetWinsOverTheFile(t *testing.T) {
	settingsFile(t, machineText)
	t.Setenv("SLAYER_BANDS", "8")
	t.Setenv("AZAZEL_STATS_BARKEEP_KIND", "")
	t.Setenv("SLAYER_STARS", "/elsewhere")
	t.Setenv("SLAYER_BAND_AIM", "restored after the test")
	if err := os.Unsetenv("SLAYER_BAND_AIM"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"SLAYER_BANDS": "8", "AZAZEL_STATS_BARKEEP_KIND": "",
		"SLAYER_STARS": "/elsewhere", "SLAYER_BAND_AIM": "5s",
	} {
		if got, err := Lookup(name); err != nil || got != want {
			t.Errorf("%s is %q, %v; want %q", name, got, err, want)
		}
	}
	if _, set := os.LookupEnv("SLAYER_BAND_AIM"); set {
		t.Error("the file's band-aim was copied into the environment")
	}
}

// TestNoMachineLineLeavesThemEmpty
//
//	tests: Settings.Variables
//	behaviour: a file that names none of the machine's keys exports none of them
//	anti-test of: TestMachineSettingsAreReadFromTheFile
//	added: 2026-12-10
func TestNoMachineLineLeavesThemEmpty(t *testing.T) {
	settingsFile(t, "shelf /somewhere\n")
	got, _, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	for _, variable := range got.machineVariables() {
		if variable.Value != "" {
			t.Errorf("%s is %q; want empty", variable.Name, variable.Value)
		}
	}
	if got.Checkout != "" {
		t.Errorf("checkout is %q; want empty", got.Checkout)
	}
}

// TestAWrongMachineLineIsRefused
//
//	tests: Read
//	behaviour: a negative number, a word that is not a duration or a relative path is refused, naming the file
//	anti-test of: TestMachineSettingsAreReadFromTheFile
//	added: 2026-12-10
func TestAWrongMachineLineIsRefused(t *testing.T) {
	for _, text := range []string{"bands -1\n", "stats-interval -5\n",
		"band-aim soon\n", "checkout slayer\n", "stars data/stars\n",
		"marble blue\n", "stats-vendetta-client vendetta\n"} {
		path := settingsFile(t, text)
		if _, _, err := Read(); err == nil ||
			!strings.Contains(err.Error(), path) {
			t.Errorf("%q: error is %v; want one naming %s", text, err, path)
		}
	}
}
