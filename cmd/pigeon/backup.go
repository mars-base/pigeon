package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/mars-base/pigeon/internal/store"
	"github.com/mars-base/pigeon/internal/version"
)

const backupFormatVersion = 1

type backupManifest struct {
	Format        string         `json:"format"`
	FormatVersion int            `json:"formatVersion"`
	AppVersion    string         `json:"appVersion"`
	Created       string         `json:"created"`
	Files         []manifestFile `json:"files"`
}

type manifestFile struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func defaultBackupName(now time.Time) string {
	return "pigeon-backup-" + now.Format("20060102-150405") + ".tar.gz"
}

func backupCmd(args []string) {
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	data := dataFlag(fs)
	out := fs.String("o", "", "output file (default ./pigeon-backup-<timestamp>.tar.gz)")
	toDir := fs.String("to-dir", "", "directory for the default output file (created if missing; cannot be combined with -o)")
	fs.Parse(args)

	outPath, err := resolveBackupOutput(*out, *toDir, time.Now())
	if err != nil {
		fatal("backup", "error", err)
	}
	path, err := runBackup(*data, outPath)
	if err != nil {
		fatal("backup", "error", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		fatal("backup", "error", err)
	}
	fmt.Printf("backup written to %s (%d bytes)\n", path, info.Size())
}

// resolveBackupOutput picks the archive path: -o wins outright, otherwise a
// timestamped name goes to --to-dir or the current directory.
func resolveBackupOutput(out, toDir string, now time.Time) (string, error) {
	if out != "" && toDir != "" {
		return "", errors.New("-o and --to-dir cannot be combined")
	}
	if out != "" {
		return out, nil
	}
	name := defaultBackupName(now)
	if toDir == "" {
		return name, nil
	}
	if err := os.MkdirAll(toDir, 0o700); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	return filepath.Join(toDir, name), nil
}

// runBackup writes a tar.gz archive containing a consistent database snapshot,
// the secret key and a manifest. It returns the absolute output path.
func runBackup(dataDir, outPath string) (string, error) {
	if err := requireDataFiles(dataDir); err != nil {
		return "", err
	}
	outAbs, err := filepath.Abs(outPath)
	if err != nil {
		return "", err
	}

	st, err := store.Open(dataDir)
	if err != nil {
		return "", err
	}
	defer st.Close()

	// Keep the snapshot next to the output: same filesystem, and no risk of
	// filling a small tmpfs when the database is large.
	tmpDir, err := os.MkdirTemp(filepath.Dir(outAbs), ".pigeon-backup-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	snapshot := filepath.Join(tmpDir, store.DBFile)
	if err := st.Snapshot(snapshot); err != nil {
		return "", fmt.Errorf("snapshot database: %w", err)
	}

	f, err := os.OpenFile(outAbs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, iofs.ErrExist) {
			return "", fmt.Errorf("output file %s already exists", outAbs)
		}
		return "", err
	}
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(outAbs)
		}
	}()

	if err := writeArchive(f, snapshot, st.SecretKey()); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	ok = true
	return outAbs, nil
}

// requireDataFiles refuses to run when the database or secret key is missing.
// store.Open would silently create a fresh key, producing a backup that cannot
// decrypt the existing database.
func requireDataFiles(dataDir string) error {
	dbPath := filepath.Join(dataDir, store.DBFile)
	if _, err := os.Stat(dbPath); err != nil {
		if errors.Is(err, iofs.ErrNotExist) {
			return fmt.Errorf("no database at %s — run `pigeon serve` first", dbPath)
		}
		return err
	}
	keyPath := filepath.Join(dataDir, store.SecretKeyFile)
	if _, err := os.Stat(keyPath); err != nil {
		if errors.Is(err, iofs.ErrNotExist) {
			return fmt.Errorf("secret key %s is missing — refusing to create a new key, passwords in the database could not be decrypted with it", keyPath)
		}
		return err
	}
	return nil
}

// writeArchive streams the database snapshot, the secret key and a manifest
// into w as a gzip-compressed tar. The manifest goes last because its hashes
// are computed while the files are copied.
func writeArchive(w io.Writer, snapshot string, key []byte) error {
	now := time.Now()
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)

	var files []manifestFile
	if err := addFileEntry(tw, store.DBFile, snapshot, now, &files); err != nil {
		return err
	}

	sum := sha256.Sum256(key)
	if err := tw.WriteHeader(&tar.Header{
		Name: store.SecretKeyFile, Mode: 0o600, Size: int64(len(key)), ModTime: now,
	}); err != nil {
		return err
	}
	if _, err := tw.Write(key); err != nil {
		return err
	}
	files = append(files, manifestFile{
		Name: store.SecretKeyFile, Size: int64(len(key)), SHA256: hex.EncodeToString(sum[:]),
	})

	manifest, err := json.MarshalIndent(backupManifest{
		Format:        "pigeon-backup",
		FormatVersion: backupFormatVersion,
		AppVersion:    version.Version,
		Created:       now.Format(time.RFC3339),
		Files:         files,
	}, "", "  ")
	if err != nil {
		return err
	}
	manifest = append(manifest, '\n')
	if err := tw.WriteHeader(&tar.Header{
		Name: "manifest.json", Mode: 0o600, Size: int64(len(manifest)), ModTime: now,
	}); err != nil {
		return err
	}
	if _, err := tw.Write(manifest); err != nil {
		return err
	}

	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func addFileEntry(tw *tar.Writer, name, path string, modTime time.Time, files *[]manifestFile) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{
		Name: name, Mode: 0o600, Size: info.Size(), ModTime: modTime,
	}); err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tw, h), f)
	if err != nil {
		return err
	}
	if n != info.Size() {
		return fmt.Errorf("%s: copied %d of %d bytes", name, n, info.Size())
	}
	*files = append(*files, manifestFile{Name: name, Size: n, SHA256: hex.EncodeToString(h.Sum(nil))})
	return nil
}
