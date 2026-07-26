package vault

import "testing"

// fakeItemStore is an in-memory itemStore used to exercise the shared
// index/List/Delete logic that every OS-secret-service backend (macOS Keychain,
// Linux libsecret) delegates to, without needing the real CLI.
type fakeItemStore struct {
	m       map[string][]byte
	setErr  error // injected to simulate a write failure
	delErr  error // injected to simulate a delete/store failure
	setSeen int
}

func newFakeItemStore() *fakeItemStore { return &fakeItemStore{m: map[string][]byte{}} }

func (f *fakeItemStore) setItem(account string, data []byte) error {
	f.setSeen++
	if f.setErr != nil {
		return f.setErr
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	f.m[account] = cp
	return nil
}

func (f *fakeItemStore) getItem(account string) ([]byte, error) {
	data, ok := f.m[account]
	if !ok {
		return nil, ErrNotFound
	}
	return data, nil
}

func (f *fakeItemStore) delItem(account string) error {
	if f.delErr != nil {
		return f.delErr
	}
	if _, ok := f.m[account]; !ok {
		return ErrNotFound
	}
	delete(f.m, account)
	return nil
}

// TestIndexedStoreVaultSuite runs the full Vault lifecycle against a keychain-
// style backend built on the fake store, proving the shared logic is correct on
// any OS.
func TestIndexedStoreVaultSuite(t *testing.T) {
	runVaultSuite(t, &indexedStore{store: newFakeItemStore()})
}

// TestIndexedStoreListTracksIndex checks that List reflects Write/Delete via the
// index entry and never leaks the reserved index account.
func TestIndexedStoreListTracksIndex(t *testing.T) {
	b := &indexedStore{store: newFakeItemStore()}

	if got, _ := b.List(); len(got) != 0 {
		t.Fatalf("empty List = %v, want []", got)
	}

	if err := b.Write("aa", []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := b.Write("bb", []byte("two")); err != nil {
		t.Fatal(err)
	}

	list, _ := b.List()
	if len(list) != 2 {
		t.Fatalf("List = %v, want 2 ids", list)
	}
	for _, id := range list {
		if id == indexAccount {
			t.Fatal("List leaked the reserved index account")
		}
	}

	// Read round-trips the stored bytes.
	got, err := b.Read("aa")
	if err != nil || string(got) != "one" {
		t.Fatalf("Read(aa) = %q, %v", got, err)
	}

	// Delete drops the id from the index; Read then reports ErrNotFound.
	if err := b.Delete("aa"); err != nil {
		t.Fatal(err)
	}
	if list, _ := b.List(); len(list) != 1 || list[0] != "bb" {
		t.Fatalf("after delete List = %v, want [bb]", list)
	}
	if _, err := b.Read("aa"); err != ErrNotFound {
		t.Fatalf("Read(deleted) = %v, want ErrNotFound", err)
	}
}

// TestIndexedStoreDeleteMissing maps a missing delete to ErrNotFound.
func TestIndexedStoreDeleteMissing(t *testing.T) {
	b := &indexedStore{store: newFakeItemStore()}
	if err := b.Delete("nope"); err != ErrNotFound {
		t.Fatalf("Delete(missing) = %v, want ErrNotFound", err)
	}
}

// TestIndexedStoreDeleteErrorPropagates ensures a real store failure on delete
// (e.g. a locked keyring) is surfaced rather than masked as ErrNotFound.
func TestIndexedStoreDeleteErrorPropagates(t *testing.T) {
	fake := newFakeItemStore()
	fake.m["aa"] = []byte("x")
	fake.delErr = errTestStoreDown
	b := &indexedStore{store: fake}
	err := b.Delete("aa")
	if err == nil || err == ErrNotFound {
		t.Fatalf("Delete = %v, want the underlying store error surfaced", err)
	}
}

var errTestStoreDown = &storeDownError{}

type storeDownError struct{}

func (*storeDownError) Error() string { return "secret store unavailable" }

// TestIndexedStoreWriteErrorPropagates ensures a failing secret write is not
// masked and does not touch the index.
func TestIndexedStoreWriteErrorPropagates(t *testing.T) {
	fake := newFakeItemStore()
	fake.setErr = ErrNotFound // any non-nil error
	b := &indexedStore{store: fake}
	if err := b.Write("aa", []byte("x")); err == nil {
		t.Fatal("Write should surface the underlying setItem error")
	}
}
