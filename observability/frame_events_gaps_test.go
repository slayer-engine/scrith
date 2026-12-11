//go:build darwin || linux

package observability

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// frameNonce is a nonce of sixteen bytes of lowercase hex.
const frameNonce = "0123456789abcdef0123456789abcdef"

// frameSenderOn is a sender over the sending end of a new datagram pair,
// and the receiving end's descriptor.
func frameSenderOn(t *testing.T) (*FrameSender, int) {
	t.Helper()
	send, recv, _ := eventPair(t)
	sender, err := NewFrameSender(send, frameNonce, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	return sender, recv
}

// receivedPacket is the packet waiting at a descriptor, or the error that
// there is none.
func receivedPacket(recv int) (FramePacket, error) {
	var buffer [MaxFramePacket]byte
	var packet FramePacket
	n, _, err := unix.Recvfrom(recv, buffer[:], unix.MSG_DONTWAIT)
	if err != nil {
		return packet, err
	}
	return packet, json.Unmarshal(buffer[:n], &packet)
}

// TestAnInstalledSenderReceivesTheFramesEmitted
//
//	tests: InstallFrameSender, EmitFrame, FrameEventsEnabled
//	behaviour: with a sender installed frames are enabled and delivered, and after its stop they are neither
//	added: 2026-12-10
func TestAnInstalledSenderReceivesTheFramesEmitted(t *testing.T) {
	sender, recv := frameSenderOn(t)
	stop, err := InstallFrameSender(sender)
	if err != nil {
		t.Fatal(err)
	}
	if !FrameEventsEnabled() {
		t.Error("frame events were not enabled with a sender installed")
	}
	EmitFrame(FrameEvent{Frame: 9})
	if packet, err := receivedPacket(recv); err != nil || packet.Kind != "frame" ||
		packet.Frame != 9 {
		t.Errorf("received %+v, %v; want frame 9", packet, err)
	}
	stop()
	if FrameEventsEnabled() {
		t.Error("frame events stayed enabled after the stop")
	}
	if packet, err := receivedPacket(recv); err != nil || packet.Kind != "end" {
		t.Errorf("received %+v, %v; want the terminal packet", packet, err)
	}
	EmitFrame(FrameEvent{Frame: 10})
	if packet, err := receivedPacket(recv); err == nil {
		t.Errorf("a frame was delivered after the stop: %+v", packet)
	}
}

// TestASecondSenderIsRefusedAndClosed
//
//	tests: InstallFrameSender
//	behaviour: a second sender, or none, is an error, and the refused sender is closed
//	anti-test of: TestAnInstalledSenderReceivesTheFramesEmitted
//	added: 2026-12-10
func TestASecondSenderIsRefusedAndClosed(t *testing.T) {
	first, _ := frameSenderOn(t)
	stop, err := InstallFrameSender(first)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	second, _ := frameSenderOn(t)
	if _, err := InstallFrameSender(second); err == nil {
		t.Error("a second sender was installed")
	}
	if second.Emit(FrameEvent{}) {
		t.Error("the refused sender was left open")
	}
	if _, err := InstallFrameSender(nil); err == nil {
		t.Error("no sender was installed")
	}
}

// TestFrameEventsStartFromTheSupervisorsHandoff
//
//	tests: startFrameEvents, StartFrameEventsFromEnv
//	behaviour: with the descriptor, sequence, attempt and nonce named the sender starts; with none, nothing does
//	added: 2026-12-10
//
// With no descriptor named nothing starts, and nothing fails.
func TestFrameEventsStartFromTheSupervisorsHandoff(t *testing.T) {
	sender, _ := frameSenderOn(t)
	named := map[string]string{
		"AZAZEL_FRAME_FD":       strconv.Itoa(sender.fd),
		"AZAZEL_FRAME_SEQUENCE": "3",
		"AZAZEL_FRAME_ATTEMPT":  "2",
		"AZAZEL_FRAME_NONCE":    frameNonce,
	}
	stop, err := startFrameEvents(func(name string) string { return named[name] },
		sender.fd)
	if err != nil || !FrameEventsEnabled() {
		t.Fatalf("the handoff gave %v, enabled %v", err, FrameEventsEnabled())
	}
	stop()
	t.Setenv("AZAZEL_FRAME_FD", "")
	stop, err = StartFrameEventsFromEnv()
	if err != nil || stop == nil || FrameEventsEnabled() {
		t.Errorf("no descriptor gave %v, enabled %v", err, FrameEventsEnabled())
	}
	stop()
}

// TestAMalformedHandoffStartsNothing
//
//	tests: startFrameEvents
//	behaviour: a wrong descriptor, a bad sequence, attempt or nonce, or a non-datagram socket is an error
//	anti-test of: TestFrameEventsStartFromTheSupervisorsHandoff
//	added: 2026-12-10
//
// A wrong descriptor is one other than the handoff. No sender starts.
func TestAMalformedHandoffStartsNothing(t *testing.T) {
	sender, _ := frameSenderOn(t)
	stream, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(stream)
	good := func() map[string]string {
		return map[string]string{
			"AZAZEL_FRAME_FD":       strconv.Itoa(sender.fd),
			"AZAZEL_FRAME_SEQUENCE": "3",
			"AZAZEL_FRAME_ATTEMPT":  "2",
			"AZAZEL_FRAME_NONCE":    frameNonce,
		}
	}
	for name, change := range map[string]func(map[string]string){
		"a descriptor that is not a number": func(m map[string]string) { m["AZAZEL_FRAME_FD"] = "four" },
		"a descriptor that is not the handoff": func(m map[string]string) {
			m["AZAZEL_FRAME_FD"] = strconv.Itoa(sender.fd + 1)
		},
		"a sequence that is not a number": func(m map[string]string) { m["AZAZEL_FRAME_SEQUENCE"] = "x" },
		"an attempt that is not a number": func(m map[string]string) { m["AZAZEL_FRAME_ATTEMPT"] = "" },
		"a nonce that is not hex":         func(m map[string]string) { m["AZAZEL_FRAME_NONCE"] = "nonce" },
		"a stream socket": func(m map[string]string) {
			m["AZAZEL_FRAME_FD"] = strconv.Itoa(stream)
		},
	} {
		named := good()
		change(named)
		handoff := sender.fd
		if name == "a stream socket" {
			handoff = stream
		}
		stop, err := startFrameEvents(func(key string) string { return named[key] },
			handoff)
		if err == nil || stop != nil || FrameEventsEnabled() {
			t.Errorf("%s: gave %v, enabled %v; want an error and nothing started",
				name, err, FrameEventsEnabled())
		}
	}
}

// TestEmitDropsWhileAnotherEmitHoldsTheSender
//
//	tests: FrameSender.Emit
//	behaviour: an emit that finds the sender held does not wait, sends nothing and counts a drop
//	added: 2026-12-10
func TestEmitDropsWhileAnotherEmitHoldsTheSender(t *testing.T) {
	sender, recv := frameSenderOn(t)
	t.Cleanup(sender.Close)
	sender.mu.Lock()
	sent := sender.Emit(FrameEvent{Frame: 1})
	sender.mu.Unlock()
	if sent || sender.Dropped() != 1 {
		t.Errorf("sent %v, dropped %d; want a drop", sent, sender.Dropped())
	}
	if packet, err := receivedPacket(recv); err == nil {
		t.Errorf("a held sender still sent %+v", packet)
	}
}

// TestEmitSendsOnceTheSenderIsFree
//
//	tests: FrameSender.Emit
//	behaviour: an emit to a sender no one holds is sent and drops nothing
//	anti-test of: TestEmitDropsWhileAnotherEmitHoldsTheSender
//	added: 2026-12-10
func TestEmitSendsOnceTheSenderIsFree(t *testing.T) {
	sender, recv := frameSenderOn(t)
	t.Cleanup(sender.Close)
	if !sender.Emit(FrameEvent{Frame: 1}) || sender.Dropped() != 0 {
		t.Errorf("a free sender dropped %d", sender.Dropped())
	}
	if _, err := receivedPacket(recv); err != nil {
		t.Errorf("nothing was received: %v", err)
	}
}

// TestAnEventThatCannotBeEncodedIsDropped
//
//	tests: FrameSender.Emit
//	behaviour: an event whose time cannot be written as JSON is dropped and counted, not sent
//	anti-test of: TestAnInstalledSenderReceivesTheFramesEmitted
//	added: 2026-12-10
func TestAnEventThatCannotBeEncodedIsDropped(t *testing.T) {
	sender, recv := frameSenderOn(t)
	t.Cleanup(sender.Close)
	past9999 := time.Date(10000, time.January, 1, 0, 0, 0, 0, time.UTC)
	if sender.Emit(FrameEvent{Frame: 1, ObservedAt: past9999}) ||
		sender.Dropped() != 1 {
		t.Errorf("an unencodable event was sent or not counted: %d",
			sender.Dropped())
	}
	if packet, err := receivedPacket(recv); err == nil {
		t.Errorf("an unencodable event reached the socket: %+v", packet)
	}
}

// TestAFrameCountedBeforeTheNilSenderStaysZero
//
//	tests: FrameSender.Dropped, FrameSender.Close, FrameSender.Emit
//	behaviour: a nil sender drops nothing, closes without effect and sends nothing
//	anti-test of: TestFrameEventBackpressureAndClosedPeerNeverBlock
//	added: 2026-12-10
func TestAFrameCountedBeforeTheNilSenderStaysZero(t *testing.T) {
	var none *FrameSender
	none.Close()
	if none.Dropped() != 0 || none.Emit(FrameEvent{}) {
		t.Error("a nil sender dropped or sent")
	}
}
