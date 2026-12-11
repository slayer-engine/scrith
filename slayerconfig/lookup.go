package slayerconfig

import (
	"fmt"
	"os"
	"sync"
)

// loaded is the settings file as it was last read: the path it was read
// from, so a different SLAYER_CONFIG reads again, and what that read
// gave, the refusal included. A part of scrith that asks for one setting
// on every draw reads the file once, not once a draw.
var loaded struct {
	sync.Mutex
	read     bool
	path     string
	settings Settings
	refused  error
	reported bool
}

// load is the settings in the file at Path, read once for each path. A
// missing file is not an error: it gives empty settings, which name
// nothing. A path that cannot be made, or a file that exists and is
// refused, is an error, and it names the file and the line.
func load() (Settings, error) {
	path, err := Path()
	if err != nil {
		return Settings{}, err
	}
	loaded.Lock()
	defer loaded.Unlock()
	if !loaded.read || loaded.path != path {
		settings, _, err := Read()
		loaded.settings, loaded.refused, loaded.path = settings, err, path
		loaded.read, loaded.reported = true, false
	}
	return loaded.settings, loaded.refused
}

// Check reads the settings file and gives the error that refuses it, or
// nil where it is good or missing. The entry point of a program calls it
// before anything else, so a broken file stops the program there, with
// its file and line, and is never taken for an empty one.
func Check() error {
	_, err := load()
	return err
}

// Source is where a setting's value came from.
type Source int

const (
	// Unset is a setting that neither the environment nor the file names.
	Unset Source = iota
	// FromEnvironment is a setting the environment variable holds, even
	// empty.
	FromEnvironment
	// FromFile is a setting the file names, where the environment does
	// not hold its variable.
	FromFile
)

// Find is the value of the setting that the environment variable names,
// such as SLAYER_BAND_AIM, and where it came from: the variable if the
// environment holds it, even empty, and otherwise what the file says.
// The file is canonical and the environment overrides it, as for
// anything else on unix; where the variable is held the file is not
// read. A refused file is an error, never an empty setting.
func Find(variable string) (string, Source, error) {
	if value, set := os.LookupEnv(variable); set {
		return value, FromEnvironment, nil
	}
	settings, err := load()
	if err != nil {
		return "", Unset, err
	}
	for _, named := range settings.Variables() {
		if named.Name == variable && named.Value != "" {
			return named.Value, FromFile, nil
		}
	}
	return "", Unset, nil
}

// Lookup is the value Find gives, without its source: empty where
// nothing names the setting.
func Lookup(variable string) (string, error) {
	value, _, err := Find(variable)
	return value, err
}

// LookupEnv is Find shaped as os.LookupEnv, for the parts of slayer that
// take a lookup function and cannot return an error from where they ask.
// The entry point of a program calls Check first, so a refused file has
// stopped it before these are reached. A refused file that gets here
// anyway is said once on standard error, and nothing is set.
func LookupEnv(variable string) (string, bool) {
	value, source, err := Find(variable)
	if err != nil {
		sayRefused(err)
		return "", false
	}
	return value, source != Unset
}

// sayRefused writes the refusal to standard error, once for each read of
// the file.
func sayRefused(refusal error) {
	loaded.Lock()
	defer loaded.Unlock()
	if loaded.reported {
		return
	}
	loaded.reported = true
	fmt.Fprintln(os.Stderr, "slayer's config:", refusal)
}

// Getenv is LookupEnv without whether it was set: empty where unset.
func Getenv(variable string) string {
	value, _ := LookupEnv(variable)
	return value
}
