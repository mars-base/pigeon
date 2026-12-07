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
  "bodyLoaded": true,
  "attachments": [
    {"id": 7, "filename": "invoice.pdf", "contentType": "application/pdf", "size": 48211}
  ]
}
```

列表接口只返回摘要（不含正文）。打开邮件后额外包含：

| 字段 | 说明 |
| --- | --- |
| `bodyText` | 纯文本正文；邮件没有 text 部分时由 HTML 推导 |
| `bodyHtml` | HTML 正文（若存在） |
| `bodyError` | 正文拉取失败时的临时错误信息 |
| `attachments` | 已存储附件的元数据（`id`、`filename`、`contentType`、`size`）；邮件带附件且已缓存到本地时出现 |

正文为空时 `bodyText`/`bodyHtml` 字段会被省略。附件内容不会内联进邮件对象，
下载请走 `GET /api/attachments/{id}`。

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

## 列出星标邮件

`GET /api/starred/messages`

```bash
curl 'http://127.0.0.1:8787/api/starred/messages?limit=20&offset=0'
```

返回所有账号中带星标（`flagged`）的邮件，按时间倒序（`date DESC, id DESC`）。
支持与上面的邮箱列表相同的 `limit`、`offset`、`q`、`unseen`、`since` 查询参数
（`limit` 默认 50、最大 200）。同样只读本地缓存；没有星标邮件时返回空数组
`[]`，而不是 `404`。

## 读取单封邮件

`GET /api/messages/{id}`

```bash
curl http://127.0.0.1:8787/api/messages/42
```

若正文未在同步时缓存，Pigeon 会以只读方式选中邮箱，用 `BODY.PEEK` 拉取这封
邮件（不会变成已读）并存入本地后再返回。拉取失败时仍返回邮件信息，但
`bodyError` 有值、`bodyLoaded` 为 `false`。

附件随原始 MIME 一起到达，在同一次拉取中写入本地。单个文件上限 **25 MB**——
超过上限的附件会被跳过（不出现在 `attachments` 数组中，也无法下载），邮件
其余内容与其他附件正常保存。附件存储上线前缓存的邮件会在首次打开时补齐：
Pigeon 重新拉取一次原始邮件、解析附件入库，之后每次请求都直接读本地、不再
触网。补齐失败只记日志，不影响邮件本身的返回。

错误码：邮件不存在返回 `404`，ID 非法返回 `400`。

## 下载附件

`GET /api/attachments/{id}`

```bash
curl -OJ http://127.0.0.1:8787/api/attachments/7
```

返回文件原始字节，`Content-Disposition: attachment` 携带附件的**原始文件名**，
客户端按该名称保存——`curl -OJ`、浏览器下载与 `a[download]` 均遵循此头。
非 ASCII 文件名使用 RFC 5987（`filename*=`）编码；邮件中缺失文件名的附件
以 `attachment` 命名保存。下载直接读本地 SQLite 缓存——不经过 IMAP——并支持
`Range` 请求。

| 状态码 | 含义 |
| --- | --- |
| `400` | 附件 ID 非法 |
| `404` | 附件不存在（或尚未缓存——先打开所属邮件） |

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

两者都是可选指针，至少传一个；未传的字段保持不变。本地缓存**始终**更新——即使
服务商不支持 `\Flagged` 或邮箱是只读的，星标也会保留在本地。Pigeon 会先尽力向
IMAP 服务器发送 `STORE`；如果失败（不支持该标记、邮箱只读、服务器不可达），
只记一条 warning 日志，变更仍然保存在本地。接口返回更新后的邮件。

| 状态码 | 含义 |
| --- | --- |
| `400` | `seen` 与 `flagged` 都未提供 |
| `404` | 邮件不存在 |
| `500` | 本地数据库更新失败 |

通过 API 读取邮件**不会**自动标为已读——客户端应显式调用本接口（内置 Web UI
会在打开邮件时这样做）。MCP 的读类工具遵循同一规则。

## 删除邮件

`DELETE /api/messages/{id}`

```bash
# 移入回收站
curl -X DELETE http://127.0.0.1:8787/api/messages/42

# 永久删除
curl -X DELETE 'http://127.0.0.1:8787/api/messages/42?permanent=true'
```

Pigeon 先在 IMAP 服务器上执行删除，成功后才删除本地缓存行——请求失败时缓存保持不变。
默认行为是把邮件复制到账号的 `\Trash` 回收站邮箱，再从原邮箱中 expunge；邮件本来就在
回收站中时直接永久删除。传 `permanent=1`（或 `permanent=true`）可跳过回收站复制，
直接永久删除。

expunge 对 UID 是安全的：服务器支持 `UIDPLUS`（IMAP4rev2 隐含支持）时 Pigeon 使用
`UID EXPUNGE`，只删除目标邮件。没有 UIDPLUS 时退回普通 `EXPUNGE`，若邮箱中已有其他
邮件带 `\Deleted` 标记，则返回 `502` 拒绝操作——该检查在任何改动之前执行，服务器保持
原状。若复制到回收站成功但 expunge 失败，邮件会在服务器上同时存在于两个邮箱，请求
返回 `502`；下次同步会反映真实状态。

锁定账号（见 `pigeon account lock`，或在本机 Web UI「设置 → 锁定」中解除）不允许
删除邮件，需先解锁。

| 状态码 | 含义 |
| --- | --- |
| `204` | 已删除，无响应体 |
| `400` | 邮件 ID 非法 |
| `404` | 邮件不存在 |
| `409` | 账号没有回收站邮箱（`code: "no_trash"`，可改用 `permanent=true` 重试）；或邮箱 UIDVALIDITY 已变化——先执行同步 |
| `423` | 账号已锁定——先解锁 |
| `500` | 本地数据库更新失败 |
| `502` | IMAP 操作失败；本地缓存保持不变 |

内置 Web UI 提供同样的入口：阅读器工具栏的垃圾桶按钮、悬停列表行时出现的按钮，
以及打开邮件时按 Delete 键。删除回收站中的邮件会先弹出确认框，因为该操作无法撤销。