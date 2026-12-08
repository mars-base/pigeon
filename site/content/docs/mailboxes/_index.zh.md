---
title: 邮箱与同步
description: 查看邮箱列表与计数，执行增量 IMAP 同步。
weight: 40
icon: fa-solid fa-inbox
menus:
  main:
    identifier: docs-mailboxes
    parent: docs
    weight: 40
    params:
      icon: fa-solid fa-inbox
---

## 邮箱对象

```json
{
  "id": 1,
  "accountId": 1,
  "name": "INBOX",
  "path": "INBOX",
  "delimiter": "/",
  "attrs": ["\\Inbox"],
  "uidValidity": 1720000000,
  "uidNext": 512,
  "total": 128,
  "unread": 3,
  "lastSyncAt": 1764550000
}
```

| 字段 | 说明 |
| --- | --- |
| `id` | 邮箱 ID，邮件接口用它引用邮箱 |
| `accountId` | 所属账号 |
| `name` | 显示名（路径最后一段） |
| `path` | IMAP 完整路径，如 `INBOX`、`Archive/2026` |
| `delimiter` | 服务器返回的层级分隔符 |
| `attrs` | IMAP 属性，如 `\Inbox`、`\Sent`、`\Drafts`、`\Junk`、`\Trash` |
| `uidValidity`、`uidNext` | 上次同步记录的 IMAP UID 信息 |
| `total`、`unread` | 上次同步得到的邮件数与未读数 |
| `lastSyncAt` | 上次同步的 Unix 秒；从未同步时为 `0` |

邮箱在账号首次[同步](#同步)后才会出现，新账号在同步前列表为空。

## 查看邮箱列表

`GET /api/accounts/{id}/mailboxes`

```bash
curl http://127.0.0.1:8787/api/accounts/1/mailboxes
```

返回邮箱对象数组，`INBOX` 排在最前。各邮箱的 `unread` 会汇总到账号的
`unread` 字段。

## 同步

`POST /api/accounts/{id}/sync`

```bash
# 同步收件箱（默认）
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync

# 按路径或显示名同步其他邮箱
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync \
  -H 'Content-Type: application/json' \
  -d '{"mailbox": "Sent"}'
```

每次同步会新建一个 IMAP 连接并执行：

1. **刷新邮箱列表**：创建或更新所有可选邮箱及其计数（`STATUS`），同时识别
   服务器的 `\Sent` 邮箱。
2. **选中目标邮箱**（请求体为空或省略 `mailbox` 时为 `INBOX`）。
3. **必要时重置本地缓存**：若 `UIDVALIDITY` 变化，说明 UID 不再可比，会清空
   该邮箱的缓存重新拉取。
4. **基于 UID 增量拉取新邮件**——只获取比本地最大 UID 更大的邮件。

响应：

```json
{
  "mailbox": "INBOX",
  "mailboxes": 6,
  "newMessages": 2,
  "total": 128,
  "unread": 3
}
```

| 字段 | 说明 |
| --- | --- |
| `mailbox` | 本次同步的邮箱路径 |
| `mailboxes` | 服务器上的可选邮箱数量 |
| `newMessages` | 本次同步写入本地的邮件数 |
| `total`、`unread` | 目标邮箱的最新计数 |

### 缓存策略

- 邮箱**首次同步**会保存最近 7 天内收到的全部邮件，含正文。
- 之后的同步每次最多拉取 200 封新邮件。批次不超过 200 封时一并保存正文；
  更大的积压按从新到旧保存，缺失的正文在打开邮件时按需拉取。
- 拉取使用 `BODY.PEEK`，同步不会把邮件标为已读。
- 超出缓存范围的旧邮件**不会**从服务器删除，只是不在本地列表中；打开缺少正文
  的缓存邮件时会单独拉取该封正文。

同步只在被调用时执行——目前还没有后台定时同步。需要新邮件时请调用该接口、
执行 `pigeon digest --sync`，或使用 MCP 的 `mail_sync_mailbox` 工具。

连接或登录 IMAP 服务器失败返回 `502`；已缓存的邮件仍可正常读取。

## 回溯更早的邮件

`POST /api/mailboxes/{id}/fetch-older`

```bash
curl -X POST http://127.0.0.1:8787/api/mailboxes/1/fetch-older \
  -H 'Content-Type: application/json' -d '{}'
```

Web UI 在点击「加载更多」且本地缓存已翻完时调用该接口，拉取比本地最老邮件
更早的邮件：

- 以本地最老邮件为锚点**逐天向前搜索**，单次调用最多取 200 封未缓存的邮件
  （可用 `{"limit": N}` 指定，上限 200）。
- 连续多天没有邮件**不代表**到底，搜索会继续向前直至重新找到邮件；只有确实
  再无更早邮件时才返回 `hasOlder: false`——此时前端隐藏按钮。
- 只保存信封；正文在打开邮件时按需拉取。
- 反复调用会逐天持续回溯，每次响应都会告知是否还有更早的邮件。

响应：

```json
{
  "mailbox": "INBOX",
  "newMessages": 200,
  "hasOlder": true,
  "total": 3176,
  "unread": 1698
}
```

| 字段 | 说明 |
| --- | --- |
| `mailbox` | 本次回溯的邮箱路径 |
| `newMessages` | 本次调用写入本地的邮件数 |
| `hasOlder` | 已探查范围之前是否还有邮件 |
| `total`、`unread` | 该邮箱的最新计数 |

若服务器重置了邮箱的 `UIDVALIDITY`，接口返回 `409`——请先执行常规
[同步](#同步) 重建缓存。