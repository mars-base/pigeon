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