---
title: Quick Start
description: Install Pigeon, start the server and add your first mail account.
weight: 10
icon: fa-solid fa-rocket
menus:
  main:
    identifier: docs-quickstart
    parent: docs
    weight: 10
    params:
      icon: fa-solid fa-rocket
---

Get Pigeon running and pull your first messages in a few minutes.

## Install and run

Linux and macOS — one line, detects x86_64 / arm64 and downloads the latest
release into `/usr/local/bin` or `~/.local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

Windows — the same from a PowerShell prompt. No administrator rights: it
installs for the current user and leaves a **Pigeon-Mail** icon on the Desktop
and in the Start Menu:

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

Double-click that icon and Pigeon starts and opens your browser — there is no
console window to keep open. To remove it again, quit Pigeon and delete
`%LOCALAPPDATA%\Pigeon-Mail` plus both shortcuts.

Pin a version or directory with `bash -s -- --version v0.1.0 --prefix ~/.local/bin`,
or `-Version v0.1.0 -Prefix C:\Pigeon` on Windows. Or build from source:
`make build && sudo install -m 0755 pigeon /usr/local/bin/`.

Start the server:

```bash
pigeon serve      # http://127.0.0.1:8787
```

To keep it running after the terminal closes, detach it:

```bash
nohup pigeon serve >/dev/null 2>&1 &
```

Logs go to `~/.pigeon/logs/pigeon-YYYY-MM-DD.log` either way, so redirecting
the output loses nothing. Stop it with `pkill -x pigeon`.

## Before you sign in: enable IMAP and get an app password

Most providers will not accept your normal login password over IMAP/SMTP. Before
adding the account, log in to your mail provider's web settings and do two
things:

1. **Turn on IMAP/SMTP access.** It is usually off by default and lives under
   Settings, Mail or POP/IMAP, depending on the provider.
2. **Create an app password.** Look in the account's **Security** section —
   two-step verification usually has to be on first — and generate a
   provider-specific password (Gmail calls it an *app password*, NetEase an
   *authorization code*). Copy it; some providers show it only once.

Paste that app password into Pigeon's password field, not your login password.
It works for both receiving and sending.

If the sign-in fails, that is almost always the cause: IMAP still off, or the
login password entered instead of the app password. See [Providers](../providers/)
for the exact steps for Gmail, NetEase and others, including the ones Pigeon
cannot sign in to at all.

## Update

Run the same install line again — it fetches the newest release and replaces
the binary in place:

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

Your mail, accounts, tokens and settings live in the data directory
(`~/.pigeon`, or `%USERPROFILE%\.pigeon` on Windows), not in the binary, so an
update never touches them. Windows users can also run the installer from the
Start Menu or by double-clicking the Desktop icon's folder; the shortcuts and
the downloaded icon are refreshed along with the binary.

Two things to know:

- **Quit Pigeon first.** On Windows a running `pigeon.exe` holds its own file
  open, so the installer stops and asks you to close it. On Linux and macOS,
  replacing the file is safe while it runs, but the running process keeps the
  old version until you restart it.
- **The newest release is not always what you want.** Pin one with
  `--version v0.3.0` / `-Version v0.3.0` to stay on a version you trust, or to
  roll back after a bad update.

Check what you are running with `pigeon version`. To install a specific version
without touching the one you already have, point `--prefix` / `-Prefix` at a
different directory.

## API Token

On first start Pigeon creates `~/.pigeon`, generates an encryption key and
writes an initial API token to the log file — once:

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

`pigeon serve` prints only the URL it listens on; the log lines above go to
`~/.pigeon/logs/pigeon-YYYY-MM-DD.log`. Keep the token — the web UI and remote
clients ask for it (requests from the loopback address are exempt). If you lose
it, create another with `pigeon token create --name web`.

## Open the browser

Pigeon opens http://127.0.0.1:8787 for you. If it does not, visit that address,
paste the API token when prompted, then add your email account with its password
(an app-specific password for Gmail, QQ Mail and 163). Pigeon detects the
provider settings and loads the most recent week of mail.
