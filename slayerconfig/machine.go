package slayerconfig

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"
)

// machineVariables are the machine settings of Settings, the ones that
// were once read only from environment variables, as the variables they
// become. Checkout is not among them: only slash reads it, and slash
// reads the file itself.
func (settings Settings) machineVariables() []Variable {
	return []Variable{
		{"SLAYER_BANDS", positive(settings.Bands)},
		{"SLAYER_BAND_AIM", settings.BandAim},
		{"SLAYER_STARS", settings.Stars},
		{"SLAYER_MARBLE", settings.Marble},
		{"AZAZEL_STATS_INTERVAL_SECONDS", positive(settings.StatsInterval)},
		{"AZAZEL_STATS_BARKEEP", settings.StatsBarkeep},
		{"AZAZEL_STATS_BARKEEP_KIND", settings.StatsBarkeepKind},
		{"AZAZEL_STATS_VENDETTA_CLIENT", settings.StatsVendettaClient},
		{"AZAZEL_STATS_VENDETTA_ROOM", settings.StatsVendettaRoom},
		{"AZAZEL_STATS_VENDETTA_AS", settings.StatsVendettaAs},
		{"SLAYER_METRICS_ADDR", settings.MetricsAddr},
		{"SLAYER_PPROF_ADDR", settings.PprofAddr},
		{"SLAYER_SCROOGE", settings.Scrooge},
	}
}

// positive is the number as text, and empty for zero, which is how the
// file says it names nothing.
func positive(number int) string {
	if number == 0 {
		return ""
	}
	return strconv.Itoa(number)
}

// checkMachine refuses a machine setting that cannot be used, naming the
// settings file at path and the key.
func checkMachine(path string, settings Settings) error {
	if settings.Bands < 0 || settings.StatsInterval < 0 {
		return fmt.Errorf("%s: bands and stats-interval must not be below "+
			"zero", path)
	}
	if settings.BandAim != "" {
		if _, err := time.ParseDuration(settings.BandAim); err != nil {
			return fmt.Errorf("%s: band-aim is %q; it must be a duration "+
				"such as 5s", path, settings.BandAim)
		}
	}
	for key, value := range map[string]string{
		"checkout": settings.Checkout, "stars": settings.Stars,
		"marble":                settings.Marble,
		"stats-vendetta-client": settings.StatsVendettaClient,
	} {
		if value != "" && !filepath.IsAbs(value) {
			return fmt.Errorf("%s: %s is %q; it must be an absolute path",
				path, key, value)
		}
	}
	return nil
}
