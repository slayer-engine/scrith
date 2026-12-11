package observability

import (
	"errors"
	"net"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// freeAddress is a loopback address nothing listens on.
func freeAddress(t *testing.T) string {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := probe.Addr().String()
	probe.Close()
	return address
}

// readerGiving is a mock reader that answers the metrics address and
// the profiling address, each asked for once.
func readerGiving(t *testing.T, metrics, profile string) *mocks.MockReader {
	t.Helper()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_METRICS_ADDR").Return(metrics, nil)
	reader.EXPECT().Lookup("SLAYER_PPROF_ADDR").Return(profile, nil)
	return reader
}

// TestStartServesTheAddressTheReaderGives
//
//	tests: Start
//	behaviour: the metrics address the reader names is served, and one it does not name is not
//	added: 2026-12-10
func TestStartServesTheAddressTheReaderGives(t *testing.T) {
	served, unserved := freeAddress(t), freeAddress(t)
	stop, err := Start(readerGiving(t, served, ""), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if _, err := net.Listen("tcp", served); err == nil {
		t.Error("the reader's address is not being served")
	}
	probe, err := net.Listen("tcp", unserved)
	if err != nil {
		t.Fatalf("an address the reader did not name was served: %v", err)
	}
	probe.Close()
}

// TestNamingNothingServesNothingAndARefusalIsAnError
//
//	tests: Start
//	behaviour: a reader that names nothing serves nothing, and one that refuses is an error naming its cause
//	anti-test of: TestStartServesTheAddressTheReaderGives
//	added: 2026-12-10
func TestNamingNothingServesNothingAndARefusalIsAnError(t *testing.T) {
	stop, err := Start(readerGiving(t, "", ""), "test")
	if err != nil || Enabled() {
		t.Fatalf("no addresses gave %v, enabled %v", err, Enabled())
	}
	stop()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_METRICS_ADDR").
		Return("", errors.New("config:2: bogus-key"))
	if _, err := Start(reader, "test"); err == nil ||
		!strings.Contains(err.Error(), "bogus-key") {
		t.Errorf("a refusing reader gave %v; want its error", err)
	}
}
