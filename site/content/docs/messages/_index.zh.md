---
title: 邮件与标记
description: 列出与读取邮件、按需拉取正文，以及修改已读和星标状态。
weight: 50
icon: fa-solid fa-envelope
menus:
  main:
    identifier: docs-messages
    parent: docs
    weight: 50
    params:
      icon: fa-solid fa-envelope
---

## 邮件对象

```json
{
  "id": 42,
  "accountId": 1,
  "mailboxId": 1,
  "mailbox": "INBOX",
  "uid": 507,
  "messageId": "<abc@example.com>",
  "subject": "Invoice for November",
  "from": [{"name": "Billing", "address": "billing@example.com"}],
  "to": [{"name": "", "address": "someone@qq.com"}],
  "cc": [],
  "date": 1764500000,
  "snippet": "Your invoice is attached…",
  "flags": ["\\Seen"],
  "seen": true,
  "flagged": false,
  "answered": false,
  "hasAttachments": true,
  "size": 48211,
  "bodyLoaded": true
}
```

列表接口只返回摘要（不含正文）。打开邮件后额外包含：

| 字段 | 说明 |
| --- | --- |
| `bodyText` | 纯文本正文；邮件没有 text 部分时由 HTML 推导 |
| `bodyHtml` | HTML 正文（若存在） |
| `bodyError` | 正文拉取失败时的临时错误信息 |

正文为空时 `bodyText`/`bodyHtml` 字段会被省略。

## 列出邮箱中的邮件

`GET /api/mailboxes/{id}/messages`

| 查询参数 | 默认值 | 说明 |
| --- | --- | --- |
| `limit` | `50` | 每页数量，最大 `200` |
| `offset` | `0` | 跳过多少封 |
| `q` | — | 主题、摘要或正文的模糊匹配（不区分大小写） |
| `unseen` | — | `1` 或 `true` 时只返回未读邮件 |
| `since` | — | Unix 秒；只返回该时间（含）之后的邮件 |

```bash
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=20&offset=0'
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?unseen=1'
```

按时间倒序（`date DESC, id DESC`）。列表只读本地缓存——不连接 IMAP，也不会
把邮件标为已读。

## 读取单封邮件

`GET /api/messages/{id}`

```bash
curl http://127.0.0.1:8787/api/messages/42
```

若正文未在同步时缓存，Pigeon 会以只读方式选中邮箱，用 `BODY.PEEK` 拉取这封
邮件（不会变成已读）并存入本地后再返回。拉取失败时仍返回邮件信息，但
`bodyError` 有值、`bodyLoaded` 为 `false`。

错误码：邮件不存在返回 `404`，ID 非法返回 `400`。

## 修改标记

`POST /api/messages/{id}/flags`

```bash
# 标为已读并加星
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": true, "flagged": true}'

# 标为未读
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": false}'
```

| 字段 | 说明 |
| --- | --- |
| `seen` | 已读/未读（`\Seen`） |
| `flagged` | 星标（`\Flagged`） |

两者都是可选指针，至少传一个；未传的字段保持不变。Pigeon 先在 IMAP 服务器上
应用变更（以读写方式选中邮箱），再更新本地缓存与邮箱计数，最后返回更新后的
邮件。

| 状态码 | 含义 |
| --- | --- |
| `400` | `seen` 与 `flagged` 都未提供 |
| `404` | 邮件不存在 |
| `502` | IMAP 更新失败，本地未做任何修改 |

通过 API 读取邮件**不会**自动标为已读——客户端应显式调用本接口（内置 Web UI
会在打开邮件时这样做）。MCP 的读类工具遵循同一规则。