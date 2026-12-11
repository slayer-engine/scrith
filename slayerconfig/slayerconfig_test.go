package slayerconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// settingsFile points SLAYER_CONFIG at a file holding text, and gives its
// path.
func settingsFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	return path
}

// TestIncomingDaysFromTheFile
//
//	tests: Read
//	behaviour: the file's incoming-days is read, and a file that does not name the key leaves the default
//	added: 2026-12-10
func TestIncomingDaysFromTheFile(t *testing.T) {
	settingsFile(t, "incoming-days 3\n")
	if got, _, err := Read(); err != nil || got.IncomingDays != 3 {
		t.Errorf("incoming-days is %d, %v; want 3", got.IncomingDays, err)
	}
	settingsFile(t, "shelf /somewhere\n")
	if got, _, err := Read(); err != nil ||
		got.IncomingDays != DefaultIncomingDays {
		t.Errorf("incoming-days is %d, %v; want the default",
			got.IncomingDays, err)
	}
}

// TestNoFileIsTheDefault
//
//	tests: Read
//	behaviour: no file at all is no error, is not found, and leaves the default incoming-days
//	anti-test of: TestIncomingDaysFromTheFile
//	added: 2026-12-10
func TestNoFileIsTheDefault(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", filepath.Join(t.TempDir(), "absent"))
	got, found, err := Read()
	if err != nil || found || got.IncomingDays != DefaultIncomingDays {
		t.Errorf("got %d, %v, %v", got.IncomingDays, found, err)
	}
}

// TestBadIncomingDaysRefused
//
//	tests: Read
//	behaviour: zero, a negative number, a word, a fraction and a misspelt key are each refused, naming the file
//	anti-test of: TestIncomingDaysFromTheFile
//	added: 2026-12-10
func TestBadIncomingDaysRefused(t *testing.T) {
	for _, text := range []string{"incoming-days 0\n", "incoming-days -2\n",
		"incoming-days soon\n", "incoming-days 7.5\n", "incoming_dayz 7\n"} {
		path := settingsFile(t, text)
		if _, _, err := Read(); err == nil ||
			!strings.Contains(err.Error(), path) {
			t.Errorf("%q: error is %v; want one naming %s", text, err, path)
		}
	}
}

// TestRashCrushConfigIsReadFromTheFile
//
//	tests: Read
//	behaviour: the rash-crush-config path in the file is read, and the file is found
//	added: 2026-12-10
func TestRashCrushConfigIsReadFromTheFile(t *testing.T) {
	settingsFile(t, "rash-crush-config /somewhere/crush.json\n")
	got, found, err := Read()
	if err != nil || !found || got.RashCrushConfig != "/somewhere/crush.json" {
		t.Errorf("got %+v, %v, %v", got, found, err)
	}
}

// TestRashCheckpointsAreReadInTheOrderTheyAreWritten
//
//	tests: Read
//	behaviour: rash-checkpoint lines are read in the order they are written
//	added: 2026-12-10
func TestRashCheckpointsAreReadInTheOrderTheyAreWritten(t *testing.T) {
	settingsFile(t, "rash-checkpoint /models/b.yaml\n"+
		"rash-checkpoint /models/a.yaml\n")
	got, _, err := Read()
	if err != nil || len(got.RashCheckpoints) != 2 ||
		got.RashCheckpoints[0].Path != "/models/b.yaml" ||
		got.RashCheckpoints[1].Path != "/models/a.yaml" {
		t.Errorf("got %+v, %v", got.RashCheckpoints, err)
	}
}

// TestNoRashCheckpointLineLeavesNoCheckpoints
//
//	tests: Read
//	behaviour: a file with no rash-checkpoint line leaves no checkpoints
//	anti-test of: TestRashCheckpointsAreReadInTheOrderTheyAreWritten
//	added: 2026-12-10
func TestNoRashCheckpointLineLeavesNoCheckpoints(t *testing.T) {
	settingsFile(t, "rash-crush-config /somewhere/crush.json\n")
	got, _, err := Read()
	if err != nil || len(got.RashCheckpoints) != 0 {
		t.Errorf("got %+v, %v", got.RashCheckpoints, err)
	}
}

// TestARelativeCheckpointPathIsRefusedWithTheFileAndLine
//
//	tests: Read
//	behaviour: the same two checkpoint lines with the second relative are refused, naming the file and line two
//	anti-test of: TestRashCheckpointsAreReadInTheOrderTheyAreWritten
//	added: 2026-12-10
func TestARelativeCheckpointPathIsRefusedWithTheFileAndLine(t *testing.T) {
	path := settingsFile(t, "rash-checkpoint /models/a.yaml\n"+
		"rash-checkpoint models/b.yaml\n")
	_, _, err := Read()
	if err == nil || !strings.Contains(err.Error(), path+":2:") ||
		!strings.Contains(err.Error(), "rash-checkpoint") ||
		!strings.Contains(err.Error(), "models/b.yaml") {
		t.Errorf("got %v, want a refusal naming %s line 2", err, path)
	}
}

// TestACheckpointLineOfTheWrongShapeIsRefused
//
//	tests: Read
//	behaviour: a checkpoint line with no path or with two is refused
//	anti-test of: TestRashCheckpointsAreReadInTheOrderTheyAreWritten
//	added: 2026-12-10
func TestACheckpointLineOfTheWrongShapeIsRefused(t *testing.T) {
	for _, text := range []string{"rash-checkpoint\n",
		"rash-checkpoint /models/a.yaml /models/b.yaml\n"} {
		settingsFile(t, text)
		if _, _, err := Read(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

// TestDispatchTiersAndLogAreReadFromTheFile
//
//	tests: Read
//	behaviour: a dispatch log and a dispatch tier with its model, from and kinds lines are read
//	added: 2026-12-10
func TestDispatchTiersAndLogAreReadFromTheFile(t *testing.T) {
	settingsFile(t, "dispatch-log /somewhere/decisions.jsonl\n"+
		"dispatch-tier low\n  model ollama small-model\n  from 0\n"+
		"  kinds film camera\n")
	got, _, err := Read()
	if err != nil || got.DispatchLog != "/somewhere/decisions.jsonl" ||
		len(got.DispatchTiers) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	tier := got.DispatchTiers[0]
	if tier.Name != "low" || len(tier.Model) != 2 ||
		tier.Model[1] != "small-model" || len(tier.Kinds) != 2 {
		t.Errorf("the tier read is %+v", tier)
	}
}

// TestADispatchTierWithAWrongLineRefusesTheFile
//
//	tests: Read
//	behaviour: a tier with a short model, a from that is not a number, an unknown line or no name refuses the file
//	anti-test of: TestDispatchTiersAndLogAreReadFromTheFile
//	added: 2026-12-10
func TestADispatchTierWithAWrongLineRefusesTheFile(t *testing.T) {
	for _, text := range []string{
		"dispatch-tier low\n  model ollama\n",
		"dispatch-tier low\n  from many\n",
		"dispatch-tier low\n  colour red\n",
		"dispatch-tier\n  from 0\n",
	} {
		settingsFile(t, text)
		if _, _, err := Read(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

// TestAKeyNobodyKnowsRefusesTheFile
//
//	tests: Read
//	behaviour: a key the settings do not have refuses the file
//	anti-test of: TestRashCrushConfigIsReadFromTheFile
//	added: 2026-12-10
func TestAKeyNobodyKnowsRefusesTheFile(t *testing.T) {
	settingsFile(t, "no-such-key 1\n")
	if _, _, err := Read(); err == nil {
		t.Error("an unknown key was accepted")
	}
}

// TestAFileWithNoCrushConfigLineLeavesItEmpty
//
//	tests: Read
//	behaviour: a file that does not name rash-crush-config leaves it empty, and is found and not refused
//	anti-test of: TestRashCrushConfigIsReadFromTheFile
//	added: 2026-12-10
func TestAFileWithNoCrushConfigLineLeavesItEmpty(t *testing.T) {
	settingsFile(t, "shelf /somewhere\n")
	got, found, err := Read()
	if err != nil || !found || got.RashCrushConfig != "" {
		t.Errorf("got %+v, %v, %v", got, found, err)
	}
}

// TestTheQueueTheFileNamesIsFound
//
//	tests: Lookup
//	behaviour: the file's queue is SLAYER_QUEUE when the environment lacks it, and the environment is left alone
//	added: 2026-12-10
func TestTheQueueTheFileNamesIsFound(t *testing.T) {
	settingsFile(t, "queue /shared/queue\ncache /shared/cache\n")
	t.Setenv("SLAYER_QUEUE", "restored after the test")
	if err := os.Unsetenv("SLAYER_QUEUE"); err != nil {
		t.Fatal(err)
	}
	got, err := Lookup("SLAYER_QUEUE")
	if err != nil || got != "/shared/queue" {
		t.Errorf("queue is %q, %v", got, err)
	}
	if _, set := os.LookupEnv("SLAYER_QUEUE"); set {
		t.Error("the queue was copied into the environment")
	}
}

// TestAVariableAlreadySetWinsOverTheFile
//
//	tests: Lookup
//	behaviour: a variable already set, even to the empty string, wins over the file
//	anti-test of: TestTheQueueTheFileNamesIsFound
//	added: 2026-12-10
func TestAVariableAlreadySetWinsOverTheFile(t *testing.T) {
	settingsFile(t, "queue /shared/queue\nrenders /shared/renders\n")
	t.Setenv("SLAYER_QUEUE", "")
	t.Setenv("SLAYER_RENDERS", "/mine/renders")
	queue, _ := Lookup("SLAYER_QUEUE")
	renders, _ := Lookup("SLAYER_RENDERS")
	if queue != "" || renders != "/mine/renders" {
		t.Errorf("queue %q, renders %q", queue, renders)
	}
}

// TestVariablesNameEachPathSetting
//
//	tests: Settings.Variables
//	behaviour: every variable slayer reads from the file is in the one list, in its order, the queue among them
//	added: 2026-12-10
func TestVariablesNameEachPathSetting(t *testing.T) {
	var names []string
	for _, variable := range (Settings{Queue: "/q"}).Variables() {
		names = append(names, variable.Name)
	}
	want := "SLAYER_SHELF SLAYER_CACHE SLAYER_RENDERS SLAYER_TEAM " +
		"SLAYER_DATA SLAYER_SETS SLAYER_QUEUE SLAYER_AZAZEL_CPU_JOBS " +
		"SLAYER_BANDS SLAYER_BAND_AIM SLAYER_STARS SLAYER_MARBLE " +
		"AZAZEL_STATS_INTERVAL_SECONDS AZAZEL_STATS_BARKEEP " +
		"AZAZEL_STATS_BARKEEP_KIND AZAZEL_STATS_VENDETTA_CLIENT " +
		"AZAZEL_STATS_VENDETTA_ROOM AZAZEL_STATS_VENDETTA_AS " +
		"SLAYER_METRICS_ADDR SLAYER_PPROF_ADDR SLAYER_SCROOGE"
	if strings.Join(names, " ") != want {
		t.Errorf("variables are %v", names)
	}
}

// TestAzazelCPUJobsBecomesItsVariable
//
//	tests: Lookup, Settings.Variables
//	behaviour: the azazel-cpu-jobs ceiling in the file is read as SLAYER_AZAZEL_CPU_JOBS
//	added: 2026-12-10
func TestAzazelCPUJobsBecomesItsVariable(t *testing.T) {
	settingsFile(t, "azazel-cpu-jobs 24\n")
	t.Setenv("SLAYER_AZAZEL_CPU_JOBS", "restored after the test")
	if err := os.Unsetenv("SLAYER_AZAZEL_CPU_JOBS"); err != nil {
		t.Fatal(err)
	}
	if got, err := Lookup("SLAYER_AZAZEL_CPU_JOBS"); err != nil || got != "24" {
		t.Errorf("ceiling is %q, %v", got, err)
	}
}

// TestABadAzazelCPUJobsIsRefused
//
//	tests: Read, Settings.Variables
//	behaviour: a negative ceiling or a word is refused naming the file, and no line exports nothing
//	anti-test of: TestAzazelCPUJobsBecomesItsVariable
//	added: 2026-12-10
func TestABadAzazelCPUJobsIsRefused(t *testing.T) {
	for _, text := range []string{"azazel-cpu-jobs -1\n", "azazel-cpu-jobs many\n"} {
		path := settingsFile(t, text)
		if _, _, err := Read(); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%q: error is %v", text, err)
		}
	}
	for _, variable := range (Settings{}).Variables() {
		if variable.Name == "SLAYER_AZAZEL_CPU_JOBS" && variable.Value != "" {
			t.Errorf("an unset ceiling became %q", variable.Value)
		}
	}
}

// TestRashOllamaContextIsATokenCount
//
//	tests: Read
//	behaviour: rash-ollama-context is read as a token count, and a negative one is refused
//	added: 2026-12-10
func TestRashOllamaContextIsATokenCount(t *testing.T) {
	settingsFile(t, "rash-ollama-context 65536\n")
	settings, _, err := Read()
	if err != nil || settings.RashOllamaContext != 65536 {
		t.Fatalf("configured context: %d, %v", settings.RashOllamaContext, err)
	}
	settingsFile(t, "rash-ollama-context -4\n")
	if _, _, err = Read(); err == nil {
		t.Fatal("negative context accepted")
	}
}

// TestAssetsIsReadFromTheFile
//
//	tests: Read
//	behaviour: the assets key is the path it names, and no environment variable carries it
//	added: 2026-12-10
func TestAssetsIsReadFromTheFile(t *testing.T) {
	settingsFile(t, "assets /srv/roots/assets\n")
	got, found, err := Read()
	if err != nil || !found || got.Assets != "/srv/roots/assets" {
		t.Errorf("got %q, %v, %v", got.Assets, found, err)
	}
	for _, variable := range got.Variables() {
		if strings.Contains(variable.Value, "/srv/roots/assets") {
			t.Errorf("%s carries the assets path", variable.Name)
		}
	}
}

// TestNoAssetsLineLeavesItEmpty
//
//	tests: Read
//	behaviour: a file that does not name the assets key leaves it empty, and is not refused for that
//	anti-test of: TestAssetsIsReadFromTheFile
//	added: 2026-12-10
func TestNoAssetsLineLeavesItEmpty(t *testing.T) {
	settingsFile(t, "sets /srv/roots/sets\n")
	got, _, err := Read()
	if err != nil || got.Assets != "" {
		t.Errorf("got %q, %v", got.Assets, err)
	}
}

// TestAWrongAssetsLineIsRefused
//
//	tests: Read
//	behaviour: a relative path, no path and two paths are each refused, the relative one naming the file
//	anti-test of: TestAssetsIsReadFromTheFile
//	added: 2026-12-10
func TestAWrongAssetsLineIsRefused(t *testing.T) {
	path := settingsFile(t, "assets assets/checkout\n")
	if _, _, err := Read(); err == nil || !strings.Contains(err.Error(), path) ||
		!strings.Contains(err.Error(), "assets/checkout") {
		t.Errorf("a relative assets path: %v, want one naming %s", err, path)
	}
	for _, text := range []string{"assets\n", "assets /a /b\n"} {
		settingsFile(t, text)
		if _, _, err := Read(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

// TestARelativeConfigPathIsRefused
//
//	tests: Path
//	behaviour: a SLAYER_CONFIG that is not an absolute path is an error
//	anti-test of: TestPathOverrideStillWinsUnderTest
//	added: 2026-12-10
func TestARelativeConfigPathIsRefused(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", "relative/config")
	if _, err := Path(); err == nil {
		t.Error("a relative SLAYER_CONFIG was accepted")
	}
}
