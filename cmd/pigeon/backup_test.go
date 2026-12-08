package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mars-base/pigeon/internal/store"
	"github.com/mars-base/pigeon/internal/version"
)

func newBackupDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	acct := &store.Account{
		Name:         "Backup",
		Email:        "backup@example.com",
		Username:     "backup@example.com",
		IMAPHost:     "imap.example.com",
		IMAPPort:     993,
		IMAPSecurity: "tls",
		SMTPHost:     "smtp.example.com",
		SMTPPort:     465,
		SMTPSecurity: "tls",
		SentMailbox:  "Sent",
	}
	if _, err := st.CreateAccount(acct, "pw-backup"); err != nil {
		st.Close()
		t.Fatalf("CreateAccount: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return dir
}

type archiveEntry struct {
	name string
	mode int64
	data []byte
}

func readArchive(t *testing.T, path string) []archiveEntry {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var entries []archiveEntry
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("read %s: %v", hdr.Name, err)
		}
		entries = append(entries, archiveEntry{name: hdr.Name, mode: hdr.Mode, data: data})
	}
	return entries
}

func TestRunBackup(t *testing.T) {
	dataDir := newBackupDataDir(t)
	out := filepath.Join(t.TempDir(), "backup.tar.gz")

	path, err := runBackup(dataDir, out)
	if err != nil {
		t.Fatalf("runBackup: %v", err)
	}
	if path != out {
		t.Errorf("runBackup path = %q, want %q", path, out)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("stat output: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("output permissions = %o, want 600", perm)
	}

	entries := readArchive(t, out)
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.name
	}
	wantNames := []string{store.DBFile, store.SecretKeyFile, "manifest.json"}
	if len(names) != len(wantNames) {
		t.Fatalf("archive entries = %v, want %v", names, wantNames)
	}
	for i := range wantNames {
		if names[i] != wantNames[i] {
			t.Fatalf("archive entries = %v, want %v", names, wantNames)
		}
	}
	for _, e := range entries {
		if e.mode != 0o600 {
			t.Errorf("%s mode = %o, want 600", e.name, e.mode)
		}
	}

	keyOnDisk, err := os.ReadFile(filepath.Join(dataDir, store.SecretKeyFile))
	if err != nil {
		t.Fatalf("read secret.key: %v", err)
	}
	if string(entries[1].data) != string(keyOnDisk) {
		t.Error("archived secret.key does not match the data directory")
	}

	var manifest backupManifest
	if err := json.Unmarshal(entries[2].data, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if manifest.Format != "pigeon-backup" || manifest.FormatVersion != backupFormatVersion {
		t.Errorf("manifest format = %q v%d", manifest.Format, manifest.FormatVersion)
	}
	if manifest.AppVersion != version.Version {
		t.Errorf("manifest appVersion = %q, want %q", manifest.AppVersion, version.Version)
	}
	if manifest.Created == "" {
		t.Error("manifest created timestamp is empty")
	}
	if len(manifest.Files) != 2 {
		t.Fatalf("manifest files = %d, want 2", len(manifest.Files))
	}
	for i, mf := range manifest.Files {
		sum := sha256.Sum256(entries[i].data)
		if mf.Name != entries[i].name {
			t.Errorf("manifest file %d = %q, want %q", i, mf.Name, entries[i].name)
		}
		if mf.Size != int64(len(entries[i].data)) {
			t.Errorf("%s size = %d, want %d", mf.Name, mf.Size, len(entries[i].data))
		}
		if mf.SHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("%s sha256 mismatch", mf.Name)
		}
	}

	// Restore the archived database and key into a fresh data directory: the
	// encryption pair must still decrypt account passwords.
	restoreDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(restoreDir, store.DBFile), entries[0].data, 0o600); err != nil {
		t.Fatalf("write restored db: %v", err)
	}
	if err := os.WriteFile(filepath.Join(restoreDir, store.SecretKeyFile), entries[1].data, 0o600); err != nil {
		t.Fatalf("write restored key: %v", err)
	}
	restored, err := store.Open(restoreDir)
	if err != nil {
		t.Fatalf("open restored store: %v", err)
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

func TestRunBackupRequiresDataFiles(t *testing.T) {
	out := filepath.Join(t.TempDir(), "backup.tar.gz")
	emptyDir := t.TempDir()
	if _, err := runBackup(emptyDir, out); err == nil || !strings.Contains(err.Error(), "no database") {
		t.Fatalf("runBackup on empty dir error = %v, want missing database", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Error("failed backup left an output file behind")
	}
	if entries, _ := os.ReadDir(emptyDir); len(entries) != 0 {
		t.Errorf("failed backup touched the data directory: %v", entries)
	}

	dbOnlyDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dbOnlyDir, store.DBFile), nil, 0o600); err != nil {
		t.Fatalf("seed database file: %v", err)
	}
	if _, err := runBackup(dbOnlyDir, out); err == nil || !strings.Contains(err.Error(), "secret key") {
		t.Fatalf("runBackup without secret.key error = %v, want missing key", err)
	}
	if _, err := os.Stat(filepath.Join(dbOnlyDir, store.SecretKeyFile)); !os.IsNotExist(err) {
		t.Error("failed backup created a new secret.key")
	}
}

func TestRunBackupRefusesExistingOutput(t *testing.T) {
	dataDir := newBackupDataDir(t)
	out := filepath.Join(t.TempDir(), "backup.tar.gz")
	if err := os.WriteFile(out, []byte("keep me"), 0o600); err != nil {
		t.Fatalf("seed output: %v", err)
	}
	if _, err := runBackup(dataDir, out); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("runBackup over existing file error = %v, want already exists", err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if string(got) != "keep me" {
		t.Errorf("existing output was modified: %q", got)
	}
}

func TestDefaultBackupName(t *testing.T) {
	now := time.Date(2026, 12, 4, 15, 30, 5, 0, time.Local)
	if got, want := defaultBackupName(now), "pigeon-backup-20261204-153005.tar.gz"; got != want {
		t.Errorf("defaultBackupName = %q, want %q", got, want)
	}
}

func TestResolveBackupOutput(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 30, 0, 0, time.Local)
	name := "pigeon-backup-20261208-103000.tar.gz"

	t.Run("default is the working directory", func(t *testing.T) {
		got, err := resolveBackupOutput("", "", now)
		if err != nil {
			t.Fatal(err)
		}
		if got != name {
			t.Errorf("got %q, want %q", got, name)
		}
	})

	t.Run("explicit -o wins over the timestamp name", func(t *testing.T) {
		got, err := resolveBackupOutput("/backup/custom.tar.gz", "", now)
		if err != nil {
			t.Fatal(err)
		}
		if got != "/backup/custom.tar.gz" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("to-dir gets the timestamp name and is created", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "nested", "backups")
		got, err := resolveBackupOutput("", dir, now)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(dir, name); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("output directory not created: %v", err)
		}
		if mode := info.Mode().Perm(); mode != 0o700 {
			t.Errorf("directory mode = %o, want 700", mode)
		}
	})

	t.Run("-o and --to-dir are mutually exclusive", func(t *testing.T) {
		if _, err := resolveBackupOutput("/tmp/x.tar.gz", "/backup", now); err == nil {
			t.Error("expected an error when both are set")
		}
	})
}
