package store

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotIsConsistent(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "snap@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")
	if err := s.UpsertMessage(testMessage(acctID, mbID, 1, "Snapshot me")); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}

	dest := filepath.Join(t.TempDir(), "snapshot.db")
	if err := s.Snapshot(dest); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dest)+"?mode=ro")
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}
	defer db.Close()

	var subject string
	if err := db.QueryRow(`SELECT subject FROM messages WHERE mailbox_id=? AND uid=?`, mbID, 1).Scan(&subject); err != nil {
		t.Fatalf("query snapshot: %v", err)
	}
	if subject != "Snapshot me" {
		t.Errorf("subject = %q, want %q", subject, "Snapshot me")
	}
	var integrity string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatalf("integrity_check: %v", err)
	}
	if integrity != "ok" {
		t.Errorf("integrity_check = %q, want %q", integrity, "ok")
	}

	if err := s.Snapshot(dest); err == nil {
		t.Fatal("Snapshot over an existing file succeeded, want error")
	}
}

func TestSecretKey(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	key := s.SecretKey()
	if len(key) != 32 {
		t.Fatalf("SecretKey length = %d, want 32", len(key))
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, SecretKeyFile))
	if err != nil {
		t.Fatalf("read secret.key: %v", err)
	}
	if !bytes.Equal(key, onDisk) {
		t.Fatal("SecretKey does not match secret.key on disk")
	}

	key[0] ^= 0xff
	if bytes.Equal(s.SecretKey(), key) {
		t.Fatal("SecretKey returned a slice shared with the store")
	}
}
