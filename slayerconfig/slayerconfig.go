// Package slayerconfig reads slayer's settings file, which every part of
// the engine uses: ~/.config/slayer/config, or the absolute path in
// SLAYER_CONFIG. The file is the canonical source; an environment variable
// of the same setting overrides it. Find, Lookup and LookupEnv apply that
// rule for every part of the engine; none copies the file into the
// environment.
package slayerconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/janearc/puzzlemouth/config"
)

// Settings is every key the settings file may hold.
type Settings struct {
	Shelf     string `config:"shelf,1" help:"source shelf path"`
	Cache     string `config:"cache,1" help:"renderer cache path"`
	Renders   string `config:"renders,1" help:"render output root"`
	Queue     string `config:"queue,1" help:"shared Azazel queue path"`
	AzazelBin string `config:"azazel-bin,1" help:"pinned Azazel client path"`
	Team      string `config:"team,1" help:"render attribution"`
	Data      string `config:"data,1" help:"data root"`
	Sets      string `config:"sets,1" help:"sets folder or pinned repository"`

	// Assets is the root of the assets repository, an absolute path.
	// Models are under it, in its models folder. SLAYER_ASSETS, where
	// the environment holds it, overrides the file; Read applies it.
	Assets string `config:"assets,1" help:"assets repository root"`

	// MetricsAddr and PprofAddr are the addresses scrith's observability
	// serves metrics and profiles on. Empty serves nothing.
	MetricsAddr string `config:"metrics-addr,1" help:"observability: address metrics are served on"`
	PprofAddr   string `config:"pprof-addr,1" help:"observability: loopback address profiles are served on"`

	// Scrooge is 1 where a draw asks for scrooge, which makes no more of
	// a set than its picture can show. Empty leaves it off.
	Scrooge string `config:"scrooge,1" help:"scrooge: 1 asks a draw to make no more of its set than it shows"`

	// The machine settings were once read only from environment
	// variables, each a thing about this machine: a limit, an address or
	// a folder of local data. Each keeps its variable, which still wins
	// over the file; Variables hands the file's value on as it.

	// Bands is the height every Metal band is drawn at where a caller
	// fixes none, for experiments. Zero leaves the bands as sized.
	Bands int `config:"bands,1" help:"metal: height every band is drawn at, zero for the sizing"`

	// BandAim is a duration, such as 5s, every Metal band is sized to
	// take where a caller sets none. Empty leaves the share of the limit.
	BandAim string `config:"band-aim,1" help:"metal: time every band is sized to take, such as 5s"`

	// Checkout is the absolute path of the slayer checkout that an
	// installed slash works in.
	Checkout string `config:"checkout,1" help:"slash: absolute path of the slayer checkout"`

	// Stars is the folder holding the star catalogue ybsc5.gz that the
	// Webb smoke draws its sky from. Empty means a black sky.
	Stars string `config:"stars,1" help:"smoke: folder holding the star catalogue ybsc5.gz"`

	// Marble is the folder holding blue.jpg for the blue marble smoke.
	// Empty means the painted world.
	Marble string `config:"marble,1" help:"smoke: folder holding blue.jpg for the blue marble"`

	// StatsInterval is the seconds between azazel's stats reports.
	// Zero means azazel's own five minutes.
	StatsInterval int `config:"stats-interval,1" help:"azazel stats: seconds between reports, zero for the default"`

	// StatsBarkeep and StatsBarkeepKind name the loopback address and
	// the kind of message azazel's stats are sent to barkeep as.
	StatsBarkeep     string `config:"stats-barkeep,1" help:"azazel stats: loopback HTTP address of barkeep"`
	StatsBarkeepKind string `config:"stats-barkeep-kind,1" help:"azazel stats: kind of message sent to barkeep"`

	// The vendetta sink is the absolute path of the client, the room
	// and the name the stats are sent as.
	StatsVendettaClient string `config:"stats-vendetta-client,1" help:"azazel stats: absolute path of the vendetta client"`
	StatsVendettaRoom   string `config:"stats-vendetta-room,1" help:"azazel stats: vendetta room"`
	StatsVendettaAs     string `config:"stats-vendetta-as,1" help:"azazel stats: vendetta sender name"`

	// AzazelCPUJobs is the azazel worker's ceiling on CPU renders at once;
	// measured room governs below it. Zero means azazel's own ceiling.
	AzazelCPUJobs int `config:"azazel-cpu-jobs,1" help:"azazel work: ceiling on CPU renders at once"`

	// IncomingDays is how many days back slash's incoming lists branches
	// whose tip moved.
	IncomingDays int `config:"incoming-days,1" help:"slash incoming: days of branch tips to list"`

	// RashCrushConfig is the crush configuration file that slash's rash
	// reads its local model from. Empty means crush's own lookup.
	RashCrushConfig string `config:"rash-crush-config,1" help:"slash rash: crush configuration file to read the local model from"`

	// RashLocalEndpoint and RashLocalModel configure local authoring.
	RashLocalEndpoint string   `config:"rash-local-endpoint,1" help:"slash rash: standalone loopback model server"`
	RashOllamaContext int      `config:"rash-ollama-context,1" help:"slash rash: Ollama context window in tokens, zero for server default"`
	RashLocalModel    []string `config:"rash-local-model,1-2" help:"slash rash: local model ID or Crush provider and model ID"`

	// Native scene planning uses a separate local planner and placement model.
	RashPlannerMode     string `config:"rash-planner-mode,1" help:"slash rash: native planner mode auto, always or off"`
	RashPlannerEndpoint string `config:"rash-planner-endpoint,1" help:"slash rash: loopback native planner endpoint"`
	RashPlannerModel    string `config:"rash-planner-model,1" help:"slash rash: native planner model ID"`
	RashLayoutEndpoint  string `config:"rash-layout-endpoint,1" help:"slash rash: loopback local placement endpoint"`
	RashLayoutModel     string `config:"rash-layout-model,1" help:"slash rash: local placement model ID"`

	// RashOpenAIModel and RashAnthropicModel are explicit cloud model IDs.
	RashOpenAIModel    string `config:"rash-openai-model,1" help:"slash rash: OpenAI model ID for an explicit remote request"`
	RashAnthropicModel string `config:"rash-anthropic-model,1" help:"slash rash: Anthropic model ID for an explicit remote request"`

	// RashMCPServers are named external tool proxies on this machine.
	RashMCPServers []MCPServer `config:"rash-mcp-server,2-3" help:"slash rash: MCP server name, loopback URL and optional transport"`

	// RashCheckpoints are the manifests of the checkpoints slash's rash
	// may be answered by, one line each, in the order they are written.
	RashCheckpoints []CheckpointPath `config:"rash-checkpoint,1" help:"slash rash: absolute path of a checkpoint manifest, on as many lines as there are checkpoints"`

	// DispatchTiers are the model tiers the dispatcher chooses between.
	// None means the dispatcher's own three.
	DispatchTiers []DispatchTier `config:"dispatch-tier,1" help:"dispatch: a model tier, named, with its indented lines"`

	// DispatchLog is the file the dispatcher appends its decisions to.
	// Empty means a file under SLAYER_CACHE.
	DispatchLog string `config:"dispatch-log,1" help:"dispatch: absolute path of the decision log"`
}

// CheckpointPath is the absolute path of one checkpoint manifest, as one
// line of the settings file names it.
type CheckpointPath struct {
	// Path is the path of the manifest file.
	Path string
}

// SetLine reads the line as the path of a manifest. It refuses a path
// that is not absolute; the reader names the file and line. It is a
// struct, not a string, because the reader takes a slice of strings as
// the words of one line.
func (path *CheckpointPath) SetLine(line config.Line) error {
	named := line.Words()[firstWord]
	if !filepath.IsAbs(named) {
		return fmt.Errorf("%q is not an absolute path, and an absolute "+
			"path was needed", named)
	}
	path.Path = named
	return nil
}

// firstWord is the place of the path among the words of its line, which
// the key's tag holds to exactly one.
const firstWord = 0

// DispatchTier is one tier of the dispatcher, as a block of the settings
// file: the tier's name on the opening line, then its lines indented.
type DispatchTier struct {
	// Name is the tier's name, from the opening line.
	Name string `opening:"the tier's name"`
	// Model is the crush provider, then the model id.
	Model []string `config:"model,2" help:"crush provider, then model id"`
	// From is the lowest score the tier covers; it covers up to the
	// next tier's From.
	From int `config:"from,1" help:"lowest score this tier covers"`
	// Kinds are the action kinds the tier may take.
	Kinds []string `config:"kinds,1+" help:"action kinds this tier may take"`
}

// Variable is one setting as the environment variable it becomes.
type Variable struct {
	// Name is the variable, such as SLAYER_CACHE.
	Name string
	// Value is the setting; empty when the file does not name it.
	Value string
}

// Variables are the settings the environment may also carry, each as the
// SLAYER_* or AZAZEL_* variable that overrides it. Find reads this list.
func (settings Settings) Variables() []Variable {
	cpuJobs := ""
	if settings.AzazelCPUJobs != 0 {
		cpuJobs = strconv.Itoa(settings.AzazelCPUJobs)
	}
	named := []Variable{
		{"SLAYER_SHELF", settings.Shelf}, {"SLAYER_CACHE", settings.Cache},
		{"SLAYER_RENDERS", settings.Renders}, {"SLAYER_TEAM", settings.Team},
		{"SLAYER_DATA", settings.Data}, {"SLAYER_SETS", settings.Sets},
		{"SLAYER_QUEUE", settings.Queue},
		{"SLAYER_AZAZEL_CPU_JOBS", cpuJobs},
	}
	return append(named, settings.machineVariables()...)
}

// AssetsVariable is the environment variable that overrides the assets
// key of the file.
const AssetsVariable = "SLAYER_ASSETS"

// DefaultIncomingDays is IncomingDays when the file does not say: a week,
// the length of a working cycle.
const DefaultIncomingDays = 7

// Path is the settings file's path.
//
// A test never reads the settings of whoever runs it: under go test, with
// no SLAYER_CONFIG, the path is empty, meaning no file and every setting
// unset.
func Path() (string, error) {
	return settingsPath(os.Getenv("SLAYER_CONFIG"), testing.Testing(),
		os.UserHomeDir)
}

// settingsPath is Path for an override, whether the program is a test,
// and a way to find the home folder; Path gives it the real ones.
func settingsPath(override string, underTest bool, findHome func() (string, error)) (string, error) {
	if override != "" {
		if !filepath.IsAbs(override) {
			return "", fmt.Errorf("SLAYER_CONFIG must be an absolute path")
		}
		return override, nil
	}
	if underTest {
		return "", nil
	}
	home, err := findHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "slayer", "config"), nil
}

// checkAssets refuses an assets path that is not absolute, naming the
// settings file at path. A file that does not name the key is not refused
// here; whoever needs the assets says so when it does.
func checkAssets(path string, settings Settings) error {
	if settings.Assets == "" || filepath.IsAbs(settings.Assets) {
		return nil
	}
	return fmt.Errorf("%s: assets is %q; it must be an absolute path to "+
		"the assets repository", path, settings.Assets)
}

// Read is the settings in the file, and whether there was a file at all.
// Settings the file does not name keep their defaults, which are empty
// except incoming-days. The file is read by puzzlemouth's config, which
// refuses a line it does not know and names the file and line of each
// wrong one; incoming-days must also be above zero.
func Read() (Settings, bool, error) {
	settings := Settings{IncomingDays: DefaultIncomingDays}
	path, err := Path()
	if err != nil || path == "" {
		return settings, false, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, false, nil
	}
	if err != nil {
		return settings, false, err
	}
	if err := settingsSchema.Read(path, raw, &settings); err != nil {
		return settings, true, err
	}
	if settings.IncomingDays < 1 {
		return settings, true, fmt.Errorf("%s: incoming-days must be a "+
			"whole number of days above zero, not %d", path,
			settings.IncomingDays)
	}
	if settings.AzazelCPUJobs < 0 {
		return settings, true, fmt.Errorf("%s: azazel-cpu-jobs is %d; it "+
			"must not be below zero", path, settings.AzazelCPUJobs)
	}
	if override := os.Getenv(AssetsVariable); override != "" {
		settings.Assets = override
	}
	if err := checkAssets(path, settings); err != nil {
		return settings, true, err
	}
	if err := checkMachine(path, settings); err != nil {
		return settings, true, err
	}
	if settings.RashOllamaContext < 0 {
		return settings, true, fmt.Errorf("%s: rash-ollama-context must be zero or a positive token count", path)
	}
	seen := make(map[string]bool)
	for _, server := range settings.RashMCPServers {
		if seen[server.Name] {
			return settings, true, fmt.Errorf("%s: duplicate rash-mcp-server %q", path, server.Name)
		}
		seen[server.Name] = true
	}
	return settings, true, nil
}
