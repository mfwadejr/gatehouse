package store

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrateIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		c, err := OpenConfig(filepath.Join(dir, "config.db"))
		if err != nil {
			t.Fatalf("config open #%d: %v", i, err)
		}
		var n int
		if err := c.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table'`).Scan(&n); err != nil || n < 20 {
			t.Fatalf("expected many tables, got %d err=%v", n, err)
		}
		c.Close()
		l, err := OpenLogs(filepath.Join(dir, "logs.db"))
		if err != nil {
			t.Fatalf("logs open #%d: %v", i, err)
		}
		l.Close()
	}
}

// The Malware category list moved when abuse.ch put its export behind a sign-in; the row keeps its
// id (profiles point at it) and is fetched again from the new address.
func TestUrlhausRowMovesToAnOpenList(t *testing.T) {
	db, err := open(t.TempDir()+"/c.db", 1)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrate(db, "config", configMigrations[:len(configMigrations)-1]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO blocklists(name,url,format,status,error,failures,retry_at,last_ok) VALUES('Category: Malware','https://urlhaus.abuse.ch/downloads/hostfile/','hosts','error','410',4,99999,5)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO blocklists(name,url,format) VALUES('Mine','https://example.com/list.txt','hosts')`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db, "config", configMigrations); err != nil {
		t.Fatal(err)
	}
	var url, status string
	var failures, lastOK int
	db.QueryRow(`SELECT url,status,failures,last_ok FROM blocklists WHERE name='Category: Malware'`).Scan(&url, &status, &failures, &lastOK)
	if !strings.Contains(url, "AntiMalwareHosts") || status != "" || failures != 0 || lastOK != 0 {
		t.Fatalf("%s %q %d %d", url, status, failures, lastOK)
	}
	db.QueryRow(`SELECT url FROM blocklists WHERE name='Mine'`).Scan(&url)
	if url != "https://example.com/list.txt" {
		t.Fatalf("another list was touched: %s", url)
	}
}
