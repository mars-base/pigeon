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

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-o` | `./pigeon-backup-<timestamp>.tar.gz` | Output file; must not exist |
| `--data` | `~/.pigeon` | Data directory |

The command refuses to run when `pigeon.db` or `secret.key` is missing: creating
a fresh key for an existing database would produce an archive whose passwords
can never be decrypted again. The output file is created with `0600`
permissions, an existing file is never overwritten, and a failed run removes
its partial output.

## Security

**The archive contains the key that decrypts your mail passwords — treat it
like a password.** Encrypt it (for example with `age` or `gpg`) before storing
it off-site, and check the checksums in `manifest.json` after moving it:

```bash
sha256sum pigeon.db secret.key   # compare with manifest.json
```

## Restoring a backup

1. Stop the running server.
2. Unpack the archive into the data directory, replacing the old database and
   key. Remove stale WAL files first so the old write-ahead log cannot corrupt
   the restored database:

   ```bash
   cd ~/.pigeon
   rm -f pigeon.db pigeon.db-wal pigeon.db-shm secret.key
   tar -xzf /path/to/pigeon-backup-20261204-153005.tar.gz
   ```

3. Start `pigeon serve` again.

The archive keeps each file's `0600` mode; extract it as the same user that
runs Pigeon.