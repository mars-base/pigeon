---
title: 搜索
description: 跨邮箱、跨账号搜索本地缓存的邮件。
weight: 60
icon: fa-solid fa-magnifying-glass
menus:
  main:
    identifier: docs-search
    parent: docs
    weight: 60
    params:
      icon: fa-solid fa-magnifying-glass
---

`GET /api/search` 在本地缓存中按子串搜索邮件主题、摘要与正文。

| 查询参数 | 默认值 | 说明 |
| --- | --- | --- |
| `q` | 必填 | 搜索词；缺失或为空返回 `400` |
| `account` | `0`（全部） | 只搜索指定账号 ID |
| `limit` | `20` | 最大结果数，上限 `100` |

```bash
# 所有账号
curl 'http://127.0.0.1:8787/api/search?q=invoice'

# 指定账号并扩大结果数
curl 'http://127.0.0.1:8787/api/search?q=invoice&account=1&limit=50'
```

结果为按时间倒序的邮件摘要，并带上邮箱路径，便于判断命中的位置：

```json
[
  {
    "id": 42,
    "accountId": 1,
    "mailboxId": 1,
    "mailbox": "INBOX",
    "uid": 507,
    "messageId": "<abc@example.com>",
    "subject": "Invoice for November",
    "from": [{"name": "Billing", "address": "billing@example.com"}],
    "date": 1764500000,
    "snippet": "Your invoice is attached…",
    "seen": true,
    "flagged": false,
    "hasAttachments": true,
    "size": 48211
  }
]
```

拿到结果的 `id` 后调用[读取邮件](../messages/#读取单封邮件)获取完整正文。

## 范围与限制

- 只搜索**本地缓存的邮件**。邮箱从未同步过时，请先[同步](../mailboxes/)。
- 匹配是大小写不敏感的 `LIKE` 子串；查询中的 `%` 和 `_` 会被转义，按字面匹配。
- 没有纯文本部分的邮件，其正文会由 HTML 推导，因此正文同样可被搜索到。
- 目前没有专门的全文索引——条件跑在 SQLite 的 `LIKE` 上。对当前缓存窗口
  （首次同步每邮箱 120 封，加上增量批次）速度足够。

MCP 客户端可调用语义相同的 `search_messages` 工具，见 [MCP Server](../mcp/)。