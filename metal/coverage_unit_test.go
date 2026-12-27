//go:build darwin

package metal

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// capturedStderr runs run and gives back what it wrote to standard error.
func capturedStderr(t *testing.T, run func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = writer
	func() {
		defer func() { os.Stderr = original }()
		run()
	}()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	said, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(said)
}

// receiptsAsked sets whether bands say their times, for one test.
func receiptsAsked(t *testing.T, wanted bool) {
	t.Helper()
	original := receiptsWanted
	receiptsWanted = wanted
	t.Cleanup(func() { receiptsWanted = original })
}

// TestBandsSayTheirTimesWhenAsked
//
//	tests: receipt, stopReceipt
//	behaviour: with receipts asked for, a band says its rows and a stop says its row and its new height
//	added: 2026-12-10
func TestBandsSayTheirTimesWhenAsked(t *testing.T) {
	receiptsAsked(t, true)
	said := capturedStderr(t, func() {
		receipt(4, 3, 1500*time.Microsecond)
		stopReceipt(8, 2, errors.New("busy"))
	})
	for _, want := range []string{"metal band rows 4 to 6",
		"on the device", "from row 8 stopped for the display (busy)",
		"sent again 2 rows tall"} {
		if !strings.Contains(said, want) {
			t.Errorf("receipts %q lack %q", said, want)
		}
	}
}

// TestBandsSayNothingUnlessAsked
//
//	tests: receipt, stopReceipt
//	behaviour: with receipts not asked for, neither a band nor a stop says anything
//	anti-test of: TestBandsSayTheirTimesWhenAsked
//	added: 2026-12-10
func TestBandsSayNothingUnlessAsked(t *testing.T) {
	receiptsAsked(t, false)
	said := capturedStderr(t, func() {
		receipt(4, 3, time.Millisecond)
		stopReceipt(8, 2, errors.New("busy"))
	})
	if said != "" {
		t.Errorf("unasked receipts said %q", said)
	}
}

// TestAnOverAimRowIsSaidOnce
//
//	tests: bandDrawing.overAim
//	behaviour: a drawing says once that a row is over the aim, however many bands are
//	added: 2026-12-10
func TestAnOverAimRowIsSaidOnce(t *testing.T) {
	drawing := &bandDrawing{}
	band := span{first: 2, down: 3}
	said := capturedStderr(t, func() {
		drawing.overAim(band, 2*time.Second, time.Second)
		drawing.overAim(band, 2*time.Second, time.Second)
	})
	if got := strings.Count(said, "over the aim"); got != 1 {
		t.Errorf("said %d times, want once: %q", got, said)
	}
	if !strings.Contains(said, "rows 2 to 4") {
		t.Errorf("the rows are not named: %q", said)
	}
}

// TestEachDrawingSaysItsOwnOverAim
//
//	tests: bandDrawing.overAim
//	behaviour: two drawings each say their own over-aim row, one line apiece
//	anti-test of: TestAnOverAimRowIsSaidOnce
//	added: 2026-12-10
func TestEachDrawingSaysItsOwnOverAim(t *testing.T) {
	band := span{first: 0, down: 1}
	said := capturedStderr(t, func() {
		(&bandDrawing{}).overAim(band, 2*time.Second, time.Second)
		(&bandDrawing{}).overAim(band, 2*time.Second, time.Second)
	})
	if got := strings.Count(said, "over the aim"); got != 2 {
		t.Errorf("said %d times, want twice: %q", got, said)
	}
}

// setStopContext makes ctx the context waits are said to be stopped on.
func setStopContext(t *testing.T, ctx context.Context) {
	t.Helper()
	set := func(to context.Context) {
		stopping.Lock()
		if to == nil {
			stopping.entries = nil
		} else {
			stopping.entries = []stopEntry{{id: 1, ctx: to}}
		}
		stopping.Unlock()
	}
	set(ctx)
	t.Cleanup(func() { set(nil) })
}

// TestAStopWithNoContextIsACancellation
//
//	tests: stoppedError
//	behaviour: a wait stopped when no context is set is a cancellation that says why
//	added: 2026-12-10
func TestAStopWithNoContextIsACancellation(t *testing.T) {
	setStopContext(t, nil)
	err := stoppedError("boom")
	if !errors.Is(err, context.Canceled) || !errors.Is(err, errStoppedWait) ||
		!strings.Contains(err.Error(), "metal: boom") {
		t.Errorf("a stop with no context gave %v", err)
	}
}

// TestAStopOnADeadlineWrapsTheDeadline
//
//	tests: stoppedError
//	behaviour: a wait stopped on a context that is done wraps that context's own error
//	anti-test of: TestAStopWithNoContextIsACancellation
//	added: 2026-12-10
func TestAStopOnADeadlineWrapsTheDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(),
		time.Now().Add(-time.Second))
	defer cancel()
	setStopContext(t, ctx)
	err := stoppedError("late")
	if !errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, errStoppedWait) {
		t.Errorf("a stop on a deadline gave %v", err)
	}
}
