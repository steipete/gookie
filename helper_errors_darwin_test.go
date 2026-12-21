//go:build darwin && !ios

package sweetcookie

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCredentialHelperFailure(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		timeout      time.Duration
	}{
		{"deadline", "exec /bin/sleep 2", 50 * time.Millisecond},
		{"diagnostic", "echo unavailable >&2\nexit 1", 2 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "security"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			_, err := macosReadKeychainPassword(tc.timeout, "example", "test")
			if err == nil {
				t.Fatal("expected helper error")
			}
			if tc.name == "diagnostic" && !strings.Contains(err.Error(), "unavailable") {
				t.Fatalf("lost diagnostic: %v", err)
			}
		})
	}
}
