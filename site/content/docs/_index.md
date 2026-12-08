---
title: Documentation
description: Learn how to install, configure and integrate Pigeon.
type: docs
icon: fa-solid fa-book
menus:
  main:
    identifier: docs
    weight: 20
    params:
      icon: fa-solid fa-book
cascade:
  type: docs
  footer_style: slim
---

Pigeon is a local-first email client in a single binary. It syncs IMAP
accounts into SQLite and exposes them through a REST API, an MCP server and a
command-line digest.

Start with the quick start, then jump to the guide for the feature you need.
The REST API guides are split by business area.

- [Quick Start](quickstart/) — Install, run and add your first account
- [Keyboard Shortcuts](shortcuts/) — Every shortcut for mouse-free use
- [Tokens & Auth](tokens/) — Manage API tokens for remote access
- [CLI](cli/) — `pigeon digest` and other commands
- [Backup & Restore](backup/) — Back up the database and secret key, and restore safely
- [Supported Providers](providers/) — Mailbox providers recognised out of the box
- [REST API Basics](api/) — Base URL, authentication, errors and conventions
- [Accounts & Autodetection](accounts/) — Create accounts and detect provider settings
- [Mailboxes & Sync](mailboxes/) — Mailbox listing, counts and IMAP synchronization
- [Messages & Flags](messages/) — Read mail, fetch bodies and change flags
- [Deleting Mail](delete/) — Move messages to Trash or delete them permanently
- [Search](search/) — Search the local cache across accounts
- [Sending Mail](send/) — Send over SMTP and archive to the Sent mailbox
- [MCP Server](mcp/) — Connect AI clients over HTTP (stdio available)
- [Security & Deployment](security/) — Encryption, tokens and running remotely
- [Architecture](architecture/) — Components, data flow and storage layout
{.cards}