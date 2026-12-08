# Pigeon

English | [简体中文](README.zh.md)

**A simple, beautiful, practical email client** — a single Go binary with a built-in web UI, plus a REST API and MCP so AI agents and command-line users can read, send and summarize mail too.

## Features

- **Zero setup** — one binary, one command, no external database and no frontend build chain; all data lives in local SQLite.
- **Web UI** — open the browser and sign in with your mailbox (providers auto-detected); account and mailbox navigation (accounts collapse); inbox (first sign-in pulls the last 7 days and keeps accumulating — while the page is open, every account's inbox syncs at the configured interval, every minute by default); reading (sandboxed HTML with remote images blocked by default, ↑↓ to switch between messages); star and read flags; compose and reply (CC/BCC, attachments); unified inbox; cross-account search (metadata only by default; advanced search adds sender/subject/date filters plus cached-body search; `/` focuses the search box); English/Chinese UI and configurable sync interval (set in Settings, stored server-side in SQLite); light/dark themes (remembered per browser) and a mobile-friendly layout.
- **Mailbox autoconfig** — enter an email address and the provider (Gmail / Outlook / QQ / 163 …) is detected automatically, with a three-level fallback: Thunderbird ISPDB presets, MX-record probing, then common hostname guesses.
- **REST API** — JSON endpoints, curl-friendly, ready for AI agents or scripts.
- **MCP server** — Streamable HTTP recommended (stdio also supported), 10 built-in mail tools, plugs straight into MCP clients such as Claude Code / Claude Desktop.
- **CLI digest** — `pigeon digest` prints an unread summary in one command, with JSON output.
- **Docs site** — bilingual (English/Chinese) documentation built with Hugo + OINK, including a REST API reference split by business area; source in `site/`.
- **Security** — account passwords are encrypted at rest with AES-256-GCM; API tokens are stored as SHA-256 hashes only; message HTML renders in a sandboxed iframe with remote images blocked by default.

## Quick start

### Install and run

One-line install on Linux (detects x86_64 / aarch64, downloads the latest release into `/usr/local/bin` or `~/.local/bin`):

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

Or build from source: `make build && sudo install -m 0755 pigeon /usr/local/bin/`.

Start the service:

```bash
pigeon serve      # then open http://127.0.0.1:8787 in a browser
```

### Add an account

The easiest way is to open http://127.0.0.1:8787 and enter your mailbox address and password in the dialog — Pigeon detects the provider configuration, signs in and loads the past week of mail. The REST API works too:

```bash
# Probe provider settings first (optional)
curl 'http://127.0.0.1:8787/api/detect?email=someone@gmail.com'

# Create an account (QQ mail shown; IMAP/SMTP hosts can come from the probe above)
curl -X POST http://127.0.0.1:8787/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "password": "auth-code",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'

# Trigger the first sync, then read mail
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=10'
```

Gmail, QQ / 163 and similar providers reject the login password for IMAP: Gmail needs two-factor auth plus an app password; QQ / 163 need IMAP enabled and an authorization code.

## Documentation

Full docs (project overview, quick start, and a REST API reference split by area — accounts, mailboxes, messages, search, sending — plus MCP, CLI, security and architecture) live in `site/`, in English and Chinese.

## Roadmap

- [x] **Web UI basics** — sign-in / account and mailbox navigation (collapsible accounts) / inbox (first sync covers 7 days, keeps accumulating, auto-sync interval configurable, one minute by default) / reading / star and read flags / English and Chinese UI (English by default) / settings stored server-side in SQLite / light and dark themes / mobile layout
- [x] **Web UI advanced** — compose and reply (CC/BCC, attachments) / unified inbox / cross-account search (metadata first; advanced search covers sender, subject, date and cached bodies) / attachment downloads / arrow keys, `/` to search, Esc to close or leave search
- [ ] More settings
- [ ] Scheduled background sync

## REST API

Loopback requests need no authentication, which makes local development easy. Remote access requires `Authorization: Bearer <token>`; the browser UI exchanges a token for an `HttpOnly` session cookie. Every endpoint returns JSON.

```bash
# Health check
curl http://127.0.0.1:8787/api/health

# List accounts
curl http://127.0.0.1:8787/api/accounts

# Read / update client settings (UI language, auto-sync interval)
curl http://127.0.0.1:8787/api/settings
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"refreshIntervalMs": 300000}'

# Sync the inbox
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync

# List the last 20 messages in a mailbox
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=20'

# Read a body (fetched from the server on first access)
curl http://127.0.0.1:8787/api/messages/42

# Mark read and star
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": true, "flagged": true}'

# Cross-account search (subject and from/to metadata only by default; body=1 adds cached bodies)
curl 'http://127.0.0.1:8787/api/search?q=invoice'
curl 'http://127.0.0.1:8787/api/search?from=billing@example.com&subject=invoice&since=1764547200&until=1765151999'
curl 'http://127.0.0.1:8787/api/search?q=renewal&body=1&limit=50&offset=50'

# Send mail
curl -X POST http://127.0.0.1:8787/api/accounts/1/send \
  -H 'Content-Type: application/json' \
  -d '{"to": [{"address": "ops@example.com"}], "subject": "Hello", "text": "Hi!"}'

# Probe provider settings
curl 'http://127.0.0.1:8787/api/detect?email=someone@gmail.com'
```

Remote example:

```bash
TOKEN=$(pigeon token create --name agent)   # the token is shown only once
curl -H "Authorization: Bearer $TOKEN" http://server:8787/api/accounts
```

## MCP (for AI agents)

### Streamable HTTP (recommended)

`pigeon serve` exposes the MCP endpoint at `http://127.0.0.1:8787/mcp` as well. Loopback clients need no credentials; remote clients need a Bearer token:

```json
{
  "mcpServers": {
    "pigeon": {
      "type": "http",
      "url": "http://127.0.0.1:8787/mcp",
      "headers": { "Authorization": "Bearer pigeon_xxx" }
    }
  }
}
```

### stdio (not recommended)

`pigeon mcp` exists only for clients that can attach to MCP strictly as a local subprocess: every client starts its own process against the data directory, bypasses the HTTP token auth, and keeps its own configuration. Prefer the HTTP setup above whenever possible.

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

### Built-in tools

Tool names share a `mail_` prefix so they never clash with other MCP servers.

| Tool | Description |
|------|-------------|
| `mail_list_accounts` | List configured accounts |
| `mail_list_mailboxes` | List an account's mailboxes with unread counts |
| `mail_list_messages` | List the newest messages in a mailbox (optionally unread only) |
| `mail_read_message` | Read a message body (HTML optional, overlong content truncated) |
| `mail_search_messages` | Search locally cached mail; metadata only by default (`from`/`subject`/date filters, `body=true` adds cached bodies) |
| `mail_sync_mailbox` | Fetch new mail |
| `mail_set_message_flags` | Set read / starred flags |
| `mail_delete_message` | Delete a message: moves it to Trash by default; permanent when already in Trash or with `permanent=true` |
| `mail_move_message` | Move a message to another mailbox of the same account (archive, restore, file into a folder) |
| `mail_send_email` | Send mail and save a copy to Sent |

Read tools never change message state; `mail_send_email` is marked OpenWorld, so clients ask for confirmation.

## CLI

```bash
pigeon serve                     # start the web UI + REST + MCP over HTTP
pigeon mcp                       # run the MCP server over stdio
pigeon digest                    # print an inbox summary (latest 10)
pigeon digest --unread --limit 5 # only 5 unread messages
pigeon digest --sync --json      # sync first, then output JSON
pigeon digest --mailbox Sent     # inspect the Sent mailbox
pigeon token create --name ci    # create an API token (non-expiring, shown once)
pigeon token create --name ci --expire 30  # create a token expiring after 30 days
pigeon token list                # list tokens
pigeon token delete <id>         # revoke a token
pigeon account list              # show accounts and lock state
pigeon account lock <id|email>   # lock an account (delete endpoints return 409 until unlocked)
pigeon backup                    # back up the database and secret.key to a tar.gz
pigeon backup --to-dir DIR       # back up into a directory (timestamped filename)
pigeon restore -f FILE           # restore the database and secret.key from a backup
```

Environment variables: `PIGEON_ADDR` (default `127.0.0.1:8787`), `PIGEON_DATA` (default `~/.pigeon`), `PIGEON_DEBUG=1`. To run a development instance alongside the default one:

```bash
PIGEON_ADDR=127.0.0.1:8788 PIGEON_DATA=/tmp/pigeon-dev pigeon serve
```

`pigeon serve` can sync on its own: set “Background sync (server)” in Settings to 5–60 minutes and the server keeps every account's inbox current even with no browser open (user actions take priority; a turn is skipped while the mailer is busy).

## Architecture

```
cmd/pigeon        CLI entry (serve / mcp / digest / token / backup / restore)
internal/store    SQLite persistence + password encryption + token hashing
internal/detect   provider preset detection (ISPDB / MX / guesses)
internal/mailer   IMAP sync, SMTP sending, MIME parsing
internal/api      REST API + auth + MCP HTTP endpoint + static assets
internal/mcpsrv   MCP tool definitions (shared by stdio and HTTP)
web/              embedded web UI (vanilla JS single-page app, no build chain)
site/             docs site (Hugo + OINK, English and Chinese)
```

- First sign-in pulls the past 7 days of bodies for search and offline reading, then syncs incrementally by UID; uncached bodies are fetched on demand when a message is opened.
- Search matches subject and from/to metadata only by default — fast and body-free; `body=1` (or the advanced-search checkbox in the web UI) also matches snippets and bodies, and **only covers already cached bodies**.
- Incremental sync is UID-based; a `UIDVALIDITY` change rebuilds the cache automatically.
- Mail passwords are encrypted with AES-256-GCM using a random `secret.key` (0600). Use `pigeon backup` to bundle the database and key together (the archive contains the decryption key — guard it like a password), and `pigeon restore -f` to restore.
- Logs are also written to `logs/pigeon-YYYY-MM-DD.log` in the data directory, split by local date.

## License

[Apache-2.0](LICENSE)