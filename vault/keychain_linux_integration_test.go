//go:build linux && keyring_integration

package vault

import "testing"

// TestKeychainIntegration exercises the real libsecret backend end to end against
// a live freedesktop Secret Service (gnome-keyring). It is gated behind the
// keyring_integration build tag and only runs in the dedicated CI job that
// provisions a headless, unlocked keyring; a plain `go test` never compiles or
// runs it. This is the runtime check the unit tests (which use a fake itemStore)
// cannot provide: it confirms the actual secret-tool argument syntax, stdin
// handling, and not-found classification work against a genuine daemon.
func TestKeychainIntegration(t *testing.T) {
	backend := NewKeychainBackend("com.0xmhha.accounts.itest")

	// Start from a clean slate in case a previous run left entries behind.
	if ids, err := backend.List(); err == nil {
		for _, id := range ids {
			_ = backend.Delete(id)
		}
	}

	// Full store/load/list/delete lifecycle against the real keyring.
	runVaultSuite(t, backend)

	// A lookup for an absent account must classify as ErrNotFound, not a store
	// error — this is the exact secret-tool exit-1/empty-stderr path.
	if _, err := backend.Read("00000000000000000000000000000000000000ff"); err != ErrNotFound {
		t.Fatalf("Read(absent) = %v, want ErrNotFound", err)
	}

	// Deleting an absent id reports ErrNotFound, matching the macOS and file
	// backends. (secret-tool clear exits 1 with empty stderr when nothing
	// matched, which delItem classifies as not-found.)
	if err := backend.Delete("00000000000000000000000000000000000000ff"); err != ErrNotFound {
		t.Fatalf("Delete(absent) = %v, want ErrNotFound", err)
	}
}
