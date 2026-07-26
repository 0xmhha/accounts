//go:build !darwin && !linux

package vault

import "fmt"

// KeychainBackend (OS Secret Service) is implemented on macOS (Keychain) and
// Linux (libsecret). On other platforms (including Windows) it returns an error
// so code depending on it fails clearly; use FileBackend there, or a PKCS#11 HSM
// signer for hardware-held keys (see package doc).
type KeychainBackend struct{}

var errKeychainUnsupported = fmt.Errorf("vault: OS keychain backend is only available on macOS and Linux (use FileBackend elsewhere)")

// NewKeychainBackend returns a backend that errors on every operation on
// unsupported platforms.
func NewKeychainBackend(_ string) *KeychainBackend { return &KeychainBackend{} }

func (*KeychainBackend) Write(string, []byte) error  { return errKeychainUnsupported }
func (*KeychainBackend) Read(string) ([]byte, error) { return nil, errKeychainUnsupported }
func (*KeychainBackend) List() ([]string, error)     { return nil, errKeychainUnsupported }
func (*KeychainBackend) Delete(string) error         { return errKeychainUnsupported }
