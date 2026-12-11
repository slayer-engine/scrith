package oceantex

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/janearc/puzzlemouth/yamlfile"
)

//go:embed limits.yaml
var limitsRaw []byte

type resourceLimits struct {
	WaveCells   int `yaml:"wave-cells"`
	ImagePixels int `yaml:"image-pixels"`
	ShoreCells  int `yaml:"shore-cells"`
}

// limits bounds reference-model allocations before multiplying dimensions.
// It is the embedded file, read once at start-up: the file is fixed at
// build, so a file that does not read stops the program, and a test holds
// that the shipped one does.
var limits = must(parseLimits(limitsRaw))

// parseLimits reads a limits file and refuses numbers too small to build
// the smallest wave grid, picture or shore.
func parseLimits(raw []byte) (resourceLimits, error) {
	var read resourceLimits
	if err := yamlfile.Read("limits.yaml", raw, &read); err != nil {
		return read, err
	}
	if read.WaveCells < 4 || read.ImagePixels < 1 || read.ShoreCells < 9 {
		return read, fmt.Errorf("oceantex: invalid resource limits")
	}
	return read, nil
}

// must is the value, stopping the program if there is an error with it. It
// is for what is true of everything the package embeds: a test holds that
// the shipped files never fire it. A file a person wrote never goes
// through it.
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// finite reports whether a value is an ordinary number: not NaN, not infinite.
func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
