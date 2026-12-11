//go:build darwin

package metal

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// answering is a mock reader that answers the two band settings with
// bands and aim, and is asked for each exactly once.
func answering(t *testing.T, bands, aim string) *mocks.MockReader {
	t.Helper()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_BANDS").Return(bands, nil)
	reader.EXPECT().Lookup("SLAYER_BAND_AIM").Return(aim, nil)
	return reader
}

// TestBandSettingsComeFromTheReader
//
//	tests: Kernel.readBandSettings
//	behaviour: the reader's band height and aim are the kernel's, and a second reader's replace them
//	added: 2026-11-14
//
// The reader gives the height and the aim, and the kernel draws at them.
func TestBandSettingsComeFromTheReader(t *testing.T) {
	var kernel Kernel
	if err := kernel.readBandSettings(answering(t, "64", "5s")); err != nil {
		t.Fatal(err)
	}
	kernel.FixBands(0)
	kernel.aimBands(0)
	if kernel.fixed != 64 || kernel.aim != 5*time.Second {
		t.Errorf("reader gave %d and %v; want 64 and 5s", kernel.fixed,
			kernel.aim)
	}
	if err := kernel.readBandSettings(answering(t, "32", "2s")); err != nil {
		t.Fatal(err)
	}
	kernel.FixBands(0)
	kernel.aimBands(0)
	if kernel.fixed != 32 || kernel.aim != 2*time.Second {
		t.Errorf("second reader gave %d and %v; want 32 and 2s", kernel.fixed,
			kernel.aim)
	}
}

// TestUnnamedBandSettingsAreUnsetAndARefusalIsAnError
//
//	tests: Kernel.readBandSettings
//	behaviour: settings naming nothing leave height and aim unset, and a refusing reader's error reaches the caller
//	anti-test of: TestBandSettingsComeFromTheReader
//	added: 2026-11-14
//
// A refusing reader gives an error that reaches the caller, not unset
// settings.
func TestUnnamedBandSettingsAreUnsetAndARefusalIsAnError(t *testing.T) {
	var kernel Kernel
	if err := kernel.readBandSettings(answering(t, "", "")); err != nil ||
		kernel.settingBands != 0 || kernel.settingAim != 0 {
		t.Errorf("empty settings gave %+v, %v", kernel, err)
	}
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_BANDS").
		Return("", errors.New("config:2: bogus-key"))
	if err := kernel.readBandSettings(reader); err == nil ||
		!strings.Contains(err.Error(), "bogus-key") {
		t.Errorf("a refusing reader gave %v; want its error", err)
	}
}
