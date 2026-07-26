//go:build linux

package vault

import (
	"encoding/base64"
	"strings"
)

// KeychainBackend stores keystores in the freedesktop Secret Service (GNOME
// Keyring, KWallet via its Secret Service interface, etc.) through the libsecret
// `secret-tool` CLI. The stored value is the (already password-encrypted)
// keystore document, base64-encoded. List is backed by the shared index entry
// (see indexedStore).
//
// Requires the `secret-tool` binary (Debian/Ubuntu: libsecret-tools, Fedora:
// libsecret). If it is missing or no Secret Service is running, operations
// return an error rather than reporting "not found". Not exercised in CI (it
// needs a live keyring daemon); the reusable logic is covered by
// indexedstore_test.go via a fake itemStore, and the not-found classification by
// cli_test.go.
type KeychainBackend struct {
	indexedStore
}

// NewKeychainBackend returns a keychain backend under the given service name
// (used as the "service" attribute, e.g. "com.0xmhha.accounts").
func NewKeychainBackend(service string) *KeychainBackend {
	return &KeychainBackend{indexedStore{store: &secretToolStore{service: service}}}
}

// secretToolStore implements itemStore via the libsecret `secret-tool` CLI.
type secretToolStore struct{ service string }

func (s *secretToolStore) setItem(account string, data []byte) error {
	// secret-tool reads the secret from stdin; base64 keeps it single-line text.
	enc := base64.StdEncoding.EncodeToString(data)
	label := s.service + "/" + account
	_, _, _, err := runCLI([]byte(enc), "secret-tool", "store", "--label="+label, "service", s.service, "account", account)
	return err
}

func (s *secretToolStore) getItem(account string) ([]byte, error) {
	out, errBuf, code, err := runCLI(nil, "secret-tool", "lookup", "service", s.service, "account", account)
	if err != nil {
		if secretToolNotFound(code, errBuf) {
			return nil, ErrNotFound
		}
		return nil, err // real store error (no service / locked) — surfaced
	}
	dec, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if decErr != nil {
		return nil, decErr
	}
	return dec, nil
}

func (s *secretToolStore) delItem(account string) error {
	// `clear` exits 1 with empty stderr when nothing matched (same signal as a
	// missing lookup), so classify that as ErrNotFound to stay consistent with
	// the macOS and file backends; a message on stderr means a real failure.
	_, errBuf, code, err := runCLI(nil, "secret-tool", "clear", "service", s.service, "account", account)
	if err != nil {
		if secretToolNotFound(code, errBuf) {
			return ErrNotFound
		}
		return err
	}
	return nil
}
