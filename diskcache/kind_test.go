package diskcache

import (
	"strings"
	"testing"
)

// TestNewKindDeclaresAKind
//
//	tests: newKind, KindNamed
//	behaviour: a kind declared with a name, cap and reason is found by name
//	added: 2026-11-14
func TestNewKindDeclaresAKind(t *testing.T) {
	made := testKind(t, "kind-declared")
	found, err := KindNamed("kind-declared")
	if err != nil || found != made || made.Cap() != testCap ||
		made.Why() != "a test's" || made.Name() != "kind-declared" {
		t.Fatalf("declared %v, found %v, %v", made, found, err)
	}
}

// TestNewKindRefusesNamesThatAreNotWords
//
//	tests: newKind
//	behaviour: a name that is not one plain word is refused
//	anti-test of: TestNewKindDeclaresAKind
//	added: 2026-11-14
func TestNewKindRefusesNamesThatAreNotWords(t *testing.T) {
	for _, name := range []string{"", "Upper", "a/b", "-lead", "trail-",
		"two words", "dot.ted"} {
		if _, err := newKind(name, testCap, "why"); err == nil {
			t.Errorf("kind %q was declared", name)
		}
	}
}

// TestNewKindRefusesNoCapAndNoReason
//
//	tests: newKind
//	behaviour: a kind with no cap or no reason is refused
//	anti-test of: TestNewKindDeclaresAKind
//	added: 2026-11-14
func TestNewKindRefusesNoCapAndNoReason(t *testing.T) {
	for _, each := range []struct {
		cap int64
		why string
	}{{0, "why"}, {-1, "why"}, {testCap, " "}} {
		if _, err := newKind("kind-uncapped", each.cap, each.why); err == nil {
			t.Errorf("cap %d, reason %q was declared", each.cap, each.why)
		}
	}
}

// TestNewKindTakesTheSameDeclarationTwice
//
//	tests: newKind
//	behaviour: the same declaration made twice is taken, not refused
//	added: 2026-11-14
func TestNewKindTakesTheSameDeclarationTwice(t *testing.T) {
	testKind(t, "kind-twice")
	if _, err := newKind("kind-twice", testCap, "a test's"); err != nil {
		t.Fatalf("the same declaration twice was refused: %v", err)
	}
}

// TestNewKindRefusesOneNameWithTwoCaps
//
//	tests: newKind
//	behaviour: one name declared with two caps is refused
//	anti-test of: TestNewKindTakesTheSameDeclarationTwice
//	added: 2026-11-14
func TestNewKindRefusesOneNameWithTwoCaps(t *testing.T) {
	testKind(t, "kind-two-caps")
	if _, err := newKind("kind-two-caps", testCap+1, "a test's"); err == nil {
		t.Fatal("one name was declared with two caps")
	}
}

// TestMustKindPanicsOnAMistake
//
//	tests: MustKind
//	behaviour: a declaration newKind refuses stops the program
//	anti-test of: TestMustKindDeclaresAGoodOne
//	added: 2026-11-14
func TestMustKindPanicsOnAMistake(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a bad declaration did not panic")
		}
	}()
	MustKind("Bad Name", testCap, "why")
}

// TestMustKindDeclaresAGoodOne
//
//	tests: MustKind
//	behaviour: a good declaration gives its kind
//	added: 2026-11-14
func TestMustKindDeclaresAGoodOne(t *testing.T) {
	if made := MustKind("kind-must", testCap, "why"); made.Name() != "kind-must" {
		t.Fatalf("declared %v", made)
	}
}

// TestKindsAreInNameOrder
//
//	tests: Kinds
//	behaviour: the declared kinds are listed in name order
//	added: 2026-11-14
func TestKindsAreInNameOrder(t *testing.T) {
	testKind(t, "kind-order-b")
	testKind(t, "kind-order-a")
	var names []string
	for _, each := range Kinds() {
		names = append(names, each.Name())
	}
	listed := strings.Join(names, " ")
	if !strings.Contains(listed, "kind-order-a kind-order-b") {
		t.Fatalf("kinds %s", listed)
	}
}

// TestKindNamedRefusesAnUndeclaredName
//
//	tests: KindNamed
//	behaviour: a name nobody declared is refused
//	anti-test of: TestNewKindDeclaresAKind
//	added: 2026-11-14
func TestKindNamedRefusesAnUndeclaredName(t *testing.T) {
	testKind(t, "kind-known")
	_, err := KindNamed("kind-never-declared")
	if err == nil || !strings.Contains(err.Error(), "kind-known") {
		t.Fatalf("an undeclared kind was found, or the kinds unsaid: %v",
			err)
	}
}

// TestKindsDoNotListARefusedDeclaration
//
//	tests: Kinds
//	behaviour: a declaration that was refused is not listed
//	anti-test of: TestKindsAreInNameOrder
//	added: 2026-11-14
func TestKindsDoNotListARefusedDeclaration(t *testing.T) {
	if _, err := newKind("kind-refused", 0, "why"); err == nil {
		t.Fatal("a kind of no cap was declared")
	}
	for _, each := range Kinds() {
		if each.Name() == "kind-refused" {
			t.Fatal("a refused declaration was listed")
		}
	}
}
