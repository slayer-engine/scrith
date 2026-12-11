//go:build darwin

package metal

import (
	"errors"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// TestARefusedAimSettingIsAnError
//
//	tests: settingAim, Kernel.readBandSettings
//	behaviour: a reader that refuses the band-aim key gives its error to the caller
//	added: 2026-12-10
func TestARefusedAimSettingIsAnError(t *testing.T) {
	var kernel Kernel
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_BANDS").Return("", nil)
	reader.EXPECT().Lookup("SLAYER_BAND_AIM").
		Return("", errors.New("config:3: bogus-aim"))
	if err := kernel.readBandSettings(reader); err == nil ||
		!strings.Contains(err.Error(), "bogus-aim") {
		t.Errorf("a refusing aim reader gave %v; want its error", err)
	}
}

// TestAnUnreadableAimLeavesTheDefault
//
//	tests: settingAim, Kernel.readBandSettings
//	behaviour: an aim that is no duration is no error and leaves the aim unset
//	anti-test of: TestARefusedAimSettingIsAnError
//	added: 2026-12-10
func TestAnUnreadableAimLeavesTheDefault(t *testing.T) {
	var kernel Kernel
	if err := kernel.readBandSettings(answering(t, "", "soon")); err != nil ||
		kernel.settingAim != 0 {
		t.Errorf("an unreadable aim gave %v and %v", kernel.settingAim, err)
	}
}
