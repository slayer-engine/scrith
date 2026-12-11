package diskcache

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// TestPutThenGetIsByteForByte
//
//	tests: Store.Put, Store.Get
//	behaviour: a payload put under a key is got back byte for byte with the time it was written
//	added: 2026-11-14
func TestPutThenGetIsByteForByte(t *testing.T) {
	store, _ := testStore(t, "store-exact")
	key := NewKey(store.kind).Text("width", "640")
	want := payload(entryBytes)
	if err := store.Put(key, want); err != nil {
		t.Fatal(err)
	}
	hit, err := store.Get(key)
	if err != nil || !hit.Found() || !bytes.Equal(hit.Payload(), want) ||
		!hit.Written().Equal(started) || hit.Why() != "" {
		t.Fatalf("hit %v, %v", hit, err)
	}
}

// TestGetMissesAKeyOneByteAway
//
//	tests: Store.Get
//	behaviour: a key one byte from the one put is a miss
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetMissesAKeyOneByteAway(t *testing.T) {
	store, _ := testStore(t, "store-near")
	nearKey := NewKey(store.kind).Bytes("set", []byte("abc"))
	if err := store.Put(nearKey,
		payload(entryBytes)); err != nil {
		t.Fatal(err)
	}
	awayKey := NewKey(store.kind).Bytes("set", []byte("abd"))
	hit, err := store.Get(awayKey)
	if err != nil || hit.Found() || hit.Why() != "no entry" ||
		hit.Payload() != nil {
		t.Fatalf("a key one byte away was served: %v, %v", hit, err)
	}
}

// TestGetRefusesAnotherKindsKey
//
//	tests: Store.Get
//	behaviour: a key of another kind is refused
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetRefusesAnotherKindsKey(t *testing.T) {
	store, _ := testStore(t, "store-mine")
	other := NewKey(testKind(t, "store-theirs"))
	if _, err := store.Get(other); err == nil {
		t.Fatal("another kind's key was read")
	}
	if err := store.Put(other, nil); err == nil {
		t.Fatal("another kind's key was written")
	}
}

// TestGetAndPutRefuseAKeyWithARefusal
//
//	tests: Store.Get, Store.Put
//	behaviour: a key that carries a refusal is refused by Get and Put
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetAndPutRefuseAKeyWithARefusal(t *testing.T) {
	store, _ := testStore(t, "store-refused")
	key := NewKey(store.kind).Text("a", "1").Text("a", "1")
	if _, err := store.Get(key); err == nil {
		t.Fatal("a refused key was read")
	}
	if err := store.Put(key, nil); err == nil {
		t.Fatal("a refused key was written")
	}
}

// spoiled puts an entry, changes its file as told, and is the Get after.
func spoiled(t *testing.T, name string, change func([]byte) []byte) Hit {
	t.Helper()
	store, _ := testStore(t, name)
	key := NewKey(store.kind).Text("a", "1")
	if err := store.Put(key, payload(entryBytes)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(store.path(key))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.path(key), change(raw), fileMode); err != nil {
		t.Fatal(err)
	}
	hit, err := store.Get(key)
	if err != nil {
		t.Fatal(err)
	}
	return hit
}

// TestGetMissesAPayloadChangedOnDisk
//
//	tests: Store.Get
//	behaviour: an entry whose payload was changed on disk is a miss
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetMissesAPayloadChangedOnDisk(t *testing.T) {
	hit := spoiled(t, "store-changed", func(raw []byte) []byte {
		raw[len(raw)-1] ^= 1
		return raw
	})
	if hit.Found() || !strings.Contains(hit.Why(), "sha256") {
		t.Fatalf("a changed payload was served: %v", hit)
	}
}

// TestGetMissesATornEntry
//
//	tests: Store.Get
//	behaviour: an entry cut short is a miss
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetMissesATornEntry(t *testing.T) {
	hit := spoiled(t, "store-torn", func(raw []byte) []byte {
		return raw[:len(raw)-1]
	})
	if hit.Found() || hit.Why() != errTorn.Error() {
		t.Fatalf("a torn entry was served: %v", hit)
	}
}

// TestGetMissesAnotherVersion
//
//	tests: Store.Get
//	behaviour: an entry written in another format version is a miss
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetMissesAnotherVersion(t *testing.T) {
	hit := spoiled(t, "store-version", func(raw []byte) []byte {
		return append([]byte("x"), raw...)
	})
	if hit.Found() || !strings.Contains(hit.Why(), "version") {
		t.Fatalf("another version was served: %v", hit)
	}
}

// TestGetMissesAnotherKeysEntryUnderItsName
//
//	tests: Store.Get
//	behaviour: another key's entry found under this key's name is a miss
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetMissesAnotherKeysEntryUnderItsName(t *testing.T) {
	store, _ := testStore(t, "store-collided")
	mine, theirs := NewKey(store.kind).Text("a", "1"),
		NewKey(store.kind).Text("a", "2")
	if err := store.Put(theirs, payload(entryBytes)); err != nil {
		t.Fatal(err)
	}
	mineFolder := filepath.Dir(store.path(mine))
	if err := os.MkdirAll(mineFolder, folderMode); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(store.path(theirs), store.path(mine)); err != nil {
		t.Fatal(err)
	}
	hit, err := store.Get(mine)
	if err != nil || hit.Found() || !strings.Contains(hit.Why(), "another key") {
		t.Fatalf("another key's entry was served: %v, %v", hit, err)
	}
}

// TestGetSaysAnUnreadableEntryIsAMiss
//
//	tests: Store.Get
//	behaviour: an entry that cannot be read is a miss that says why
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestGetSaysAnUnreadableEntryIsAMiss(t *testing.T) {
	store, _ := testStore(t, "store-unreadable")
	key := NewKey(store.kind).Text("a", "1")
	if err := os.MkdirAll(store.path(key), folderMode); err != nil {
		t.Fatal(err)
	}
	hit, err := store.Get(key)
	if err != nil || hit.Found() || !strings.HasPrefix(hit.Why(), "unreadable") {
		t.Fatalf("a folder was served as an entry: %v, %v", hit, err)
	}
}

// TestPutLeavesNoPartBehind
//
//	tests: Store.Put
//	behaviour: a put that succeeds leaves no part file beside the entry
//	added: 2026-11-14
func TestPutLeavesNoPartBehind(t *testing.T) {
	store, _ := testStore(t, "store-parts")
	if err := store.Put(NewKey(store.kind).Text("a", "1"), nil); err != nil {
		t.Fatal(err)
	}
	_, parts, err := store.listed()
	if err != nil || len(parts) != nothing {
		t.Fatalf("parts %v, %v", parts, err)
	}
}

// TestPutSaysWhenItCannotWrite
//
//	tests: Store.Put
//	behaviour: a put into a folder that cannot be written is an error
//	anti-test of: TestPutThenGetIsByteForByte
//	added: 2026-11-14
func TestPutSaysWhenItCannotWrite(t *testing.T) {
	store, _ := testStore(t, "store-blocked")
	key := NewKey(store.kind).Text("a", "1")
	fan := filepath.Dir(store.path(key))
	if err := os.WriteFile(fan, nil, fileMode); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(key, nil); err == nil {
		t.Fatal("a put where a file stands in for its folder succeeded")
	}
}

// TestPutSaysWhenItCannotRename
//
//	tests: Store.Put
//	behaviour: a put whose part cannot be renamed into place is an error and leaves no part
//	anti-test of: TestPutLeavesNoPartBehind
//	added: 2026-11-14
func TestPutSaysWhenItCannotRename(t *testing.T) {
	store, _ := testStore(t, "store-unrenamed")
	key := NewKey(store.kind).Text("a", "1")
	fullPath := filepath.Join(store.path(key), "full")
	if err := os.MkdirAll(fullPath,
		folderMode); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(key, nil); err == nil {
		t.Fatal("a rename onto a full folder succeeded")
	}
	_, parts, _ := store.listed()
	if len(parts) != nothing {
		t.Fatalf("a failed put left %v", parts)
	}
}

// TestManyWritersOfOneKeyAgree
//
//	tests: Store.Put, Store.Get
//	behaviour: many writers of one key and payload leave one whole entry
//	added: 2026-11-14
func TestManyWritersOfOneKeyAgree(t *testing.T) {
	store, _ := testStore(t, "store-writers")
	key := NewKey(store.kind).Text("a", "1")
	want := payload(entryBytes)
	var group sync.WaitGroup
	for range entryBytes {
		group.Go(func() {
			if err := store.Put(key, want); err != nil {
				t.Error(err)
			}
			hit, err := store.Get(key)
			if err != nil || (hit.Found() && !bytes.Equal(hit.Payload(), want)) {
				t.Errorf("a reader saw %v, %v", hit, err)
			}
		})
	}
	group.Wait()
	hit, _ := store.Get(key)
	if !hit.Found() || !bytes.Equal(hit.Payload(), want) {
		t.Fatalf("after the writers: %v", hit)
	}
}

// TestOpenRefusesARelativeHome
//
//	tests: Open
//	behaviour: a relative home is refused
//	anti-test of: TestOpenMakesTheKindsFolderUnderTheHome
//	added: 2026-11-14
func TestOpenRefusesARelativeHome(t *testing.T) {
	if _, err := Open("cache", testKind(t, "store-relative")); err == nil {
		t.Fatal("a relative home was opened")
	}
}

// TestOpenRefusesAnUndeclaredKind
//
//	tests: Open
//	behaviour: a kind nobody declared is refused
//	anti-test of: TestOpenMakesTheKindsFolderUnderTheHome
//	added: 2026-11-14
func TestOpenRefusesAnUndeclaredKind(t *testing.T) {
	if _, err := Open(t.TempDir(), Kind{name: "never-declared"}); err == nil {
		t.Fatal("an undeclared kind was opened")
	}
}

// TestOpenMakesTheKindsFolderUnderTheHome
//
//	tests: Open
//	behaviour: opening a declared kind makes its folder under the home
//	added: 2026-11-14
func TestOpenMakesTheKindsFolderUnderTheHome(t *testing.T) {
	home := t.TempDir()
	store, err := Open(home, testKind(t, "store-opened"))
	if err != nil || store.Folder() != filepath.Join(home, "store-opened") {
		t.Fatalf("store %v, %v", store, err)
	}
	if info, err := os.Stat(store.Folder()); err != nil || !info.IsDir() {
		t.Fatalf("no folder: %v", err)
	}
}

// TestOpenSaysWhenTheFolderCannotBeMade
//
//	tests: Open
//	behaviour: a folder that cannot be made is an error
//	anti-test of: TestOpenMakesTheKindsFolderUnderTheHome
//	added: 2026-11-14
func TestOpenSaysWhenTheFolderCannotBeMade(t *testing.T) {
	home := t.TempDir()
	kind := testKind(t, "store-unmade")
	unmade := filepath.Join(home, kind.Name())
	if err := os.WriteFile(unmade, nil,
		fileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(home, kind); err == nil {
		t.Fatal("a file where the folder goes was opened")
	}
}

// TestManyWritersOfDifferentPayloadsNeverMix
//
//	tests: Store.Put, Store.Get
//	behaviour: many writers of one key with different payloads leave one whole payload, never a mixture
//	anti-test of: TestManyWritersOfOneKeyAgree
//	added: 2026-11-14
func TestManyWritersOfDifferentPayloadsNeverMix(t *testing.T) {
	store, _ := testStore(t, "store-mixed")
	key := NewKey(store.kind).Text("a", "1")
	ones, twos := payload(entryBytes), bytes.Repeat([]byte{1}, entryBytes)
	var group sync.WaitGroup
	for i := range entryBytes {
		group.Go(func() {
			want := ones
			if i%2 == 1 {
				want = twos
			}
			if err := store.Put(key, want); err != nil {
				t.Error(err)
			}
			hit, err := store.Get(key)
			if err != nil || (!hit.Found() && hit.Why() != "no entry") ||
				(hit.Found() && !bytes.Equal(hit.Payload(), ones) &&
					!bytes.Equal(hit.Payload(), twos)) {
				t.Errorf("a reader saw %v, %v", hit, err)
			}
		})
	}
	group.Wait()
}
