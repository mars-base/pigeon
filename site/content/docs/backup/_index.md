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

## Windows

The archive is the same file on every platform — a backup taken on Windows
restores on Linux or macOS and the other way round. That portability is the
point of the format: you can move a whole instance to a new machine or a new
operating system without re-downloading mail or re-entering app passwords.

Two directories matter, and they are deliberately separate:

| What | Where |
| --- | --- |
| Program | `%LOCALAPPDATA%\Pigeon-Mail\pigeon.exe` |
| Data | `%USERPROFILE%\.pigeon` |

Updating or deleting the program directory never touches your mail. The
Desktop and Start Menu shortcuts start `pigeon.exe` with no arguments, so it
uses that default data directory.

The installer does not add Pigeon to `PATH` — the icon is how it is meant to
be launched. For the commands below, either use the full path or install with
`-AddPath`:

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
& $pigeon version
```

### Stop and restart Pigeon

A Pigeon started from the Desktop or Start Menu icon hides its console window,
so there is no window to close — **Task Manager is how you stop it**:

1. Press `Ctrl+Shift+Esc` to open Task Manager (or right-click the taskbar and
   choose **Task Manager**).
2. On the **Processes** tab, find **`pigeon.exe`**. The binary carries no
   version resource, so that file name is all Task Manager shows. If you run
   more than one instance, each appears separately; end the one serving the
   data directory you are about to touch.
3. Click **End task**.
4. To start it again, double-click the **Pigeon-Mail** icon on the Desktop.

Upgrading and restoring both need Pigeon stopped: the installer refuses to
replace a running `pigeon.exe` because it holds its own file open, and
`restore` refuses to write into a directory that still has live state files.
Backing up does **not** require a stop — the snapshot stays consistent while
the server runs.

**End task is a hard stop.** The server does not shut down cleanly, so
`pigeon.db-wal` and `pigeon.db-shm` are left behind holding the most recent
commits. That is harmless for a backup — SQLite replays the WAL when the
database is next opened — but `restore` counts those files as existing state
and refuses, which is why the restore steps below delete them explicitly.

### Back up

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
& $pigeon backup --to-dir "$env:USERPROFILE\Documents\pigeon-backups"
# → C:\Users\me\Documents\pigeon-backups\pigeon-backup-20261211-114801.tar.gz
```

Quote every path: `Documents` is not the only folder a Windows profile puts a
space in. `--to-dir` creates the directory when missing, so no `-o` is needed.

The server may keep running — the snapshot is a read-only `VACUUM INTO`, and
the only write lock `pigeon backup` takes is the brief one when it opens the
database. The `-wal` and `-shm` files stay in place while the server runs; they
are checkpointed into `pigeon.db` when the server shuts down.

### Restore

`pigeon restore` refuses to overwrite an existing instance, so stop the server
first. Stopping matters twice over: a running `pigeon.exe` holds `pigeon.db`
open, and its `-wal`/`-shm` files are live — deleting them out from under the
server loses whatever has not been checkpointed yet.

Stop Pigeon first (see [Stop and restart Pigeon](#stop-and-restart-pigeon) —
Task Manager → **End task**, then double-click the Desktop icon to start it
again). Stop only the instance that owns the directory you are restoring into;
`Stop-Process -Name pigeon` kills *every* `pigeon.exe`, including a second
instance serving another data directory:

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
$data   = "$env:USERPROFILE\.pigeon"

# Stop the instance using $data — repeat for any other instance you run.
Get-CimInstance Win32_Process -Filter "Name='pigeon.exe'" |
  Where-Object { $_.CommandLine -like "*$data*" } |
  ForEach-Object { Stop-Process -Id $_.ProcessId -Force }

# Now safe: no process holds the database.
Remove-Item "$data\pigeon.db", "$data\pigeon.db-wal", `
            "$data\pigeon.db-shm", "$data\secret.key" `
            -ErrorAction SilentlyContinue

& $pigeon restore --data $data -f "$env:USERPROFILE\Documents\pigeon-backups\pigeon-backup-20261211-114801.tar.gz"
```

Then start Pigeon again by double-clicking the **Pigeon-Mail** Desktop icon, or
`& $pigeon serve` from a terminal.

If you skip the stop step, `restore` refuses with `data directory … already
contains pigeon.db` and leaves the directory untouched — it never overwrites.

### Check an archive without restoring

Windows has no `sha256sum`; `Get-FileHash` does the same job, and `tar` ships
with Windows 10 version 1803 and later.

```powershell
$check = "$env:TEMP\pigeon-check"
New-Item -ItemType Directory -Path $check -Force | Out-Null
tar tzf pigeon-backup-20261211-114801.tar.gz     # pigeon.db, secret.key, manifest.json
tar xzf pigeon-backup-20261211-114801.tar.gz -C $check
Get-FileHash "$check\pigeon.db", "$check\secret.key" -Algorithm SHA256   # compare with manifest.json
Remove-Item $check -Recurse -Force                # the key was just unpacked here
```

### Move an instance to another machine

Copy the archive over, then restore it on the target:

```powershell
# Windows → Windows
& $pigeon restore --data $data -f "\\server\share\pigeon-backup-20261211-114801.tar.gz"
```

```bash
# Windows → Linux / macOS
pigeon restore -f ~/pigeon-backup-20261211-114801.tar.gz
pigeon serve
```

Nothing is converted. The archive stores bare entry names (`pigeon.db`,
`secret.key`, `manifest.json` — no drive letters), and both SQLite and the
AES-256-GCM key are platform-independent, so the same archive works on any
supported operating system. `pigeon restore` verifies the checksums and runs
`integrity_check` before installing anything, so a truncated transfer fails
before it touches the data directory.

### Troubleshooting

| Symptom | Cause |
| --- | --- |
| `data directory … already contains pigeon.db` | The server is still running, or the old state files were not removed |
| `The process cannot access the file … because it is being used by another process` | `pigeon.exe` is running — stop the instance using that data directory |
| `check database: SQL logic error: invalid uri authority: C:` | An old Pigeon on Windows — upgrade to a current release |

The last one is a bug in older versions: the integrity check built its SQLite
URI with a Windows drive letter in the authority position, so *every* restore
failed on Windows. Backups were never affected.