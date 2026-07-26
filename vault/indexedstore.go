package vault

import "strings"

// itemStore is a flat secret key/value store of already-password-encrypted
// keystore blobs, keyed by an account name. Implementations wrap an OS secret
// service (macOS security CLI, Linux libsecret). getItem MUST return ErrNotFound
// when the account is absent; delItem's error is treated as "not found".
//
// Splitting this out from indexedStore keeps the reusable index/List logic (the
// error-prone part) platform-independent and unit-testable with a fake store,
// so it is exercised in CI on any OS — not only where the real CLI exists.
type itemStore interface {
	setItem(account string, data []byte) error
	getItem(account string) ([]byte, error)
	delItem(account string) error
}

// indexAccount is the reserved account name holding the newline-delimited set of
// stored ids. OS secret services have no portable "list items" primitive, so we
// maintain this index ourselves. It is filtered out of Vault.List by not being a
// valid address.
const indexAccount = "__index__"

// indexedStore adapts an itemStore to the Backend interface, adding List support
// via the index entry. Backends that wrap an OS secret CLI embed it.
type indexedStore struct{ store itemStore }

func (b *indexedStore) readIndex() map[string]bool {
	set := map[string]bool{}
	data, err := b.store.getItem(indexAccount)
	if err != nil {
		return set
	}
	for _, id := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if id != "" {
			set[id] = true
		}
	}
	return set
}

func (b *indexedStore) writeIndex(set map[string]bool) error {
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	return b.store.setItem(indexAccount, []byte(strings.Join(ids, "\n")))
}

func (b *indexedStore) Write(id string, data []byte) error {
	if err := b.store.setItem(id, data); err != nil {
		return err
	}
	set := b.readIndex()
	set[id] = true
	return b.writeIndex(set)
}

func (b *indexedStore) Read(id string) ([]byte, error) {
	return b.store.getItem(id)
}

func (b *indexedStore) Delete(id string) error {
	// Surface the underlying store's error verbatim: delItem returns ErrNotFound
	// for a genuinely absent id and a real error for a store failure (locked
	// keyring, missing daemon). Collapsing both to ErrNotFound would hide a
	// broken store behind a benign "not found".
	if err := b.store.delItem(id); err != nil {
		return err
	}
	set := b.readIndex()
	delete(set, id)
	return b.writeIndex(set)
}

func (b *indexedStore) List() ([]string, error) {
	set := b.readIndex()
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	return ids, nil
}
