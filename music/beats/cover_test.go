package beats_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/music/beats"
)

// writeGridFile writes text to a new file in dir and returns its path.
func writeGridFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// gridYAML is a valid grid file of two beats.
const gridYAML = "score:\n  audio: a.ogg\n  sha256: \"\"\n  duration: 4\n" +
	"  meter: 4\n  status: estimated\n  method: test\n  beats:\n" +
	"    times: [1, 1.5]\n    measured: [1, 0]\n"

// TestSettingsCheck
//
//	tests: Settings.Check
//	behaviour: tempo zero (estimate), 60 and 200 are accepted
//	added: 2026-11-18
func TestSettingsCheck(t *testing.T) {
	good := beats.Settings{Tempo: 120, Meter: 4, First: -1}
	for _, tempo := range []float64{0, 60, 200} {
		s := good
		s.Tempo = tempo
		if err := s.Check(); err != nil {
			t.Errorf("tempo %v: %v", tempo, err)
		}
	}
}

// TestSettingsCheckRefusals
//
//	tests: Settings.Check
//	behaviour: one value breaking each rule is refused
//	anti-test of: TestSettingsCheck
//	added: 2026-11-18
func TestSettingsCheckRefusals(t *testing.T) {
	good := beats.Settings{Tempo: 120, Meter: 4, First: -1}
	bad := map[string]func(*beats.Settings){
		"meter zero":      func(s *beats.Settings) { s.Meter = 0 },
		"meter too large": func(s *beats.Settings) { s.Meter = 33 },
		"tempo nan":       func(s *beats.Settings) { s.Tempo = math.NaN() },
		"tempo negative":  func(s *beats.Settings) { s.Tempo = -1 },
		"tempo too slow":  func(s *beats.Settings) { s.Tempo = 59 },
		"tempo too fast":  func(s *beats.Settings) { s.Tempo = 201 },
		"first infinite":  func(s *beats.Settings) { s.First = math.Inf(1) },
	}
	for name, mutate := range bad {
		s := good
		mutate(&s)
		if err := s.Check(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestDetectEstimatesTheTempoWhenAskedTo
//
//	tests: Detect
//	behaviour: with tempo zero a 120 beats a minute click track is found at half-second spacing
//	added: 2026-11-18
func TestDetectEstimatesTheTempoWhenAskedTo(t *testing.T) {
	grid, err := beats.Detect(clicks(), 1000,
		beats.Settings{Tempo: 0, Meter: 4, First: -1})
	if err != nil {
		t.Fatal(err)
	}
	times := grid.Score.Beats.Times
	if len(times) < 20 {
		t.Fatalf("only %d beats found", len(times))
	}
	for i := 1; i < len(times); i++ {
		if gap := times[i] - times[i-1]; math.Abs(gap-0.5) > 0.011 {
			t.Fatalf("gap %d is %v seconds, want 0.5", i, gap)
		}
	}
}

// TestDetectWithNoOnsetsAndNoTempoFindsNoRhythm
//
//	tests: Detect
//	behaviour: silence with an estimated tempo is refused for lack of evidence
//	anti-test of: TestDetectEstimatesTheTempoWhenAskedTo
//	added: 2026-11-18
func TestDetectWithNoOnsetsAndNoTempoFindsNoRhythm(t *testing.T) {
	_, err := beats.Detect(make([]float32, 4000), 1000,
		beats.Settings{Tempo: 0, Meter: 4, First: -1})
	if err == nil || !strings.Contains(err.Error(), "no rhythmic onset evidence") {
		t.Fatalf("err=%v", err)
	}
}

// TestDetectTrimsToTheFirstBeat
//
//	tests: Detect
//	behaviour: a First setting drops every beat before it
//	added: 2026-11-18
func TestDetectTrimsToTheFirstBeat(t *testing.T) {
	grid, err := beats.Detect(clicks(), 1000,
		beats.Settings{Tempo: 120, Meter: 4, First: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range grid.Score.Beats.Times {
		if at < 3-0.005 {
			t.Fatalf("beat at %v is before the chosen first beat 3", at)
		}
	}
	if grid.Score.Beats.Times[0] > 3.011 {
		t.Fatalf("first kept beat %v is not near 3", grid.Score.Beats.Times[0])
	}
}

// TestDetectRefusesAFirstBeatPastTheMusic
//
//	tests: Detect
//	behaviour: a First past the music leaves too few beats and is refused
//	anti-test of: TestDetectTrimsToTheFirstBeat
//	added: 2026-11-18
func TestDetectRefusesAFirstBeatPastTheMusic(t *testing.T) {
	_, err := beats.Detect(clicks(), 1000,
		beats.Settings{Tempo: 120, Meter: 4, First: 11.9})
	if err == nil || !strings.Contains(err.Error(), "two or more beats") {
		t.Fatalf("first past the music: %v", err)
	}
}

// TestDetectRefusesBadSound
//
//	tests: Detect
//	behaviour: each kind of bad recording and bad setting is refused
//	anti-test of: TestPulseTimes
//	added: 2026-11-18
func TestDetectRefusesBadSound(t *testing.T) {
	settings := beats.Settings{Tempo: 120, Meter: 4, First: -1}
	loud := clicks()
	loud[10] = 1.5
	notANumber := clicks()
	notANumber[10] = float32(math.NaN())
	cases := []struct {
		name    string
		samples []float32
		rate    int
		with    beats.Settings
	}{
		{"rate under 100", clicks(), 50, settings},
		{"rate not a multiple of 100", clicks(), 1050, settings},
		{"odd sample count", clicks()[:len(clicks())-1], 1000, settings},
		{"under a second", make([]float32, 1000), 1000, settings},
		{"sample over one", loud, 1000, settings},
		{"sample not a number", notANumber, 1000, settings},
		{"bad settings", clicks(), 1000, beats.Settings{Tempo: 120, Meter: 0}},
	}
	for _, tc := range cases {
		if _, err := beats.Detect(tc.samples, tc.rate, tc.with); err == nil {
			t.Errorf("%s: accepted", tc.name)
		}
	}
}

// goodGrid is a verified grid of three beats inside four seconds.
func goodGrid() *beats.Grid {
	return &beats.Grid{Score: beats.Score{Duration: 4, Meter: 4,
		Status: "verified", Beats: beats.Pulse{
			Times: []float64{1, 2, 3}, Measured: []int{1, 0, 1}}}}
}

// TestGridCheckAcceptsAGoodGrid
//
//	tests: Grid.Check
//	behaviour: a verified grid of three beats passes its check
//	added: 2026-12-10
func TestGridCheckAcceptsAGoodGrid(t *testing.T) {
	if err := goodGrid().Check(); err != nil {
		t.Fatalf("a good grid: %v", err)
	}
}

// TestGridCheckRefusals
//
//	tests: Grid.Check
//	behaviour: a grid that breaks each rule in turn, and a nil grid, is refused
//	anti-test of: TestGridCheckAcceptsAGoodGrid
//	added: 2026-11-18
func TestGridCheckRefusals(t *testing.T) {
	var none *beats.Grid
	if err := none.Check(); err == nil || !strings.Contains(err.Error(), "no grid") {
		t.Errorf("nil grid: %v", err)
	}
	cases := map[string]func(*beats.Grid){
		"duration zero":  func(g *beats.Grid) { g.Score.Duration = 0 },
		"duration nan":   func(g *beats.Grid) { g.Score.Duration = math.NaN() },
		"meter zero":     func(g *beats.Grid) { g.Score.Meter = 0 },
		"status unknown": func(g *beats.Grid) { g.Score.Status = "certain" },
		"one beat": func(g *beats.Grid) {
			g.Score.Beats = beats.Pulse{Times: []float64{1}, Measured: []int{1}}
		},
		"marks too few":   func(g *beats.Grid) { g.Score.Beats.Measured = []int{1, 1} },
		"negative time":   func(g *beats.Grid) { g.Score.Beats.Times[0] = -1 },
		"time not number": func(g *beats.Grid) { g.Score.Beats.Times[1] = math.NaN() },
		"reversed times": func(g *beats.Grid) {
			g.Score.Beats.Times[2] = 1.5
			g.Score.Beats.Times[1] = 2
		},
		"time at duration": func(g *beats.Grid) { g.Score.Beats.Times[2] = 4 },
		"mark of two":      func(g *beats.Grid) { g.Score.Beats.Measured[1] = 2 },
	}
	for name, mutate := range cases {
		g := goodGrid()
		mutate(g)
		if err := g.Check(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestReadYAMLAndJSON
//
//	tests: Read
//	behaviour: a grid file of either kind is read and checked
//	added: 2026-11-18
func TestReadYAMLAndJSON(t *testing.T) {
	dir := t.TempDir()
	grid, err := beats.Read(writeGridFile(t, dir, "good.yaml", gridYAML))
	if err != nil {
		t.Fatal(err)
	}
	if grid.Score.Meter != 4 || grid.Score.Duration != 4 ||
		len(grid.Score.Beats.Times) != 2 || grid.Score.Beats.Measured[1] != 0 {
		t.Fatalf("grid=%+v", grid.Score)
	}
	js := `{"score":{"audio":"a.ogg","duration":4,"meter":3,` +
		`"status":"verified","beats":{"times":[1,2],"measured":[1,1]}}}`
	grid, err = beats.Read(writeGridFile(t, dir, "good.json", js))
	if err != nil || grid.Score.Meter != 3 || grid.Score.Status != "verified" {
		t.Fatalf("json grid=%+v err=%v", grid, err)
	}
}

// TestReadRefusesWhatIsNotAGrid
//
//	tests: Read
//	behaviour: a missing, malformed or invalid grid file is refused
//	anti-test of: TestReadYAMLAndJSON
//	added: 2026-11-18
func TestReadRefusesWhatIsNotAGrid(t *testing.T) {
	dir := t.TempDir()
	if _, err := beats.Read(filepath.Join(dir, "absent.yaml")); err == nil {
		t.Error("missing file accepted")
	}
	broken := writeGridFile(t, dir, "broken.yaml", "score: [unclosed")
	if _, err := beats.Read(broken); err == nil {
		t.Error("malformed file accepted")
	}
	shorter := strings.Replace(gridYAML, "[1, 1.5]", "[1]", 1)
	if _, err := beats.Read(writeGridFile(t, dir, "one.yaml", shorter)); err == nil {
		t.Error("a grid that fails its check was accepted")
	}
}

// sha256OfABC is the published SHA-256 test vector of the text "abc".
const sha256OfABC = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

// TestCheckAudio
//
//	tests: Grid.CheckAudio
//	behaviour: a grid is bound to audio whose SHA-256 it names
//	added: 2026-11-18
func TestCheckAudio(t *testing.T) {
	path := writeGridFile(t, t.TempDir(), "audio.bin", "abc")
	grid := &beats.Grid{Score: beats.Score{SHA256: sha256OfABC}}
	if err := grid.CheckAudio(path); err != nil {
		t.Fatalf("matching audio: %v", err)
	}
}

// TestCheckAudioRefusals
//
//	tests: Grid.CheckAudio
//	behaviour: other bytes, no digest, a nil grid, a missing file and a directory are refused
//	anti-test of: TestCheckAudio
//	added: 2026-11-18
func TestCheckAudioRefusals(t *testing.T) {
	dir := t.TempDir()
	path := writeGridFile(t, dir, "audio.bin", "abc")
	grid := &beats.Grid{Score: beats.Score{SHA256: strings.Repeat("0", 64)}}
	if err := grid.CheckAudio(path); err == nil ||
		!strings.Contains(err.Error(), "different audio") {
		t.Errorf("other audio: %v", err)
	}
	grid.Score.SHA256 = ""
	if err := grid.CheckAudio(path); err == nil ||
		!strings.Contains(err.Error(), "SHA256") {
		t.Errorf("no digest: %v", err)
	}
	var none *beats.Grid
	if err := none.CheckAudio(path); err == nil {
		t.Error("nil grid accepted")
	}
	grid.Score.SHA256 = sha256OfABC
	if err := grid.CheckAudio(filepath.Join(dir, "absent.bin")); err == nil {
		t.Error("missing audio accepted")
	}
	if err := grid.CheckAudio(dir); err == nil {
		t.Error("a directory read as audio was accepted")
	}
}
