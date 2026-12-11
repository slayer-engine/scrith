package scrooge

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// readerSaying is a mock reader that answers the scrooge variable with
// said, once.
func readerSaying(t *testing.T, said string) *mocks.MockReader {
	t.Helper()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup(Variable).Return(said, nil)
	return reader
}

// TestAskIsTrueOnlyForOne
//
//	tests: Ask
//	behaviour: the reader saying 1 asks for scrooge; 0 and nothing do not
//	added: 2026-12-10
func TestAskIsTrueOnlyForOne(t *testing.T) {
	for said, want := range map[string]bool{"1": true, "0": false, "": false} {
		asked, err := Ask(readerSaying(t, said))
		if err != nil || asked != want {
			t.Errorf("%q gave %v, %v; want %v", said, asked, err, want)
		}
	}
}

// TestAskGivesTheReadersRefusal
//
//	tests: Ask
//	behaviour: a reader that refuses is an error from Ask, never a quiet no
//	anti-test of: TestAskIsTrueOnlyForOne
//	added: 2026-12-10
func TestAskGivesTheReadersRefusal(t *testing.T) {
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup(Variable).Return("", errors.New("config:1: bogus"))
	if asked, err := Ask(reader); err == nil || asked {
		t.Errorf("a refusing reader gave %v, %v", asked, err)
	}
}
