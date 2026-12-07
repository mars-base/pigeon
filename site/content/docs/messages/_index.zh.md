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
  "inReplyTo": "<def@example.com>",
  "references": ["<abc@example.com>", "<def@example.com>"],
  "threadKey": "<abc@example.com>",
  "bodyLoaded": true,
  "attachments": [
    {"id": 7, "filename": "invoice.pdf", "contentType": "application/pdf", "size": 48211}
  ]
}
```

列表接口只返回摘要（不含正文）。`inReplyTo`、`references`、`threadKey`
为空时会省略。打开邮件后额外包含：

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

## 列出会话（线程）

`GET /api/mailboxes/{id}/threads`

支持与邮件列表相同的 `limit`、`offset`、`q`、`unseen`、`since` 查询参数，
但按整个会话而不是单封邮件分页。

```bash
curl 'http://127.0.0.1:8787/api/mailboxes/1/threads?limit=20'
```

```json
[
  {
    "threadKey": "<abc@example.com>",
    "subject": "Re: 11 月发票",
    "latestDate": 1764500000,
    "count": 3,
    "unread": 1,
    "messages": [
      {"id": 42, "subject": "11 月发票", "inReplyTo": "", "threadKey": "<abc@example.com>"},
      {"id": 57, "subject": "Re: 11 月发票", "inReplyTo": "<abc@example.com>"},
      {"id": 61, "subject": "Re: 11 月发票", "inReplyTo": "<def@example.com>"}
    ]
  }
]
```

会话按其中最新一封的时间倒序排列；会话内的 `messages` 按时间正序
（`date ASC, id ASC`，旧→新）。`subject` 取最新一封的主题，`count`/`unread`
统计本邮箱内整个会话的封数与未读数。`messages` 中的每一项都是普通邮件摘要
（`inReplyTo`、`references`、`threadKey` 为空时省略）。与邮件列表一样，该
接口只读本地缓存。

会话关系在同步时根据每封邮件的 In-Reply-To 与 References 头解析：Pigeon 先
继承本地已知的第一条被引用邮件的会话键，其次取 In-Reply-To，再退到邮件自身
的 Message-ID；完全没有 Message-ID 的邮件使用归一化主题兜底（去掉
`Re:`/`Fwd:`/`回复:`/`转发:` 前缀、折叠空白、转小写，加 `subj:` 前缀）。
会话字段上线前同步的邮件各自以 `uid:` 键单独成会话；打开已缓存正文的邮件
不会重新拉取，因此不会回填这类历史邮件的头信息。回复先于父邮件到达时也可
能临时分叉，直至父邮件在后续同步中出现。

Web 界面的会话视图见[设置 → 会话视图](../settings/#会话视图)；搜索结果、
星标邮件与统一收件箱始终通过 `/messages` 平铺展示。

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

## 移动邮件

`POST /api/messages/{id}/move`

```bash
curl -X POST http://127.0.0.1:8787/api/messages/42/move \
  -H 'Content-Type: application/json' \
  -d '{"mailboxId": 7}'
```

| 字段 | 说明 |
| --- | --- |
| `mailboxId` | 目标邮箱，必须属于邮件所在账号 |

移动先在 IMAP 服务器上完成：Pigeon 把邮件复制到目标邮箱并 expunge 源副本
（服务器支持 UIDPLUS 时按 UID 精确清理），随后在一个事务里更新本地缓存——
邮件保留本地 `id`，`mailboxId` 与 `uid` 换成目标邮箱的，两个邮箱的计数同步
调整。归档与还原都是普通移动：归档以带 `\Archive` 属性的邮箱为目标，回收站
还原以收件箱为目标。锁定账号仍可移动邮件；锁只禁止删除。

响应为 `{"ok": true, "message": {…}}`，`message` 是移动后的邮件。服务器不支持
UIDPLUS 时目标 UID 暂时未知，此时 `message` 为 `null`，副本会在目标邮箱下次
同步时出现。

| 状态码 | 含义 |
| --- | --- |
| `400` | ID 非法、`mailboxId` 缺失/非法，或目标邮箱属于其他账号 |
| `404` | 邮件或邮箱不存在 |
| `409` | 邮箱的 UIDVALIDITY 在服务器上已变化；同步该邮箱后重试 |
| `502` | IMAP 移动失败（连接、登录或服务器错误） |

## 删除邮件

`DELETE /api/messages/{id}`

```bash
# 移入回收站
curl -X DELETE http://127.0.0.1:8787/api/messages/42

# 永久删除
curl -X DELETE 'http://127.0.0.1:8787/api/messages/42?permanent=true'
```

Pigeon 先在 IMAP 服务器上执行删除，成功后才删除本地缓存行——请求失败时缓存保持不变。
默认把邮件移入账号的回收站邮箱；传 `permanent=true` 可跳过回收站复制、直接永久删除。
回收站判定、UID 安全的 expunge、锁定账号与完整状态码表见[删除邮件](../delete/)。