// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

// An existing column without its UNIQUE constraint must still get the index.
func TestAddColumnIfMissingRestoresUniqueIndexOnExistingColumn(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	conn := repo.RawDB()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`CREATE TABLE t_unique (code TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_unique (code) VALUES ('a')`); err != nil {
		t.Fatalf("seed row: %v", err)
	}

	if err := addColumnIfMissing(conn, "t_unique", "code", "TEXT UNIQUE"); err != nil {
		t.Fatalf("addColumnIfMissing: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_unique (code) VALUES ('a')`); err == nil {
		t.Fatal("duplicate value accepted: unique index was not restored")
	}
}
