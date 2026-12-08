---
title: Backup & Restore
description: Back up the database, secret key and manifest into one archive, and restore it safely.
weight: 18
icon: fa-solid fa-box-archive
menus:
  main:
    identifier: docs-backup
    parent: docs
    weight: 18
    params:
      icon: fa-solid fa-box-archive
---

`pigeon backup` writes a gzip-compressed tar archive with everything needed to
restore an instance. It is a CLI-only command — no server or API is involved;
like `pigeon digest`, it opens the data directory directly.

```bash
pigeon backup                        # writes ./pigeon-backup-YYYYMMDD-HHMMSS.tar.gz
pigeon backup -o /backup/pigeon.tar.gz
pigeon backup --to-dir /backup/pigeon   # timestamped archive inside the directory
```

## What's inside

| File | Contents |
| --- | --- |
| `pigeon.db` | Consistent SQLite snapshot: accounts, cached mail, attachments, settings and tokens |
| `secret.key` | The AES-256-GCM key that decrypts account passwords |
| `manifest.json` | Archive format version, app version, creation time and a SHA-256 checksum per file |

Run logs under `<data-dir>/logs` are not included.

The snapshot uses SQLite's `VACUUM INTO`, so the server can keep running during
the backup. Prefer quiet periods for large mailboxes — a long snapshot delays
WAL checkpoints.

## Caveats

**Never back up by copying `pigeon.db` by hand (`cp`, `rsync`, `scp`, a
snapshot of just that file, …).** Pigeon runs SQLite in WAL mode, so recent
commits may still live in `pigeon.db-wal`: a copy of `pigeon.db` alone silently
loses them, and copying the `.db`/`-wal`/`-shm` files one after another while
the server keeps writing can produce a torn, inconsistent snapshot that may
fail `integrity_check`. Always use `pigeon backup` — `VACUUM INTO` yields a
transactionally consistent snapshot that can be taken while the server runs.

If you must do a file-level copy anyway, stop `pigeon serve` / `pigeon mcp`
first, then copy the whole data directory (or at least `pigeon.db` together
with any `pigeon.db-wal` and `pigeon.db-shm` present at that moment).

The snapshot is written next to the output file, so the output filesystem
needs free space of roughly the database size. Online backups barely disturb
the server: the snapshot itself is read-only, and `pigeon backup` only holds a
brief write lock while it opens the database.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-o` | `./pigeon-backup-<timestamp>.tar.gz` | Output file; must not exist; cannot be combined with `--to-dir` |
| `--to-dir` | — | Directory for the timestamped archive; created (`0700`) if missing; used on its own without `-o` |
| `--data` | `~/.pigeon` | Data directory |

The command refuses to run when `pigeon.db` or `secret.key` is missing: creating
a fresh key for an existing database would produce an archive whose passwords
can never be decrypted again. The output file is created with `0600`
permissions, an existing file is never overwritten, and a failed run removes
its partial output.

## Examples

### Keep backups in one directory

```bash
pigeon backup --to-dir /backup/pigeon
# → /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

`--to-dir` creates the directory with `0700` when missing and reuses the
timestamped name, so no `-o` is needed.

### Back up a server data directory

```bash
sudo -u pigeon pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
# same thing via the environment variable:
PIGEON_DATA=/srv/pigeon pigeon backup --to-dir /backup/pigeon
```

Run it as the user that owns the data directory; `--data` (or `PIGEON_DATA`)
keeps the command independent of the working directory.

### Run a daily backup from cron

```cron
# /etc/cron.d/pigeon-backup — daily at 03:17, prune after 30 days
17 3 * * * pigeon /usr/local/bin/pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
30 3 * * * pigeon find /backup/pigeon -name 'pigeon-backup-*.tar.gz' -mtime +30 -delete
```

Use absolute paths: cron's `PATH` is minimal, and explicit `--data`/`--to-dir`
avoid depending on the working directory. Pick an off-peak minute when the
mail volume is high (see the caveats above).

### Encrypt an archive before storing it off-site

```bash
age -r age1ql3z7hjy54pw3hyww5a… \
  -o /backup/pigeon/pigeon-backup-20261208-103241.tar.gz.age \
  /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

The archive contains `secret.key`; encrypt it (or use `gpg`) before it leaves
the host.

### Inspect an archive without restoring

```bash
tar tzf pigeon-backup-20261208-103241.tar.gz            # pigeon.db, secret.key, manifest.json
mkdir /tmp/pigeon-check
tar xzf pigeon-backup-20261208-103241.tar.gz -C /tmp/pigeon-check
cd /tmp/pigeon-check && sha256sum pigeon.db secret.key   # compare with manifest.json
rm -rf /tmp/pigeon-check                                 # the key was just unpacked here
```

## Security

**The archive contains the key that decrypts your mail passwords — treat it
like a password.** Encrypt it (for example with `age` or `gpg`) before storing
it off-site, and check the checksums in `manifest.json` after moving it:

```bash
sha256sum pigeon.db secret.key   # compare with manifest.json
```

## Restoring a backup

Use `pigeon restore` to unpack a backup back into a data directory:

```bash
pigeon restore -f pigeon-backup-20261204-153005.tar.gz            # restore into ~/.pigeon
pigeon restore --data /srv/pigeon -f /backup/pigeon.tar.gz
```

It verifies every file against the SHA-256 checksums in `manifest.json`,
checks that `secret.key` is 32 bytes and that the database passes SQLite's
`integrity_check`, and only then installs the files. The target directory must
not already contain `pigeon.db`, `secret.key` or leftover `-wal`/`-shm` files —
the command refuses rather than overwrite. A missing data directory is created
with `0700`.

A typical restore over an existing instance:

1. Stop the running server (`pigeon serve` / `pigeon mcp`).
2. Move or delete the old state files:

   ```bash
   cd ~/.pigeon
   rm -f pigeon.db pigeon.db-wal pigeon.db-shm secret.key
   ```

3. Restore and start again:

   ```bash
   pigeon restore -f /path/to/pigeon-backup-20261204-153005.tar.gz
   pigeon serve
   ```

The archive keeps each file's `0600` mode; run the restore as the same user
that runs Pigeon. If you prefer, the archive is a plain tar.gz and can still
be unpacked by hand.

### Restore into a parallel instance

```bash
pigeon restore --data /srv/pigeon-test -f /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
PIGEON_DATA=/srv/pigeon-test pigeon serve --addr 127.0.0.1:8788
```

Restore into a fresh path to eyeball the old mail without touching the live
instance. The target must be free of `pigeon.db`, `secret.key` and stale
`-wal`/`-shm` files. Stop the test server and remove the directory when done.