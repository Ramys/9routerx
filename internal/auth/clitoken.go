// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/yanstd888/9routerx/internal/config"
	"github.com/yanstd888/9routerx/internal/constants"
)

// cliAuthSalt mirrors upstream's CLI_TOKEN_SALT ("9r-cli-auth") in
// src/shared/utils/machineId.js: the dashboard CLI token is
// sha256(rawMachineID + salt + cliSecret).hex[:16].
const cliAuthSalt = "9r-cli-auth"

// CLIToken returns the local CLI token, deriving it exactly like upstream
// Next (machine-id + cli-secret files under DATA_DIR) so the Go server
// accepts the same x-9r-cli-token the CLI and the Next dashboard use.
// On a persistence failure it returns an empty token: a generated secret
// that was never written would not match on the next call or restart.
func CLIToken() string {
	token, err := CLITokenE()
	if err != nil {
		log.Printf("[auth] CLI token unavailable: %v", err)
		return ""
	}
	return token
}

// CLITokenE is CLIToken with the persistence error exposed to callers that
// can report or otherwise handle it.
func CLITokenE() (string, error) {
	dir := config.ResolveDataDir()
	raw, err := readOrCreateHexFile(filepath.Join(dir, "machine-id"), 16)
	if err != nil {
		return "", err
	}
	secret, err := readOrCreateHexFile(filepath.Join(dir, "auth", "cli-secret"), 32)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(raw + cliAuthSalt + secret))
	return hex.EncodeToString(sum[:])[:16], nil
}

// ValidCLIToken reports whether the presented CLI token matches this
// machine's derived token. Upstream compares against the derived value;
// presence alone must never authenticate, otherwise any remote caller could
// set an arbitrary header value and bypass the login gate.
func ValidCLIToken(provided string) bool {
	if provided == "" {
		return false
	}
	expected, err := CLITokenE()
	if err != nil || expected == "" {
		return false
	}
	if len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

// readOrCreateHexFile loads a hex secret file, generating and persisting
// (0600) n random bytes on first use, mirroring upstream's loadRawMachineId
// / loadCliSecret persistence. A generated value is only returned after it
// has been written.
func readOrCreateHexFile(path string, n int) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		if v := strings.TrimSpace(string(data)); v != "" {
			return v, nil
		}
	}
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s: %w", path, err)
	}
	v := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(path), constants.FilePermDir); err != nil {
		return "", fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(v), constants.FilePermKey); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return v, nil
}
