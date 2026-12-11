package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mars-base/pigeon/internal/store"
)

type testEntry struct {
	name string
	data []byte
}

func writeTestArchive(t *testing.T, path string, entries []testEntry) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create archive: %v", err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Mode: 0o600, Size: int64(len(e.data))}); err != nil {
			t.Fatalf("tar header %s: %v", e.name, err)
		}
		if _, err := tw.Write(e.data); err != nil {
			t.Fatalf("tar write %s: %v", e.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
}

func shaHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func manifestJSON(t *testing.T, db, key []byte, formatVersion int) []byte {
	t.Helper()
	b, err := json.Marshal(backupManifest{
		Format:        "pigeon-backup",
		FormatVersion: formatVersion,
		AppVersion:    "test",
		Created:       "2026-12-04T00:00:00Z",
		Files: []manifestFile{
			{Name: store.DBFile, Size: int64(len(db)), SHA256: shaHex(db)},
			{Name: store.SecretKeyFile, Size: int64(len(key)), SHA256: shaHex(key)},
		},
	})
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return append(b, '\n')
}

// backupParts returns the database and key bytes from a real backup archive.
func backupParts(t *testing.T) (dbData, keyData []byte) {
	t.Helper()
	dataDir := newBackupDataDir(t)
	archivePath := filepath.Join(t.TempDir(), "backup.tar.gz")
	if _, err := runBackup(dataDir, archivePath); err != nil {
		t.Fatalf("runBackup: %v", err)
	}
	entries := readArchive(t, archivePath)
	if len(entries) != 3 {
		t.Fatalf("archive entries = %d, want 3", len(entries))
	}
	return entries[0].data, entries[1].data
}

func TestRunRestoreRoundTrip(t *testing.T) {
	srcDir := newBackupDataDir(t)
	archivePath := filepath.Join(t.TempDir(), "backup.tar.gz")
	if _, err := runBackup(srcDir, archivePath); err != nil {
		t.Fatalf("runBackup: %v", err)
	}

	target := t.TempDir()
	if err := os.MkdirAll(filepath.Join(target, "logs"), 0o755); err != nil {
		t.Fatalf("seed logs dir: %v", err)
	}
	marker := filepath.Join(target, "logs", "keep.log")
	if err := os.WriteFile(marker, []byte("old log"), 0o600); err != nil {
		t.Fatalf("seed log file: %v", err)
	}

	if err := runRestore(target, archivePath); err != nil {
		t.Fatalf("runRestore: %v", err)
	}

	for _, name := range []string{store.DBFile, store.SecretKeyFile} {
		info, err := os.Stat(filepath.Join(target, name))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("%s permissions = %o, want 600", name, perm)
		}
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("logs/ was removed by restore: %v", err)
	}

	restored, err := store.Open(target)
	if err != nil {
		t.Fatalf("store.Open on restored dir: %v", err)
	}
	defer restored.Close()
	accounts, err := restored.ListAccounts()
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(accounts) != 1 || accounts[0].Email != "backup@example.com" {
		t.Fatalf("restored accounts = %+v", accounts)
	}
	pw, err := restored.AccountPassword(accounts[0].ID)
	if err != nil {
		t.Fatalf("AccountPassword: %v", err)
	}
	if pw != "pw-backup" {
		t.Errorf("restored password = %q, want %q", pw, "pw-backup")
	}
}

func TestRestoreRefusesExisting(t *testing.T) {
	srcDir := newBackupDataDir(t)
	archivePath := filepath.Join(t.TempDir(), "backup.tar.gz")
	if _, err := runBackup(srcDir, archivePath); err != nil {
		t.Fatalf("runBackup: %v", err)
	}

	for _, name := range []string{store.DBFile, store.DBFile + "-wal", store.DBFile + "-shm", store.SecretKeyFile} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			seed := filepath.Join(target, name)
			if err := os.WriteFile(seed, []byte("keep me"), 0o600); err != nil {
				t.Fatalf("seed %s: %v", name, err)
			}
			err := runRestore(target, archivePath)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("runRestore error = %v, want mention of %s", err, name)
			}
			got, err := os.ReadFile(seed)
			if err != nil {
				t.Fatalf("read seed: %v", err)
			}
			if string(got) != "keep me" {
				t.Errorf("existing %s was modified", name)
			}
			for _, other := range []string{store.DBFile, store.SecretKeyFile} {
				if other == name {
					continue
				}
				if _, err := os.Stat(filepath.Join(target, other)); !os.IsNotExist(err) {
					t.Errorf("failed restore installed %s", other)
				}
			}
		})
	}
}

func TestRestoreRejectsTamperedArchive(t *testing.T) {
	dbData, keyData := backupParts(t)
	flippedDB := append([]byte(nil), dbData...)
	flippedDB[len(flippedDB)/2] ^= 0xff
	shortKey := append([]byte(nil), keyData[:31]...)
	garbageDB := []byte("this is not a sqlite database")

	validEntries := func() []testEntry {
		return []testEntry{
			{store.DBFile, dbData},
			{store.SecretKeyFile, keyData},
			{"manifest.json", manifestJSON(t, dbData, keyData, backupFormatVersion)},
		}
	}

	cases := []struct {
		name    string
		archive func(t *testing.T, path string)
		wantErr string
	}{
		{
			name: "checksum mismatch",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, []testEntry{
					{store.DBFile, flippedDB},
					{store.SecretKeyFile, keyData},
					{"manifest.json", manifestJSON(t, dbData, keyData, backupFormatVersion)},
				})
			},
			wantErr: "checksum mismatch",
		},
		{
			name: "unexpected entry",
			archive: func(t *testing.T, path string) {
				entries := append(validEntries()[:2], testEntry{"evil.txt", []byte("x")})
				entries = append(entries, validEntries()[2])
				writeTestArchive(t, path, entries)
			},
			wantErr: "unexpected entry",
		},
		{
			name: "duplicate entry",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, []testEntry{
					{store.DBFile, dbData},
					{store.SecretKeyFile, keyData},
					{store.DBFile, dbData},
					{"manifest.json", manifestJSON(t, dbData, keyData, backupFormatVersion)},
				})
			},
			wantErr: "duplicate entry",
		},
		{
			name: "missing manifest",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, validEntries()[:2])
			},
			wantErr: "missing manifest.json",
		},
		{
			name: "unsupported format version",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, []testEntry{
					{store.DBFile, dbData},
					{store.SecretKeyFile, keyData},
					{"manifest.json", manifestJSON(t, dbData, keyData, backupFormatVersion+1)},
				})
			},
			wantErr: "unsupported archive format version",
		},
		{
			name: "short key",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, []testEntry{
					{store.DBFile, dbData},
					{store.SecretKeyFile, shortKey},
					{"manifest.json", manifestJSON(t, dbData, shortKey, backupFormatVersion)},
				})
			},
			wantErr: "want 32",
		},
		{
			name: "corrupt database",
			archive: func(t *testing.T, path string) {
				writeTestArchive(t, path, []testEntry{
					{store.DBFile, garbageDB},
					{store.SecretKeyFile, keyData},
					{"manifest.json", manifestJSON(t, garbageDB, keyData, backupFormatVersion)},
				})
			},
			wantErr: "check database",
		},
		{
			name: "not gzip",
			archive: func(t *testing.T, path string) {
				if err := os.WriteFile(path, []byte("plain text"), 0o600); err != nil {
					t.Fatalf("write file: %v", err)
				}
			},
			wantErr: "read archive",
		},
		{
			name: "truncated archive",
			archive: func(t *testing.T, path string) {
				full := filepath.Join(t.TempDir(), "full.tar.gz")
				writeTestArchive(t, full, validEntries())
				data, err := os.ReadFile(full)
				if err != nil {
					t.Fatalf("read full archive: %v", err)
				}
				if err := os.WriteFile(path, data[:len(data)/2], 0o600); err != nil {
					t.Fatalf("write truncated archive: %v", err)
				}
			},
			wantErr: "unexpected EOF",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := t.TempDir()
			archivePath := filepath.Join(t.TempDir(), "backup.tar.gz")
			tc.archive(t, archivePath)
			err := runRestore(target, archivePath)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("runRestore error = %v, want substring %q", err, tc.wantErr)
			}
			if entries, _ := os.ReadDir(target); len(entries) != 0 {
				names := make([]string, len(entries))
				for i, e := range entries {
					names[i] = e.Name()
				}
				t.Errorf("failed restore left files in target: %v", names)
			}
		})
	}
}

func TestRestoreRejectsTraversalEntry(t *testing.T) {
	dbData, keyData := backupParts(t)
	manifest := manifestJSON(t, dbData, keyData, backupFormatVersion)

	for _, bad := range []string{"../evil", "/abs/evil", "subdir/pigeon.db"} {
		t.Run(bad, func(t *testing.T) {
			target := t.TempDir()
			archivePath := filepath.Join(t.TempDir(), "backup.tar.gz")
			writeTestArchive(t, archivePath, []testEntry{
				{store.DBFile, dbData},
				{bad, []byte("x")},
				{store.SecretKeyFile, keyData},
				{"manifest.json", manifest},
			})
			err := runRestore(target, archivePath)
			if err == nil || !strings.Contains(err.Error(), "unexpected entry") {
				t.Fatalf("runRestore error = %v, want unexpected entry", err)
			}
			if entries, _ := os.ReadDir(target); len(entries) != 0 {
				t.Errorf("failed restore left files in target: %v", entries)
			}
		})
	}
}

func TestRunRestoreMissingArchive(t *testing.T) {
	target := t.TempDir()
	if err := runRestore(target, ""); err == nil || !strings.Contains(err.Error(), "no backup archive") {
		t.Fatalf("runRestore without -f error = %v, want no backup archive", err)
	}
	missing := filepath.Join(t.TempDir(), "missing.tar.gz")
	if err := runRestore(target, missing); err == nil {
		t.Fatal("runRestore with a missing archive succeeded")
	}
	if entries, _ := os.ReadDir(target); len(entries) != 0 {
		t.Errorf("failed restore touched the target: %v", entries)
	}
}

// A Windows absolute path starts with a drive letter, so building the DSN with
// url.URL made SQLite read "C:" as a URI authority and every restore failed.
// filepath.ToSlash only rewrites the separator of the host running the test,
// so a Windows-shaped path is only normalised on Windows; what matters on any
// host is that the drive letter never lands in the authority position.
func TestSQLiteReadOnlyDSNHasNoAuthority(t *testing.T) {
	cases := []string{
		"/home/user/.pigeon/pigeon.db",
		`C:\Users\me\.pigeon\pigeon.db`,
		`c:/Users/me/.pigeon/pigeon.db`,
		`\\server\share\pigeon.db`,
	}
	for _, path := range cases {
		got := sqliteReadOnlyDSN(path)
		if strings.Contains(got, "file://") {
			t.Errorf("sqliteReadOnlyDSN(%q) = %q, carries an authority", path, got)
		}
		if !strings.HasPrefix(got, "file:") || !strings.HasSuffix(got, "?mode=ro&immutable=1") {
			t.Errorf("sqliteReadOnlyDSN(%q) = %q, malformed", path, got)
		}
	}
}
