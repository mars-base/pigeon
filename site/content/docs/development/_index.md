---
title: Development
description: Build, test, document and contribute to Pigeon.
weight: 130
icon: fa-solid fa-code-branch
menus:
  main:
    identifier: docs-development
    parent: docs
    weight: 130
    params:
      icon: fa-solid fa-code-branch
---

## Requirements

- Go 1.27 or newer for the server and CLI
- Hugo Extended 0.168+ to build this documentation site
- No Node.js toolchain is needed: the web UI is plain HTML/CSS/JS embedded at
  build time

## Repository layout

```
cmd/pigeon        CLI entry point
internal/store    SQLite storage and encryption
internal/detect   provider autodetection
internal/mailer   IMAP sync and SMTP sending
internal/api      REST API, auth and static files
internal/mcpsrv   MCP tools
web               embedded web UI (vanilla JS, no build step)
site              this Hugo documentation site
tmp               local reference checkouts (git-ignored)
```

## Common commands

```bash
make build     # build ./pigeon with the version stamped in
make run       # build and start the server
make dev       # serve the web UI from disk with live reload
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt the Go source
make tidy      # go mod tidy
```

Version injection uses `-X github.com/mars-base/pigeon/internal/version.Version`.

### Documentation site

```bash
make docs                     # hugo server at http://localhost:1313
scripts/serve-docs.sh start   # background server; auto-picks a free port
scripts/serve-docs.sh status  # also: stop, restart, log
make docs-build               # static build into site/public
```

`serve-docs.sh` starts at port 1313 and skips to the next free port when it is
already taken by another local site.

The site is built with the [OINK](https://oink.pgsty.com/) Hugo theme. Content
lives in `site/content/docs/`; every page has an English original and a
`*.zh.md` translation.

## Tests

The test suite runs against real SQLite databases in temporary directories —
no mocks:

| Package | Coverage |
| --- | --- |
| `internal/store` | Encryption, cascades, mailbox upserts, message storage, flags, tokens |
| `internal/mailer` | MIME parsing (multipart, HTML-only, invalid input) |
| `internal/api` | Auth, account CRUD, message and search endpoints, MCP handshake, static files |

Run everything with `make test` (or `go test ./...`). Tests create their own
temp data directories, so they never touch `~/.config/pigeon`.

## Logs

`serve`, `mcp` and `digest --sync` write structured logs to stderr and to
`<data-dir>/logs/pigeon-YYYY-MM-DD.log`, one file per local date. Every API
request is logged with method, path, status and duration. Set `PIGEON_DEBUG=1`
to include debug-level entries such as IMAP connection details.

## Web UI

The web UI is a dependency-free vanilla JS single-page app (`web/index.html`,
`app.js`, `style.css`) embedded through `web/embed.go`, so the binary stays
self-contained with no Node.js build step. It is a pure REST API client:

- **Mailbox login** — an email + password dialog calls `GET /api/detect` to
  fill IMAP/SMTP settings, then `POST /api/accounts` and the first
  `POST /api/accounts/{id}/sync`. A failed sync rolls the account back. The
  dialog hints at provider-specific credentials: Gmail links to Google's App
  Passwords page (best opened with Chrome on the phone if your passkey or
  2-Step Verification lives there), and NetEase / Tencent providers open their
  webmail so an authorization code can be created.
- **Inbox browsing** — accounts and mailboxes in the sidebar; account groups
  are collapsed by default and expand on click. The message list shows all
  locally cached messages newest-first, 50 per page. The cache starts at 7 days
  before the account's first sync and grows with every sync.
- **Live receiving** — while the page is open, the open mailbox and every
  other account's inbox sync on the interval chosen under Settings (every
  minute by default; 30 seconds to 15 minutes, or off); lists and unread
  badges refresh, each account in the sidebar shows how long ago it last
  synced, and a toast announces newly arrived mail. Returning to the tab
  triggers an immediate refresh.
- **Settings** — display language and sync interval are saved in the server's
  SQLite database, so every browser pointed at the same instance shares them.
  The database is created and seeded with defaults (English, one minute) on
  first start.
- **Languages** — the interface ships in English (the default) and Chinese.
  Pick the display language under Settings (the button below *Add account*).
- **Reader** — text bodies or sandboxed HTML iframes with remote images
  blocked, star toggle, auto mark-as-read on open. With a message open,
  the ↑ / ↓ arrow keys move to the previous / next message, scrolling the
  list along and loading more when the end is reached.
- **Remote access** — a token dialog stores the bearer token in
  `localStorage` when Pigeon is reached over the network.

Still to come: compose/reply, cross-account search, attachments and more
settings. A future desktop GUI would reuse the same API — no separate backend
logic.

During development run `make dev` (or `pigeon serve --web web`): HTML, CSS and
JS are served from `web/` with caching disabled, and open pages reload
automatically when a file changes — no rebuild or restart needed.

The dev server listens on the default `127.0.0.1:8787`; override it to run
alongside an existing instance:

```bash
PIGEON_ADDR=127.0.0.1:8788 make dev
```

`PIGEON_DATA` can likewise point at a separate data directory.

## Docker

```bash
docker build -t pigeon .
docker run -d -p 8787:8787 -v pigeon-data:/data pigeon
```

The image builds with `CGO_ENABLED=0`, runs as a non-root user and listens on
`0.0.0.0:8787` with the data volume at `/data`.

## Contributing

- Keep pull requests focused; discuss larger features in an issue first.
- Run `make fmt`, `make vet` and `make test` before opening a PR.
- Update both language versions of documentation pages when behavior changes.
- API and database formats are versioned pragmatically; v0.x may change without
  notice, so pin a commit if you depend on the API.