package vault

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// runCLI is the single choke point the OS-secret-service backends use to invoke
// their helper binary. It feeds input to stdin when non-nil and returns stdout,
// stderr, and the process exit code. The exit code is -1 when the process could
// not start at all (e.g. the binary is not on PATH) — which callers must treat
// as a store error, never as "item not found". Keeping this in one shared,
// platform-independent place lets the not-found classifiers below be unit-tested
// on any OS.
func runCLI(input []byte, name string, args ...string) (stdout, stderr []byte, code int, err error) {
	cmd := exec.Command(name, args...)
	if input != nil {
		cmd.Stdin = bytes.NewReader(input)
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	runErr := cmd.Run()
	if runErr == nil {
		return out.Bytes(), errBuf.Bytes(), 0, nil
	}
	code = -1
	var ee *exec.ExitError
	if errors.As(runErr, &ee) {
		code = ee.ExitCode()
	}
	label := name
	if len(args) > 0 {
		label = name + " " + args[0]
	}
	wrapped := fmt.Errorf("vault: %s failed (exit %d): %w: %s", label, code, runErr, strings.TrimSpace(errBuf.String()))
	return out.Bytes(), errBuf.Bytes(), code, wrapped
}

// securityNotFound reports whether a failed macOS `security` lookup/delete means
// the item is genuinely absent. The tool returns exit code 44
// (errSecItemNotFound) only in that case; any other failure (locked keychain,
// denied access, missing binary) is a real store error that must be surfaced,
// not reported as "not found".
func securityNotFound(code int) bool { return code == 44 }

// secretToolNotFound reports whether a failed libsecret `secret-tool lookup`
// means the item is genuinely absent. secret-tool exits 1 with no diagnostic on
// stderr when the attribute set matches nothing; real failures (no Secret
// Service running, locked collection, D-Bus error) exit 1 but write a message to
// stderr, so a non-empty stderr signals a store error rather than absence.
func secretToolNotFound(code int, stderr []byte) bool {
	return code == 1 && len(bytes.TrimSpace(stderr)) == 0
}
