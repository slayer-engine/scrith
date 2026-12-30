//go:build darwin

package metal

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"time"
)

// The two environment variables that share the device out. A scene can take
// minutes to make ready, and needs no turn on the device for them.
const (
	// turnName names a file to make when the device is first wanted. No work is
	// sent to it until somebody takes that file away.
	turnName = "METAL_TURN"
	// wordName names a file that somebody keeps. While it says hold, no work is
	// sent, so that a film gives way to a picture between its frames.
	wordName = "METAL_WORD"
)

// The longest a turn is waited for, and how often it is looked for. Chosen.
const (
	turnLongest = 6 * time.Hour
	turnOften   = 50 * time.Millisecond
)

// errTurn is what every failure to get a turn wraps.
var errTurn = errors.New("metal: waiting for a turn on the device")

// first is whether the program's first turn has come. A wait that fails does
// not count, so that work after a stopped drawing waits again.
var first struct {
	sync.Mutex
	come bool
}

// firstTurn waits for the first turn, where one is asked for and has not come.
func firstTurn() error {
	first.Lock()
	defer first.Unlock()
	if first.come {
		return nil
	}
	if file := os.Getenv(turnName); file != "" {
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			return fmt.Errorf("%w: %w", errTurn, err)
		}
		err := until(func() bool {
			_, err := os.Stat(file)
			return errors.Is(err, fs.ErrNotExist)
		})
		if err != nil {
			return err
		}
	}
	first.come = true
	return nil
}

// turn waits until work may be sent to the device.
func turn() error {
	if err := firstTurn(); err != nil {
		return err
	}
	file := os.Getenv(wordName)
	if file == "" {
		return nil
	}
	return until(func() bool {
		word, err := os.ReadFile(file)
		return err != nil || !bytes.HasPrefix(word, []byte("hold"))
	})
}

// until waits for something to be so. It gives up when a context given to
// StopOn is done, as a wait for the device does.
func until(so func() bool) error {
	for began := time.Now(); time.Since(began) < turnLongest; time.Sleep(turnOften) {
		if so() {
			return nil
		}
		if err := stopCause(); err != nil {
			return fmt.Errorf("%w: it was stopped: %w", errTurn, err)
		}
	}
	return fmt.Errorf("%w: none came in %v", errTurn, turnLongest)
}
