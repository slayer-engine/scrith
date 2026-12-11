package observability

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/observability/mocks"
)

// logFile is a file for a summary's log, and a function that reads what
// has reached it so far.
func logFile(t *testing.T) (*os.File, func() string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "summary.log")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file, func() string {
		raw, _ := os.ReadFile(path)
		return string(raw)
	}
}

// barkeepAnswering serves a Barkeep with the handler, names it as the
// summary's, and clears the other summary settings.
func barkeepAnswering(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	clearSummaryEnv(t, "SLAYER_STATS_")
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("SLAYER_STATS_BARKEEP", server.URL)
	t.Setenv("SLAYER_STATS_BARKEEP_KIND", "proof")
	return server
}

// cancelledAfter is a mocked context that is not cancelled for its first
// few Err calls and is after them, and whose Done channel is already
// closed where closed is set: a parent cancelled just at that moment.
func cancelledAfter(t *testing.T, clean int, closed bool) *mocks.MockContext {
	t.Helper()
	parent := mocks.NewMockContext(gomock.NewController(t))
	var asked atomic.Int32
	parent.EXPECT().Err().DoAndReturn(func() error {
		if int(asked.Add(1)) > clean {
			return context.Canceled
		}
		return nil
	}).AnyTimes()
	parent.EXPECT().Deadline().Return(time.Time{}, false).AnyTimes()
	parent.EXPECT().Value(gomock.Any()).Return(nil).AnyTimes()
	var done <-chan struct{}
	if closed {
		shut := make(chan struct{})
		close(shut)
		done = shut
	}
	parent.EXPECT().Done().Return(done).AnyTimes()
	return parent
}

// countingSink is a mocked sink that counts what it is sent and answers
// with the outcome given.
func countingSink(t *testing.T, sent *atomic.Int32, outcome error) *mocks.MocksummarySink {
	t.Helper()
	sink := mocks.NewMocksummarySink(gomock.NewController(t))
	sink.EXPECT().Send(gomock.Any(), gomock.Any()).DoAndReturn(
		func(context.Context, string) (bool, error) {
			sent.Add(1)
			return outcome == nil, outcome
		}).AnyTimes()
	return sink
}

// TestASinkThatFailsIsNotedAndTheNextStillSent
//
//	tests: sendSummary
//	behaviour: a sink that fails is counted and logged, the next is still sent to, only a sent sink is stamped
//	added: 2026-12-10
func TestASinkThatFailsIsNotedAndTheNextStillSent(t *testing.T) {
	var first, second atomic.Int32
	log, read := logFile(t)
	lastSent := make([]time.Time, 2)
	before := SummaryFailures()
	sendSummary(context.Background(), "slayer",
		[]summarySink{countingSink(t, &first, errors.New("down")),
			countingSink(t, &second, nil)}, log, lastSent, 0)
	if first.Load() != 1 || second.Load() != 1 {
		t.Errorf("sent %d and %d times; want once each", first.Load(),
			second.Load())
	}
	if SummaryFailures() < before+1 || !lastSent[0].IsZero() ||
		lastSent[1].IsZero() {
		t.Errorf("failures %d more, stamps %v; want a failure, and only the second stamped",
			SummaryFailures()-before, lastSent)
	}
	if !waitUntil(func() bool { return strings.Contains(read(), "down") }) {
		t.Error("the failure did not reach the log")
	}
}

// TestASummaryIsNotSentToAParentAlreadyCancelled
//
//	tests: sendSummary
//	behaviour: a parent cancelled before the send gets no summary
//	anti-test of: TestASummaryIsSentToALiveParent
//	added: 2026-12-10
func TestASummaryIsNotSentToAParentAlreadyCancelled(t *testing.T) {
	var sent atomic.Int32
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	sendSummary(parent, "slayer", []summarySink{countingSink(t, &sent, nil)},
		io.Discard, make([]time.Time, 1), 0)
	if sent.Load() != 0 {
		t.Error("a summary was sent to a cancelled parent")
	}
}

// TestASummaryIsNotSentToAParentCancelledWhileItIsMade
//
//	tests: sendSummary
//	behaviour: a parent cancelled while the summary is composed gets no summary
//	anti-test of: TestASummaryIsSentToALiveParent
//	added: 2026-12-10
func TestASummaryIsNotSentToAParentCancelledWhileItIsMade(t *testing.T) {
	var sent atomic.Int32
	sendSummary(cancelledAfter(t, 1, false), "slayer",
		[]summarySink{countingSink(t, &sent, nil)}, io.Discard,
		make([]time.Time, 1), 0)
	if sent.Load() != 0 {
		t.Error("a summary was sent to a parent cancelled while it was made")
	}
}

// TestASummaryIsNotSentToAParentCancelledAsASendBegins
//
//	tests: sendSummary
//	behaviour: a parent cancelled as a sink's send begins is not sent to
//	anti-test of: TestASummaryIsSentToALiveParent
//	added: 2026-12-10
func TestASummaryIsNotSentToAParentCancelledAsASendBegins(t *testing.T) {
	var sent atomic.Int32
	sendSummary(cancelledAfter(t, 3, true), "slayer",
		[]summarySink{countingSink(t, &sent, nil)}, io.Discard,
		make([]time.Time, 1), 0)
	if sent.Load() != 0 {
		t.Error("a summary was sent as the parent was cancelled")
	}
}

// TestAnUnknownAppStartsNoSummary
//
//	tests: startSummary
//	behaviour: an app that has no summary starts none, whatever destination its prefix names
//	added: 2026-12-10
func TestAnUnknownAppStartsNoSummary(t *testing.T) {
	var hits atomic.Int32
	barkeepAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = io.WriteString(w, `{"queued":0}`)
	})
	t.Setenv("OTHER_STATS_BARKEEP", "http://127.0.0.1:1")
	t.Setenv("OTHER_STATS_BARKEEP_KIND", "proof")
	stop := startSummary("other", io.Discard, time.Hour, 0)
	stop()
	if Enabled() || hits.Load() != 0 {
		t.Errorf("an unknown app enabled %v and sent %d", Enabled(), hits.Load())
	}
}

// TestASummaryWithNoLogStillSends
//
//	tests: startSummary
//	behaviour: with no log writer given the summary is still sent on stop
//	anti-test of: TestAnUnknownAppStartsNoSummary
//	added: 2026-12-10
func TestASummaryWithNoLogStillSends(t *testing.T) {
	var says atomic.Int32
	barkeepAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/say" {
			says.Add(1)
		}
		_, _ = io.WriteString(w, `{"queued":0}`)
	})
	var noLog io.Writer
	stop := startSummary("slayer", noLog, time.Hour, 0)
	stop()
	if says.Load() != 1 {
		t.Errorf("%d summaries said; want the final one", says.Load())
	}
}

// TestABarkeepThatRedirectsIsRefused
//
//	tests: startSummary
//	behaviour: a Barkeep that answers with a redirect is not followed and the refusal is logged
//	anti-test of: TestASummaryWithNoLogStillSends
//	added: 2026-12-10
func TestABarkeepThatRedirectsIsRefused(t *testing.T) {
	barkeepAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})
	log, read := logFile(t)
	stop := startSummary("slayer", log, time.Hour, 0)
	stop()
	if !waitUntil(func() bool {
		return strings.Contains(read(), "redirect refused")
	}) {
		t.Errorf("the log says %q; want the refused redirect", read())
	}
}

// TestABarkeepAddressThatIsNotLoopbackIsNoted
//
//	tests: startSummary
//	behaviour: a Barkeep at a non-loopback HTTP address starts no summary, and the failure is counted and logged
//	anti-test of: TestASummaryWithNoLogStillSends
//	added: 2026-12-10
func TestABarkeepAddressThatIsNotLoopbackIsNoted(t *testing.T) {
	clearSummaryEnv(t, "SLAYER_STATS_")
	t.Setenv("SLAYER_STATS_BARKEEP", "http://example.org:1234")
	t.Setenv("SLAYER_STATS_BARKEEP_KIND", "proof")
	log, read := logFile(t)
	before := SummaryFailures()
	stop := startSummary("slayer", log, time.Hour, 0)
	stop()
	if Enabled() || SummaryFailures() < before+1 {
		t.Errorf("enabled %v, %d failures more; want none enabled and a failure",
			Enabled(), SummaryFailures()-before)
	}
	if !waitUntil(func() bool {
		return strings.Contains(read(), "loopback HTTP address")
	}) {
		t.Errorf("the log says %q", read())
	}
}

// TestASummaryWaitsOutAReporterStillStopping
//
//	tests: startSummary
//	behaviour: while an earlier reporter is still stopping no summary starts, and nothing is left enabled
//	anti-test of: TestASummaryWithNoLogStillSends
//	added: 2026-12-10
//
// The failure is logged.
func TestASummaryWaitsOutAReporterStillStopping(t *testing.T) {
	barkeepAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"queued":0}`)
	})
	summaryReporterActive.Store(true)
	t.Cleanup(func() { summaryReporterActive.Store(false) })
	log, read := logFile(t)
	stop := startSummary("slayer", log, time.Hour, 0)
	stop()
	if Enabled() {
		t.Error("a refused summary left observations enabled")
	}
	if !waitUntil(func() bool {
		return strings.Contains(read(), "previous reporter is still stopping")
	}) {
		t.Errorf("the log says %q", read())
	}
}

// TestABarkeepThatFailsIsAnError
//
//	tests: summaryBarkeep.Send
//	behaviour: a malformed address, refused connection, cut body, error status, long body or bad reply is an error
//	added: 2026-12-10
//
// A reply that is not a queue count is a bad reply. Nothing is sent.
func TestABarkeepThatFailsIsAnError(t *testing.T) {
	reply := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, body)
		}
	}
	faults := map[string]http.HandlerFunc{
		"a cut body": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			_, _ = io.WriteString(w, `{"queued"`)
		},
		"an error status": func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "down", http.StatusInternalServerError)
		},
		"a long body":      reply(strings.Repeat("x", 9000)),
		"not json":         reply("not json"),
		"no queue count":   reply(`{}`),
		"a negative queue": reply(`{"queued":-1}`),
	}
	for name, handler := range faults {
		server := httptest.NewServer(handler)
		sent, err := summaryBarkeep{address: server.URL, kind: "proof",
			client: server.Client()}.Send(context.Background(), "hello")
		server.Close()
		if sent || err == nil {
			t.Errorf("%s: sent %v with %v; want an error", name, sent, err)
		}
	}
	for name, address := range map[string]string{
		"a malformed address":  "http://\x7f",
		"a refused connection": "http://" + freeAddress(t),
	} {
		sent, err := summaryBarkeep{address: address, kind: "proof",
			client: &http.Client{Timeout: time.Second}}.Send(
			context.Background(), "hello")
		if sent || err == nil {
			t.Errorf("%s: sent %v with %v; want an error", name, sent, err)
		}
	}
}

// TestABarkeepIsSentToOnlyWhenNothingIsQueued
//
//	tests: summaryBarkeep.Send
//	behaviour: a Barkeep with nothing queued is said to, and one with a queue is not, with no error either way
//	anti-test of: TestABarkeepThatFailsIsAnError
//	added: 2026-12-10
func TestABarkeepIsSentToOnlyWhenNothingIsQueued(t *testing.T) {
	for queued, want := range map[string]bool{`{"queued":0}`: true,
		`{"queued":3}`: false} {
		var says atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			if r.URL.Path == "/say" {
				says.Add(1)
			}
			_, _ = io.WriteString(w, queued)
		}))
		sent, err := summaryBarkeep{address: server.URL, kind: "proof",
			client: server.Client()}.Send(context.Background(), "hello")
		server.Close()
		if err != nil || sent != want || (says.Load() == 1) != want {
			t.Errorf("%s: sent %v, said %d times, error %v", queued, sent,
				says.Load(), err)
		}
	}
}

// TestAPlainRoomNameIsAValidDestination
//
//	tests: validSummaryDestination
//	behaviour: letters, digits and the marks - _ . # make a valid room or sender name
//	added: 2026-12-10
func TestAPlainRoomNameIsAValidDestination(t *testing.T) {
	for _, name := range []string{"stats", "Room-1_a.b#c", strings.Repeat("a", 80)} {
		if !validSummaryDestination(name) {
			t.Errorf("%q was refused", name)
		}
	}
}

// TestABadRoomNameIsNotAValidDestination
//
//	tests: validSummaryDestination
//	behaviour: nothing, a name past 80 characters, or one with a space or another mark is refused
//	anti-test of: TestAPlainRoomNameIsAValidDestination
//	added: 2026-12-10
func TestABadRoomNameIsNotAValidDestination(t *testing.T) {
	for _, name := range []string{"", strings.Repeat("a", 81), "two words",
		"semi;colon", "slash/room"} {
		if validSummaryDestination(name) {
			t.Errorf("%q was accepted", name)
		}
	}
}

// TestAVendettaIsNotRunForACancelledContext
//
//	tests: summaryVendetta.Send, RunVendettaSummary
//	behaviour: a context already cancelled sends nothing and gives its error
//	anti-test of: TestSummaryVendettaRequiresExplicitDestinationAndUsesArguments
//	added: 2026-12-10
func TestAVendettaIsNotRunForACancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	sent, err := summaryVendetta{client: "/nowhere.invalid/client",
		room: "stats", sender: "tester"}.Send(ctx, "summary")
	if sent || !errors.Is(err, context.Canceled) {
		t.Errorf("Send gave %v, %v; want no send and the cancellation", sent, err)
	}
	err = RunVendettaSummary(ctx, "/nowhere.invalid/client", "tester", "stats",
		"summary")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("RunVendettaSummary gave %v; want the cancellation", err)
	}
}

// TestSummaryOutputKeepsOnlyItsFirstKilobyte
//
//	tests: limitedSummaryOutput.Write
//	behaviour: output past 1024 bytes is dropped, and every write reports all its bytes written
//	added: 2026-12-10
func TestSummaryOutputKeepsOnlyItsFirstKilobyte(t *testing.T) {
	var out limitedSummaryOutput
	for _, size := range []int{700, 700, 10} {
		if n, err := out.Write([]byte(strings.Repeat("x", size))); n != size ||
			err != nil {
			t.Errorf("a write of %d gave %d, %v", size, n, err)
		}
	}
	if out.Len() != 1024 {
		t.Errorf("kept %d bytes; want 1024", out.Len())
	}
}

// TestSummaryOutputKeepsAShortWriteWhole
//
//	tests: limitedSummaryOutput.Write
//	behaviour: output under the limit is kept whole
//	anti-test of: TestSummaryOutputKeepsOnlyItsFirstKilobyte
//	added: 2026-12-10
func TestSummaryOutputKeepsAShortWriteWhole(t *testing.T) {
	var out limitedSummaryOutput
	_, _ = out.Write([]byte("cut to the longest"))
	if out.String() != "cut to the longest" {
		t.Errorf("kept %q", out.String())
	}
}

// TestACompactSummaryWithNoSemicolonIsCutWithDots
//
//	tests: CompactSummary
//	behaviour: a long summary with no field to cut at is cut to the limit and ends in dots
//	added: 2026-12-10
func TestACompactSummaryWithNoSemicolonIsCutWithDots(t *testing.T) {
	got := CompactSummary(strings.Repeat("x", 300))
	if len(got) != 190 || !strings.HasSuffix(got, "...") {
		t.Errorf("got %d bytes ending %q; want 190 ending in dots", len(got),
			got[len(got)-5:])
	}
}

// TestACompactSummaryUnderTheLimitIsUnchanged
//
//	tests: CompactSummary
//	behaviour: a summary within the limit comes back as it was
//	anti-test of: TestACompactSummaryWithNoSemicolonIsCutWithDots
//	added: 2026-12-10
func TestACompactSummaryUnderTheLimitIsUnchanged(t *testing.T) {
	const short = "slayer: 3 frames; RSS 1G"
	if got := CompactSummary(short); got != short {
		t.Errorf("got %q; want %q", got, short)
	}
}
