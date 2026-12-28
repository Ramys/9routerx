// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadJWTSecret_RejectsWeakSecret pins the F-J1 fix: an operator-set
// JWT_SECRET below the 16-byte (128-bit) floor is rejected (returns empty, which
// makes the gateway generate a strong random secret instead) rather than being
// used verbatim for HS256 signing.
func TestLoadJWTSecret_RejectsWeakSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret") // 6 bytes — far below the floor
	got := loadJWTSecret(nil, t.TempDir())
	if got == "secret" {
		t.Fatal("weak JWT_SECRET was used verbatim; want it rejected so a strong random secret is generated")
	}
}

// TestLoadJWTSecret_AcceptsStrongSecret pins that a sufficiently long
// operator-set secret is honoured (an operator who deliberately sets a 16+ byte
// secret keeps control of it).
func TestLoadJWTSecret_AcceptsStrongSecret(t *testing.T) {
	strong := "this-is-a-strong-secret-key!!" // 29 bytes — above the 16-byte floor
	t.Setenv("JWT_SECRET", strong)
	got := loadJWTSecret(nil, t.TempDir())
	if got != strong {
		t.Fatalf("strong JWT_SECRET not honoured: got %d bytes, want the %d-byte secret verbatim", len(got), len(strong))
	}
}

// An empty secret file must not become the signing key: it is regenerated.
func TestLoadJWTSecret_RegeneratesEmptyFile(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "jwt-secret"), []byte("  \n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := loadJWTSecret(nil, dir)
	if strings.TrimSpace(got) == "" {
		t.Fatal("empty secret file was used as the signing key")
	}
}

// An empty JWT secret is a known key, so the server must refuse to boot.
func TestValidateRejectsEmptyJWTSecret(t *testing.T) {
	cfg := &Config{dataDir: t.TempDir(), JWTSecret: ""}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("empty JWTSecret validated")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("expected the error to name JWT_SECRET, got %q", err.Error())
	}
}
