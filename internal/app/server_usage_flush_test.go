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
	if err := repo.RecordApiKeyUsage("test-key"); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(prev) })

	stop := startApiKeyUsageFlush(repo)
	stop()
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(2*db.ApiKeyUsageFlushInterval + 200*time.Millisecond)
	if logs.Len() != 0 {
		t.Fatalf("flush ticker kept running after stop: %s", logs.String())
	}
}
