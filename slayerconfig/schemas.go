package slayerconfig

import (
	"fmt"

	"github.com/janearc/puzzlemouth/config"
)

// mustSchema is the schema of a settings struct, or a stop: a struct this
// package declares and puzzlemouth refuses is a mistake in the package's
// own code, which its tests find, so it stops the program at its start.
func mustSchema[File any]() *config.Schema[File] {
	schema, err := config.NewSchema[File]()
	if err != nil {
		panic(fmt.Errorf("slayerconfig: %w", err))
	}
	return schema
}

// The schemas of the three files this package reads, each made once.
var (
	settingsSchema = mustSchema[Settings]()
	nativeSchema   = mustSchema[nativeModelSettings]()
	renderSchema   = mustSchema[RenderPreferences]()
)
