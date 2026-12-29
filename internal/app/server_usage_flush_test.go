// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"bytes"
	"log"
	"path/filepath"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
)

func TestStartApiKeyUsageFlushStopsOnStop(t *testing.T) {
	database, err := db.OpenDatabase(filepath.Join(t.TempDir(), "usage.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.EnsureCoreSchema(database); err != nil {
		t.Fatal(err)
	}
	repo := db.NewRepo(database)
	if err := repo.CreateApiKey("test-key", "sk-test", "Test", ""); err != nil {
		t.Fatal(err)
	}
	if err := repo.RecordApiKeyUsage("test-key"); err != nil {
		t.Fatal(err)
	}

	stop := startApiKeyUsageFlush(repo)
	t.Cleanup(stop)

	// Positive control: the ticker must actually flush a stored row.
	deadline := time.Now().Add(3 * db.ApiKeyUsageFlushInterval)
	for {
		var used int
		if err := database.QueryRow(`SELECT usedCount FROM apiKeys WHERE id = ?`, "test-key").Scan(&used); err != nil {
			t.Fatal(err)
		}
		if used == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("ticker did not flush usage, usedCount = %d", used)
		}
		time.Sleep(25 * time.Millisecond)
	}

	var logs bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(prev) })

	stop()
	// Leave a fresh delta pending: a surviving ticker would try to write it
	// against the closed database below and log an error.
	if err := repo.RecordApiKeyUsage("test-key"); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(2*db.ApiKeyUsageFlushInterval + 200*time.Millisecond)
	if logs.Len() != 0 {
		t.Fatalf("flush ticker kept running after stop: %s", logs.String())
	}
}
