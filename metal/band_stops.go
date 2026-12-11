//go:build darwin

package metal

import (
	"strconv"
	"time"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// A grid is drawn in bands, one command each. On Apple Silicon the window
// server draws the display on the same gpu, and the system stops a
// background command that keeps the display from presenting. Such a
// command was stopped cleanly: the device is fine.
//
// So a band the system stops for the display is sent again, half as tall,
// a row at least, after the display has had a turn. Bands are sized by
// their time (see band_heights.go), so the kernel's limit is met only by
// a device that has hung. A pixel's light never depends on its band: the
// kernels address samples by their whole rows.

// stopTurn is the wait after the system stopped a band for the display,
// before the same rows are sent again: several frames of the display, so
// it has caught up.
const stopTurn = 100 * time.Millisecond

// mostStops is how many times one band's rows may be stopped for the
// display, each time sent again in half the height, a row at least,
// before the drawing fails: six halvings take a band of 64 rows to one,
// and that row may be sent twice more.
const mostStops = 8

// settingBands is SLAYER_BANDS, a height every band is drawn at where a
// caller fixes none, for experiments; nought leaves the bands as they
// are, and so does one that is not a number. It changes how bands are
// sent, never what they draw. The bands key of the settings file is where
// it is set; the variable overrides the file. A settings file that is
// refused is an error.
func settingBands(reader slayerconfig.Reader) (int, error) {
	said, err := reader.Lookup("SLAYER_BANDS")
	if err != nil {
		return 0, err
	}
	height, _ := strconv.Atoi(said)
	return height, nil
}
