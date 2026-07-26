//go:build linux

package vault

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os/exec"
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
// return an error rather than silently succeeding. Not exercised in CI (it
// needs a live keyring daemon); the reusable logic is covered by
// indexedstore_test.go via a fake itemStore.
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

func (s *secretToolStore) run(input []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("secret-tool", args...)
	if input != nil {
		cmd.Stdin = bytes.NewReader(input)
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("secret-tool %s: %w: %s", args[0], err, strings.TrimSpace(errBuf.String()))
	}
	return out.Bytes(), nil
}

func (s *secretToolStore) setItem(account string, data []byte) error {
	// secret-tool reads the secret from stdin; base64 keeps it single-line text.
	enc := base64.StdEncoding.EncodeToString(data)
	label := s.service + "/" + account
	_, err := s.run([]byte(enc), "store", "--label="+label, "service", s.service, "account", account)
	return err
}

func (s *secretToolStore) getItem(account string) ([]byte, error) {
	// `lookup` exits non-zero with empty output when the attribute set is absent.
	out, err := s.run(nil, "lookup", "service", s.service, "account", account)
	if err != nil {
		return nil, ErrNotFound
	}
	dec, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if decErr != nil {
		return nil, decErr
	}
	return dec, nil
}

func (s *secretToolStore) delItem(account string) error {
	_, err := s.run(nil, "clear", "service", s.service, "account", account)
	return err
}
