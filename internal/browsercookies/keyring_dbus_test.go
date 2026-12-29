//go:build !windows && !darwin

// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browsercookies

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSecretToolLookupTrimsTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "secret-tool")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'hunter2\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	if got := secretToolLookup(context.Background(), "test-app"); got != "hunter2" {
		t.Fatalf("secretToolLookup = %q, want %q", got, "hunter2")
	}
}
