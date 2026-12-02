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

Install the `pigeon` binary and put it on your `PATH`, then start the server:

```bash
pigeon serve      # http://127.0.0.1:8787
```

## API Token

On first start Pigeon creates `~/.config/pigeon`, generates an encryption key
and prints an initial API token once:

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

Keep the token — the web UI and remote clients ask for it (requests from the
loopback address are exempt).

## Open the browser

Visit http://127.0.0.1:8787, paste the API token when prompted, then add your
email account with its password (an app-specific password for Gmail, QQ Mail
and 163). Pigeon detects the provider settings and loads the most recent week
of mail.