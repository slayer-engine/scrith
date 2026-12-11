// Package configtest keeps a test from reading a real settings file.
package configtest

import (
	"fmt"
	"os"
	"path/filepath"
)

// Isolate points SLAYER_CONFIG at a path in a temporary folder where no
// file exists, runs the tests of the package, and puts nothing back: the
// process ends with them. A test that wants a file of its own sets
// SLAYER_CONFIG again with t.Setenv. Use it as the whole of TestMain:
//
//	func TestMain(m *testing.M) { os.Exit(configtest.Isolate(m)) }
func Isolate(m Runner) int {
	folder, err := os.MkdirTemp("", "slayer-config-test-")
	if err != nil {
		os.Stderr.WriteString("configtest: " + err.Error() + "\n")
		return 1
	}
	defer os.RemoveAll(folder)
	// Setenv fails only for an empty name or a value with a NUL in it, and
	// this one is a fixed name and a path made by the system.
	_ = os.Setenv("SLAYER_CONFIG", filepath.Join(folder, "none"))
	return m.Run()
}

// Runner is what Isolate runs: a *testing.M is one, and a generated mock
// of it stands in for the tests where Isolate itself is tested.
type Runner interface {
	Run() int
}

// AssetsVariable names the environment variable that holds the assets
// repository's root. It is the same name as slayerconfig.AssetsVariable;
// it is written again here because slayerconfig's own tests use this
// package.
const AssetsVariable = "SLAYER_ASSETS"

// AssetsRoot is the assets repository's root. A test has no settings
// file, so it finds the repository through SLAYER_ASSETS; with that unset,
// or not absolute, it is an error that says so. A TestMain that sets a
// package's paths calls this; a test calls AssetsPath.
func AssetsRoot() (string, error) {
	root := os.Getenv(AssetsVariable)
	if !filepath.IsAbs(root) {
		return "", fmt.Errorf("set %s to the absolute path of the assets "+
			"repository; it is %q", AssetsVariable, root)
	}
	return root, nil
}

// Failer is the part of a test that AssetsPath uses: a *testing.T or a
// testing.TB is one, and a generated mock of it stands in for a test
// that must be seen to fail.
type Failer interface {
	Helper()
	Fatal(args ...any)
}

// AssetsPath is the path of a file in the assets repository, given by the
// parts below its root. The test fails, saying why, where AssetsRoot is
// an error.
func AssetsPath(t Failer, parts ...string) string {
	t.Helper()
	root, err := AssetsRoot()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(append([]string{root}, parts...)...)
}
