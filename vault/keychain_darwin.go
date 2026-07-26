//go:build darwin

package vault

import (
	"encoding/base64"
	"strings"
)

// KeychainBackend stores keystores in the macOS login keychain as generic
// passwords under a service name. The stored value is the (already
// password-encrypted) keystore document, base64-encoded. List is backed by the
// shared index entry (see indexedStore).
//
// Note: this shells out to the `security` CLI; the value is visible to `ps`
// while the command runs, but it is already password-encrypted. Not exercised
// in CI (it touches the real login keychain); the reusable logic is covered by
// indexedstore_test.go via a fake itemStore, and the not-found classification by
// cli_test.go.
type KeychainBackend struct {
	indexedStore
}

// NewKeychainBackend returns a keychain backend under the given service name
// (e.g. "com.0xmhha.accounts").
func NewKeychainBackend(service string) *KeychainBackend {
	return &KeychainBackend{indexedStore{store: &securityStore{service: service}}}
}

// securityStore implements itemStore via the macOS `security` CLI.
type securityStore struct{ service string }

func (s *securityStore) setItem(account string, data []byte) error {
	enc := base64.StdEncoding.EncodeToString(data)
	_, _, _, err := runCLI(nil, "security", "add-generic-password", "-U", "-s", s.service, "-a", account, "-w", enc)
	return err
}

func (s *securityStore) getItem(account string) ([]byte, error) {
	out, _, code, err := runCLI(nil, "security", "find-generic-password", "-s", s.service, "-a", account, "-w")
	if err != nil {
		if securityNotFound(code) {
			return nil, ErrNotFound
		}
		return nil, err // real store error (locked/denied) — surfaced, not swallowed
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
}

func (s *securityStore) delItem(account string) error {
	_, _, code, err := runCLI(nil, "security", "delete-generic-password", "-s", s.service, "-a", account)
	if err != nil {
		if securityNotFound(code) {
			return ErrNotFound
		}
		return err
	}
	return nil
}
