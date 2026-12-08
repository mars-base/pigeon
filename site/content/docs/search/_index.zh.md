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

`GET /api/search` 在本地缓存中跨所有账号搜索。默认只匹配**元数据**——主题、
发件人与收件人字段——即使邮箱很大也能快速返回；设置 `body=1` 可把查询扩展
到邮件正文。

| 查询参数 | 默认值 | 说明 |
| --- | --- | --- |
| `q` | — | 在主题、发件人/收件人字段中查找的文本（`body=1` 时还包括摘要与正文） |
| `from` | — | 只返回发件人姓名或地址包含该文本的邮件 |
| `subject` | — | 只返回主题包含该文本的邮件 |
| `since` | — | 只返回日期不早于该 Unix 时间戳（秒）的邮件 |
| `until` | — | 只返回日期不晚于该 Unix 时间戳（秒）的邮件 |
| `body` | `0` | 设为 `1`/`true` 时同时匹配已缓存正文的摘要与正文文本 |
| `account` | `0`（全部） | 只搜索指定账号 ID |
| `limit` | `50` | 最大结果数，上限 `200` |
| `offset` | `0` | 跳过前 N 条结果，用于翻页 |

`q`、`from`、`subject`、`since`、`until` 至少要提供一个，否则返回 `400`；
`since > until` 的倒置区间同样返回 `400`。

```bash
# 跨所有账号的元数据搜索
curl 'http://127.0.0.1:8787/api/search?q=invoice'

# 高级：发件人 + 主题 + 日期范围
curl 'http://127.0.0.1:8787/api/search?from=billing@example.com&subject=invoice&since=1764547200&until=1765151999'

# 正文搜索，第二页
curl 'http://127.0.0.1:8787/api/search?q=renewal&body=1&limit=50&offset=50'
```

结果为按时间倒序的邮件摘要（`date` 降序，同时间按 `id` 降序），并带上账号
与邮箱路径，便于判断命中的位置：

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

## Web 界面

- 在邮件列表上方的搜索框中输入并回车，即跨所有账号搜索；在应用内按 `/`
  可直接聚焦搜索框。
- 每条结果带来源账号标签；跨账号的结果也能直接打开阅读。
- 展开**高级搜索**可设置发件人、主题、日期范围，并勾选**同时搜索正文**。
- 按 Esc 或点击 × 按钮退出搜索，回到之前的邮箱列表。

## 范围与限制

- 只搜索**本地缓存的邮件**。邮箱从未同步过时，请先[同步](../mailboxes/)。
- 匹配是大小写不敏感的 `LIKE` 子串；查询中的 `%` 和 `_` 会被转义，按字面
  匹配。发件人匹配跑在存储的地址 JSON 上，因此字面词 `name`/`address`
  也可能命中。
- `body=1` 只搜索**已缓存的正文**——正文是懒加载的，打开过的邮件才会进入
  可搜索集合。大邮箱上的正文搜索会明显变慢。
- 目前没有专门的全文索引——条件跑在 SQLite 的 `LIKE` 上；日期索引让跨整个
  缓存的最新优先翻页保持廉价。

MCP 客户端可调用语义相同的 `mail_search_messages` 工具，见 [MCP Server](../mcp/)。