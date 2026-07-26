//go:build windows

package vault

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
)

// DPAPIBackend stores keystores as files whose contents are additionally
// encrypted with the Windows Data Protection API (DPAPI) at CurrentUser scope.
// This binds decryption to the logged-in Windows account on top of the
// keystore's own password encryption (defense in depth). File layout and
// listing reuse FileBackend; only the byte payload is DPAPI-wrapped.
//
// It shells out to PowerShell's System.Security.Cryptography.ProtectedData, so
// PowerShell must be on PATH. Not exercised in CI (Windows + interactive user
// profile required); the FileBackend layer it composes is covered by
// vault_test.go.
type DPAPIBackend struct {
	fb *FileBackend
}

// NewDPAPIBackend returns a DPAPI-wrapped file backend rooted at dir.
func NewDPAPIBackend(dir string) (*DPAPIBackend, error) {
	fb, err := NewFileBackend(dir)
	if err != nil {
		return nil, err
	}
	return &DPAPIBackend{fb: fb}, nil
}

func (b *DPAPIBackend) Write(id string, data []byte) error {
	prot, err := dpapi("protect", data)
	if err != nil {
		return err
	}
	return b.fb.Write(id, prot)
}

func (b *DPAPIBackend) Read(id string) ([]byte, error) {
	prot, err := b.fb.Read(id)
	if err != nil {
		return nil, err
	}
	return dpapi("unprotect", prot)
}

func (b *DPAPIBackend) List() ([]string, error) { return b.fb.List() }
func (b *DPAPIBackend) Delete(id string) error  { return b.fb.Delete(id) }

// dpapi runs the "protect" or "unprotect" operation via PowerShell. Input is fed
// as base64 on stdin and the base64 result is read from stdout, so no binary
// data crosses the command line.
func dpapi(op string, input []byte) ([]byte, error) {
	verb := "Protect"
	if op == "unprotect" {
		verb = "Unprotect"
	}
	script := "$ErrorActionPreference='Stop'; Add-Type -AssemblyName System.Security; " +
		"$b=[Convert]::FromBase64String([Console]::In.ReadToEnd().Trim()); " +
		"$o=[System.Security.Cryptography.ProtectedData]::" + verb +
		"($b,$null,[System.Security.Cryptography.DataProtectionScope]::CurrentUser); " +
		"[Console]::Out.Write([Convert]::ToBase64String($o))"

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Stdin = bytes.NewReader([]byte(base64.StdEncoding.EncodeToString(input)))
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("powershell dpapi %s: %w: %s", op, err, strings.TrimSpace(errBuf.String()))
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(out.String()))
}
