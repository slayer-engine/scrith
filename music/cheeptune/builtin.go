package cheeptune

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// Scores and voicings that travel with the library.
//
// A game that depends on tune should not also depend on tune's working
// directory. Either it copies documents into its own tree and the copies
// drift, or it has no music without a checkout of this one.
//
// So the useful ones are compiled in, the way miami compiles in its scenes. A
// name beginning with "@" is a built-in:
//
//	cheeptune.Open("@crypt", "@crypt-dmg")   a floor you move on
//	cheeptune.Open("mine.json", "@dmg-echo") your tune, our sound
//	cheeptune.Open("mine.json", "mine.css")  neither of them ours
//
// Built in rather than fetched, because music that needs the network is music
// a game cannot start with.

//go:embed builtin/*.json
var builtin embed.FS

// builtinDocs is each built-in document's bytes by its name without the
// extension, read once when the program starts.
var builtinDocs = documents(builtin, "builtin")

// documents reads every file of dir in files into a map by name without
// ".json". The files are compiled in, so they are there; a test holds that
// this never panics.
func documents(files embed.FS, dir string) map[string][]byte {
	docs := map[string][]byte{}
	for _, e := range must(fs.ReadDir(files, dir)) {
		docs[strings.TrimSuffix(e.Name(), ".json")] = must(
			files.ReadFile(dir + "/" + e.Name()))
	}
	return docs
}

// Builtin lists what is compiled in, scores first, then voicings, so a caller
// can say what it may ask for without reading this directory.
func Builtin() (scores, voicings []string) {
	for _, name := range slices.Sorted(maps.Keys(builtinDocs)) {
		switch kind, _ := kind(builtinDocs[name]); kind {
		case "score":
			scores = append(scores, "@"+name)
		case "voicing":
			voicings = append(voicings, "@"+name)
		}
	}
	return scores, voicings
}

// ReadDoc is a document's bytes, from the embedded set when it is named with
// an "@" and from the filesystem otherwise.
//
// For a tool that wants to know what a name holds before deciding what to do
// with it: pair it with Kind.
func ReadDoc(name string) ([]byte, error) { return readDoc(name) }

// readDoc is a document from the embedded set when it is named with an "@",
// and from the filesystem otherwise.
func readDoc(name string) ([]byte, error) {
	if !strings.HasPrefix(name, "@") {
		return readFile(name)
	}
	if b, ok := builtinDocs[name[1:]]; ok {
		return b, nil
	}
	if lb, lerr := libraryDoc(name[1:]); lerr == nil {
		return lb, nil
	}
	scores, voicings := Builtin()
	return nil, fmt.Errorf("no built-in %q; there is %s", name,
		strings.Join(append(scores, voicings...), " "))
}
