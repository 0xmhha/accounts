//go:build !windows

package vault

import "fmt"

// DPAPIBackend (Windows Data Protection API) is only implemented on Windows. On
// other platforms it errors so cross-platform code compiles but fails clearly.
type DPAPIBackend struct{}

var errDPAPIUnsupported = fmt.Errorf("vault: DPAPI backend is only available on Windows")

// NewDPAPIBackend returns a backend that errors on every operation off Windows.
func NewDPAPIBackend(_ string) (*DPAPIBackend, error) { return &DPAPIBackend{}, nil }

func (*DPAPIBackend) Write(string, []byte) error  { return errDPAPIUnsupported }
func (*DPAPIBackend) Read(string) ([]byte, error) { return nil, errDPAPIUnsupported }
func (*DPAPIBackend) List() ([]string, error)     { return nil, errDPAPIUnsupported }
func (*DPAPIBackend) Delete(string) error         { return errDPAPIUnsupported }
