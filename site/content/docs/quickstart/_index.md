---
title: Quick Start
description: Build Pigeon, start the server and add your first mail account.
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

> **Note** — `pigeon serve` also serves the built-in web UI at the same
> address: open http://127.0.0.1:8787, sign in with your email address and
> password (an app password for QQ Mail / 163), and the most recent week of
> messages loads automatically. The REST API, CLI and MCP remain fully
> available.

## Requirements

- Go 1.27 or newer to build from source
- A mail account with IMAP/SMTP access (QQ Mail, 163 and similar providers
  require enabling IMAP and using an app-specific password)

## Build and run

```bash
git clone https://github.com/mars-base/pigeon
cd pigeon
make build          # produces ./pigeon
./pigeon serve      # http://127.0.0.1:8787
```

On first start Pigeon creates `~/.config/pigeon`, generates an encryption key
and prints an initial API token once:

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

Keep that token: remote clients need it. Local requests from the loopback
address do not require it.

### Run with Docker

```bash
docker build -t pigeon .
docker run -d --name pigeon -p 8787:8787 -v pigeon-data:/data pigeon
```

The container listens on `0.0.0.0`; requests arriving through the port mapping
are not loopback, so the API token is required.

## Add an account

First, ask Pigeon to detect the provider settings:

```bash
curl 'http://127.0.0.1:8787/api/detect?email=someone@qq.com'
```

Then create the account with those settings (QQ Mail example):

```bash
curl -X POST http://127.0.0.1:8787/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "password": "app-password",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'
```

Ports, security mode and the display name default to `993/465`, `tls` and the
email address, so you can usually omit them. See
[Accounts & Autodetection](../accounts/) for all fields.

## Sync and read mail

```bash
# Fetch the mailbox list and new messages
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync

# List the mailboxes and their unread counts
curl http://127.0.0.1:8787/api/accounts/1/mailboxes

# Recent messages in a mailbox (id from the previous response)
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=10'

# Full message with body
curl http://127.0.0.1:8787/api/messages/42
```

Or from the terminal, without curl:

```bash
./pigeon digest --sync --limit 10
```

## Connect an AI client

Point an MCP client at the stdio server:

```json
{
  "mcpServers": {
    "pigeon": {
      "command": "pigeon",
      "args": ["mcp"]
    }
  }
}
```

Or use the HTTP endpoint exposed by `pigeon serve` at
`http://127.0.0.1:8787/mcp` with a bearer token. See [MCP Server](../mcp/).

## Next steps

- [REST API basics](../api/) — authentication, errors and endpoint map
- [Mailboxes & sync](../mailboxes/) — how incremental sync works
- [MCP Server](../mcp/) — the eight built-in mail tools
- [CLI](../cli/) — digest flags and token management