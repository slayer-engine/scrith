package slayerconfig

//go:generate sh mocks/generate.sh

// Reader is how a part of the engine asks for one setting. The entry
// point of a program builds the real one, NewReader, once and hands it
// down; a test hands down the mock in mocks, with expectations of what
// it will be asked and what it answers.
type Reader interface {
	// Lookup is the value of the setting that the environment variable
	// names, such as SLAYER_BAND_AIM: empty where nothing names it, and
	// an error where the settings file is refused.
	Lookup(variable string) (string, error)
}

// fileReader is the Reader that reads the settings file and the
// environment, by the rule of Find. It holds nothing: the file is read
// once for each path, however many readers ask.
type fileReader struct{}

// Lookup is the package's Lookup: the environment wins over the file.
func (fileReader) Lookup(variable string) (string, error) {
	return Lookup(variable)
}

// NewReader is the real Reader: the settings file, overridden by the
// environment. Only an entry point calls it.
func NewReader() Reader { return fileReader{} }
