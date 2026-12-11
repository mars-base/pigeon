package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/mars-base/pigeon/internal/store"
)

func restoreCmd(args []string) {
	fs := flag.NewFlagSet("restore", flag.ExitOnError)
	data := dataFlag(fs)
	archive := fs.String("f", "", "backup archive to restore (.tar.gz)")
	fs.Parse(args)

	if *archive == "" {
		fmt.Fprintln(os.Stderr, "usage: pigeon restore [--data DIR] -f FILE")
		os.Exit(2)
	}
	if err := runRestore(*data, *archive); err != nil {
		fatal("restore", "error", err)
	}
	dbPath := filepath.Join(*data, store.DBFile)
	info, err := os.Stat(dbPath)
	if err != nil {
		fatal("restore", "error", err)
	}
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		fatal("restore", "error", err)
	}
	fmt.Printf("restored %s and %s (%d bytes) from %s\n", abs, store.SecretKeyFile, info.Size(), *archive)
}

// runRestore verifies a backup archive and installs its database and secret
// key into dataDir. It refuses to touch a directory that already holds state
// files instead of overwriting them.
func runRestore(dataDir, archivePath string) error {
	if archivePath == "" {
		return errors.New("no backup archive given — pass -f FILE")
	}
	if err := refuseExistingTarget(dataDir); err != nil {
		return err
	}
	info, err := os.Stat(archivePath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("archive %s is not a regular file", archivePath)
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}

	// The temp directory lives inside dataDir so the final renames stay on the
	// same filesystem.
	tmpDir, err := os.MkdirTemp(dataDir, ".pigeon-restore-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := extractAndVerify(archivePath, tmpDir); err != nil {
		return err
	}
	if err := checkSQLite(filepath.Join(tmpDir, store.DBFile)); err != nil {
		return err
	}
	return installFiles(tmpDir, dataDir)
}

// refuseExistingTarget errors when dataDir already contains database or key
// state. A leftover -wal or -shm file also counts: it usually means the server
// was not shut down cleanly.
func refuseExistingTarget(dataDir string) error {
	var found []string
	for _, name := range []string{
		store.DBFile, store.DBFile + "-wal", store.DBFile + "-shm", store.SecretKeyFile,
	} {
		if _, err := os.Lstat(filepath.Join(dataDir, name)); err == nil {
			found = append(found, name)
		} else if !errors.Is(err, iofs.ErrNotExist) {
			return err
		}
	}
	if len(found) == 0 {
		return nil
	}
	return fmt.Errorf("data directory %s already contains %s — stop the server and move or delete these files before restoring",
		dataDir, strings.Join(found, ", "))
}

// extractAndVerify streams the whitelisted archive entries into tmpDir and
// checks them against the manifest. Any other entry name is rejected, which
// also rules out path traversal and extra files.
func extractAndVerify(archivePath, tmpDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("read archive %s: %w", archivePath, err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)

	allowed := map[string]bool{store.DBFile: true, store.SecretKeyFile: true, "manifest.json": true}
	seen := make(map[string]bool)
	sizes := make(map[string]int64)
	sums := make(map[string]string)
	var manifestData []byte

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read archive: %w", err)
		}
		if !allowed[hdr.Name] {
			return fmt.Errorf("archive contains unexpected entry %q", hdr.Name)
		}
		if seen[hdr.Name] {
			return fmt.Errorf("archive contains duplicate entry %q", hdr.Name)
		}
		seen[hdr.Name] = true
		if hdr.Typeflag != tar.TypeReg {
			return fmt.Errorf("archive entry %q is not a regular file", hdr.Name)
		}

		if hdr.Name == "manifest.json" {
			if hdr.Size > 1<<20 {
				return fmt.Errorf("manifest.json is too large (%d bytes)", hdr.Size)
			}
			if manifestData, err = io.ReadAll(tr); err != nil {
				return fmt.Errorf("read manifest.json: %w", err)
			}
			continue
		}

		out, err := os.OpenFile(filepath.Join(tmpDir, hdr.Name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(out, h), tr)
		closeErr := out.Close()
		if err != nil {
			return fmt.Errorf("extract %s: %w", hdr.Name, err)
		}
		if closeErr != nil {
			return closeErr
		}
		sizes[hdr.Name] = n
		sums[hdr.Name] = hex.EncodeToString(h.Sum(nil))
	}

	for _, name := range []string{store.DBFile, store.SecretKeyFile} {
		if !seen[name] {
			return fmt.Errorf("archive is missing %s", name)
		}
	}
	if manifestData == nil {
		return errors.New("archive is missing manifest.json")
	}

	var manifest backupManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return fmt.Errorf("parse manifest.json: %w", err)
	}
	if manifest.Format != "pigeon-backup" {
		return fmt.Errorf("unexpected archive format %q", manifest.Format)
	}
	if manifest.FormatVersion < 1 || manifest.FormatVersion > backupFormatVersion {
		return fmt.Errorf("unsupported archive format version %d", manifest.FormatVersion)
	}

	files := make(map[string]manifestFile, len(manifest.Files))
	for _, mf := range manifest.Files {
		if _, dup := files[mf.Name]; dup {
			return fmt.Errorf("manifest lists %s more than once", mf.Name)
		}
		files[mf.Name] = mf
	}
	if len(files) != 2 {
		return errors.New("manifest does not list exactly the database and secret key")
	}
	for _, name := range []string{store.DBFile, store.SecretKeyFile} {
		mf, ok := files[name]
		if !ok {
			return fmt.Errorf("manifest does not cover %s", name)
		}
		if mf.Size != sizes[name] {
			return fmt.Errorf("%s size mismatch: archive %d bytes, manifest %d", name, sizes[name], mf.Size)
		}
		if mf.SHA256 != sums[name] {
			return fmt.Errorf("%s checksum mismatch", name)
		}
	}
	if sizes[store.SecretKeyFile] != 32 {
		return fmt.Errorf("%s is %d bytes, want 32", store.SecretKeyFile, sizes[store.SecretKeyFile])
	}
	return nil
}

// sqliteReadOnlyDSN builds a read-only, immutable file: URI for abs.
//
// The path is concatenated rather than escaped with url.URL: on Windows an
// absolute path starts with a drive letter, so url.URL.String() would emit
// "file://C:/..." and SQLite would read "C:" as a URI authority. store.Open
// concatenates for the same reason.
func sqliteReadOnlyDSN(abs string) string {
	return "file:" + filepath.ToSlash(abs) + "?mode=ro&immutable=1"
}

// checkSQLite runs PRAGMA integrity_check against a read-only, immutable
// connection so the restored file is not modified.
func checkSQLite(dbPath string) error {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", sqliteReadOnlyDSN(abs))
	if err != nil {
		return err
	}
	defer db.Close()

	var result string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("check database: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("database integrity check failed: %s", result)
	}
	return nil
}

// installFiles renames the verified files into place. The key goes first so a
// failure can never leave a database without its key.
func installFiles(tmpDir, dataDir string) error {
	keyDst := filepath.Join(dataDir, store.SecretKeyFile)
	if err := os.Rename(filepath.Join(tmpDir, store.SecretKeyFile), keyDst); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(tmpDir, store.DBFile), filepath.Join(dataDir, store.DBFile)); err != nil {
		_ = os.Remove(keyDst)
		return err
	}
	return nil
}
