//go:build darwin

package vault

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os/exec"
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
// indexedstore_test.go via a fake itemStore.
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

func (s *securityStore) security(args ...string) ([]byte, error) {
	cmd := exec.Command("security", args...)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("security %s: %w: %s", args[0], err, strings.TrimSpace(errBuf.String()))
	}
	return out.Bytes(), nil
}

func (s *securityStore) setItem(account string, data []byte) error {
	enc := base64.StdEncoding.EncodeToString(data)
	_, err := s.security("add-generic-password", "-U", "-s", s.service, "-a", account, "-w", enc)
	return err
}

func (s *securityStore) getItem(account string) ([]byte, error) {
	out, err := s.security("find-generic-password", "-s", s.service, "-a", account, "-w")
	if err != nil {
		return nil, ErrNotFound
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
}

func (s *securityStore) delItem(account string) error {
	_, err := s.security("delete-generic-password", "-s", s.service, "-a", account)
	return err
}
