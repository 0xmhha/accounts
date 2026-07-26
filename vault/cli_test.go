package vault

import (
	"strings"
	"testing"
)

func TestSecurityNotFound(t *testing.T) {
	cases := []struct {
		code int
		want bool
	}{
		{44, true},   // errSecItemNotFound
		{1, false},   // generic failure
		{0, false},   // success is never "not found"
		{-1, false},  // process failed to start (binary missing)
		{128, false}, // other
	}
	for _, c := range cases {
		if got := securityNotFound(c.code); got != c.want {
			t.Errorf("securityNotFound(%d) = %v, want %v", c.code, got, c.want)
		}
	}
}

func TestSecretToolNotFound(t *testing.T) {
	cases := []struct {
		code   int
		stderr string
		want   bool
	}{
		{1, "", true},                                  // absent: exit 1, no diagnostic
		{1, "  \n", true},                              // whitespace-only stderr still absent
		{1, "No such secret service", false},           // real failure with a message
		{1, "Cannot create item in a locked collection", false},
		{0, "", false},  // success
		{-1, "", false}, // binary missing (could not start)
	}
	for _, c := range cases {
		if got := secretToolNotFound(c.code, []byte(c.stderr)); got != c.want {
			t.Errorf("secretToolNotFound(%d, %q) = %v, want %v", c.code, c.stderr, got, c.want)
		}
	}
}

func TestRunCLIStartFailure(t *testing.T) {
	// A binary that does not exist must yield code -1 and a surfaced error, never
	// a silent success.
	_, _, code, err := runCLI(nil, "vault-nonexistent-binary-9x8z")
	if err == nil {
		t.Fatal("expected error running a missing binary")
	}
	if code != -1 {
		t.Fatalf("code = %d, want -1 for a process that could not start", code)
	}
	if !strings.Contains(err.Error(), "exit -1") {
		t.Errorf("error %q should record exit -1", err.Error())
	}
}

func TestRunCLIStdin(t *testing.T) {
	// `cat` echoes stdin to stdout: exercises the input path and stdout capture.
	out, _, code, err := runCLI([]byte("payload"), "cat")
	if err != nil {
		t.Fatalf("cat: %v", err)
	}
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if string(out) != "payload" {
		t.Errorf("stdout = %q, want %q", out, "payload")
	}
}
