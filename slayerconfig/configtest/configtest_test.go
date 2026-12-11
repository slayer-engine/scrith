package configtest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/configtest/mocks"
)

// exitOfTheTests is the code the mocked run gives back, to be seen
// passed through.
const exitOfTheTests = 7

// TestIsolateRunsTheTestsWithNoSettingsFile
//
//	tests: Isolate
//	behaviour: the tests run with SLAYER_CONFIG at an absolute path where no file is, and the folder goes after
//	added: 2026-12-10
func TestIsolateRunsTheTestsWithNoSettingsFile(t *testing.T) {
	t.Setenv("SLAYER_CONFIG", "")
	var path string
	run := mocks.NewMockRunner(gomock.NewController(t))
	run.EXPECT().Run().DoAndReturn(func() int {
		path = os.Getenv("SLAYER_CONFIG")
		if _, err := os.Stat(filepath.Dir(path)); err != nil {
			t.Errorf("the folder is not there while the tests run: %v", err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("a file is at %s: %v", path, err)
		}
		return exitOfTheTests
	})
	code := Isolate(run)
	if code != exitOfTheTests || !filepath.IsAbs(path) {
		t.Errorf("exit %d with the path %q; want %d and an absolute path",
			code, path, exitOfTheTests)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder stayed after the tests: %v", err)
	}
}

// TestIsolateStopsWhenNoFolderCanBeMade
//
//	tests: Isolate
//	behaviour: with no place for its folder the tests do not run and the exit is one
//	anti-test of: TestIsolateRunsTheTestsWithNoSettingsFile
//	added: 2026-12-10
func TestIsolateStopsWhenNoFolderCanBeMade(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "absent"))
	run := mocks.NewMockRunner(gomock.NewController(t))
	run.EXPECT().Run().Times(0)
	if code := Isolate(run); code != 1 {
		t.Errorf("exit %d; want exit one and no run of the tests", code)
	}
}

// TestAssetsRootIsTheAbsoluteVariable
//
//	tests: AssetsRoot
//	behaviour: the root is what SLAYER_ASSETS holds when it is absolute
//	added: 2026-12-10
func TestAssetsRootIsTheAbsoluteVariable(t *testing.T) {
	t.Setenv(AssetsVariable, "/srv/assets")
	if root, err := AssetsRoot(); err != nil || root != "/srv/assets" {
		t.Errorf("the root is %q, %v; want /srv/assets", root, err)
	}
}

// TestAssetsRootRefusesAnUnsetOrRelativeVariable
//
//	tests: AssetsRoot
//	behaviour: an unset or relative SLAYER_ASSETS is an error that names the variable
//	anti-test of: TestAssetsRootIsTheAbsoluteVariable
//	added: 2026-12-10
func TestAssetsRootRefusesAnUnsetOrRelativeVariable(t *testing.T) {
	for _, held := range []string{"", "assets/here"} {
		t.Setenv(AssetsVariable, held)
		if _, err := AssetsRoot(); err == nil ||
			!strings.Contains(err.Error(), AssetsVariable) {
			t.Errorf("%q gave %v; want an error naming the variable", held, err)
		}
	}
}

// TestAssetsPathIsBelowTheRoot
//
//	tests: AssetsPath
//	behaviour: the path is the parts joined below the root, and the test is not failed
//	added: 2026-12-10
func TestAssetsPathIsBelowTheRoot(t *testing.T) {
	t.Setenv(AssetsVariable, "/srv/assets")
	failer := mocks.NewMockFailer(gomock.NewController(t))
	failer.EXPECT().Helper()
	got := AssetsPath(failer, "sets", "tree.yaml")
	if got != "/srv/assets/sets/tree.yaml" {
		t.Errorf("the path is %q; want /srv/assets/sets/tree.yaml", got)
	}
}

// TestAssetsPathFailsTheTestWhenThereIsNoRoot
//
//	tests: AssetsPath
//	behaviour: with no assets root the test is failed once, saying why
//	anti-test of: TestAssetsPathIsBelowTheRoot
//	added: 2026-12-10
func TestAssetsPathFailsTheTestWhenThereIsNoRoot(t *testing.T) {
	t.Setenv(AssetsVariable, "")
	failer := mocks.NewMockFailer(gomock.NewController(t))
	failer.EXPECT().Helper()
	failer.EXPECT().Fatal(gomock.Any()).Times(1)
	AssetsPath(failer, "sets")
}
