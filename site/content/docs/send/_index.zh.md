---
title: 发信
description: 通过 SMTP 发送邮件，归档一份到已发送邮箱，并把草稿保存到草稿箱。
weight: 70
icon: fa-solid fa-paper-plane
menus:
  main:
    identifier: docs-send
    parent: docs
    weight: 70
    params:
      icon: fa-solid fa-paper-plane
---

`POST /api/accounts/{id}/send` 通过 SMTP 发送邮件，并把一份副本追加到账号的
已发送邮箱。

## 请求

```bash
curl -X POST http://127.0.0.1:8787/api/accounts/1/send \
  -H 'Content-Type: application/json' \
  -d '{
    "to": ["ops@example.com"],
    "cc": ["team@example.com"],
    "subject": "Hello from Pigeon",
    "text": "Hi! This was sent by the Pigeon API.",
    "html": "<p>Hi! This was sent by <b>Pigeon</b>.</p>",
    "attachments": [
      {
        "filename": "report.txt",
        "contentType": "text/plain",
        "content": "SGVsbG8gYXR0YWNobWVudA=="
      }
    ]
  }'
```

| 字段 | 说明 |
| --- | --- |
| `to`、`cc`、`bcc` | 纯邮箱地址字符串数组；三者合计至少一个收件人 |
| `subject` | 主题 |
| `text` | 纯文本正文 |
| `html` | 可选的 HTML 备选正文 |
| `inReplyTo` | 可选，被回复邮件的 `Message-ID` |
| `attachments` | 可选，附件数组，见下 |

收件人是字符串（`"ops@example.com"`），不是地址对象。请提供 `text` 或 `html`
（也可以都给）；Pigeon 始终发送纯文本部分，有 HTML 时作为 alternative 附上。

每个附件是一个对象：

| 字段 | 说明 |
| --- | --- |
| `filename` | 必填，附件文件名 |
| `contentType` | 可选，MIME 类型；省略时按文件扩展名推断 |
| `content` | 文件内容，标准 base64 编码 |

整个请求体上限 36 MB（附件 base64 后计入其中）。解码后的附件总量另有
**单封 25 MB** 的上限；两者任一超限都会在建立 SMTP 连接之前直接返回 `400`。
多数邮件服务商在投递时也会拒绝总大小超过约 25 MB 的邮件，此时返回 `502`。

## 响应

```json
{
  "messageId": "b2f4…@qq.com",
  "appended": true
}
```

| 字段 | 说明 |
| --- | --- |
| `messageId` | 生成的 `Message-ID` |
| `appended` | 是否已通过 IMAP 追加到已发送邮箱 |
| `warning` | 发送成功但归档失败时的警告 |

副本写入 `sentMailbox`；服务器存在 `\Sent` 邮箱时会自动更新为该邮箱。追加失败
不影响发送结果，此时返回 `warning` 而不是错误。

## 错误

| 状态码 | 含义 |
| --- | --- |
| `400` | 请求体无效：JSON 解析失败、附件缺少 `filename`、`content` 不是合法 base64，或解码后附件总量超过 25 MB |
| `404` | 账号不存在 |
| `502` | SMTP 投递失败，或地址/配置被拒绝 |

`502` 覆盖连接与认证失败，以及收件人地址非法——Pigeon 无法把邮件交给邮件
服务器。错误信息包含 SMTP 主机和具体原因。

## 说明

- 投递是同步的：请求在 SMTP 会话结束后返回（超时 30 秒）。
- SMTP 客户端强制 TLS：`tls` 模式使用隐式 TLS（SMTPS），`starttls` 升级明文
  连接，`none` 也会尝试 STARTTLS 但允许明文。
- SMTP 认证使用 `PLAIN`。用户名为空时跳过认证（适用于本机中继）。
- 已发送邮件不会直接写入本地缓存；要能通过 API 列出发件记录，请同步 Sent
  邮箱。

## 收件人补全建议

`GET /api/contacts?q=<查询>&limit=8`

```bash
curl 'http://127.0.0.1:8787/api/contacts?q=ann&limit=8'
```

返回最多 `limit` 条（默认 8、最大 50）`{"name", "address"}` 建议，来自最近
3000 封本地缓存邮件的 From/To/Cc 头部聚合。排序为：前缀匹配（地址或姓名）
优先，其次出现频次，最后是最近使用时间。`q` 至少一个字，匹配不区分大小写。
结果只读本地缓存，不连接 IMAP。

Web UI 在 To/Cc/Bcc 输入框中调用该接口显示下拉补全：↑/↓ 移动高亮、
Enter/Tab 选择、Esc 关闭列表、点击选择。选中后把最后一个分隔符（逗号、
分号或空白）之后的输入替换为 `Name <address>` 并追加 `, `。

## 签名与富文本

每个账号可以在**设置 → 账号**页保存一段纯文本签名（点击「完成」时保存）。
Web UI 会自动加上：

- **新邮件**：签名位于正文末尾，光标停在签名上方。
- **回复**：先放签名，随后是 blockquote 包裹的原文引用。
- **切换发件人账号**：签名自动替换为新账号的签名。

写信正文是富文本编辑器，支持粗体、斜体、下划线、无序/有序列表、插入链接和
清除格式。粘贴只保留纯文本；从草稿恢复的 HTML 会先按白名单过滤（段落、换行、
基础强调、列表、引用、标题、`http(s)`/`mailto` 链接）再进入编辑器。发送时
HTML 作为 alternative 附上，`text` 由其纯文本呈现填充；草稿同样保留 HTML，
重新打开可以恢复格式。

API 本身不变——请显式传入 `html`（以及可选的 `text`）。签名属于账号
（`signature` 字段），仅由 Web UI 注入；API 调用方自行组合正文。

## 转发

Web UI 阅读器提供两种转发方式：

- **转发**：打开写信模态，主题预填 `Fwd: <原主题>`，正文为转发的头部信息块
  （发件人/日期/收件人/主题），后接原文纯文本，原附件通过
  `GET /api/attachments/{id}` 重新取回并附上。
- **作为附件转发**：把原始 RFC822 源码下载为 `.eml` 文件并作为附件填入写信
  模态，收件人拿到的是逐字节一致的原始邮件（包括其 HTML 部分与全部头部）。

两种方式都只是预填写信模态；实际发送仍走 `POST /api/accounts/{id}/send`，且
都不会设置 `inReplyTo`（转发会开启新会话）。

### 原始邮件源码

`GET /api/messages/{id}/raw` 返回 IMAP 服务器上保存的原始邮件源码。

```bash
curl -OJ http://127.0.0.1:8787/api/messages/42/raw
```

响应头为 `Content-Type: message/rfc822`、
`Content-Disposition: attachment; filename="<主题>.eml"`。文件名保留字母（含
中文）、数字、空格、`.`、`_`、`-`，其余字符丢弃；若结果为空则回退为
`message-<id>`。

| 状态码 | 含义 |
| --- | --- |
| `200` | 已返回原始源码 |
| `400` | 邮件 ID 无效 |
| `404` | 邮件不存在 |
| `409` | 邮箱的 UIDVALIDITY 已变化（`code: "uid_validity_changed"`），请先同步该邮箱 |
| `502` | 无法从 IMAP 服务器取回源码（`code: "raw_fetch_failed"`） |

源码每次从 IMAP 服务器实时获取，不会写入本地缓存。

## 草稿

`POST /api/accounts/{id}/draft` 把当前写信内容存为草稿而不是发送。请求体与
`/send` 完全相同，**但收件人可省略**——草稿允许没写完。

```bash
curl -X POST http://127.0.0.1:8787/api/accounts/1/draft \
  -H 'Content-Type: application/json' \
  -d '{"to": ["ops@example.com"], "subject": "WIP", "text": "half done"}'
```

邮件会以 `\Draft` + `\Seen` 标记追加到账号的 `\Drafts` 邮箱（按 `\Drafts`
属性定位，与发信查找 `\Sent` 的方式一致）。成功返回 `201`：

```json
{
  "path": "Drafts",
  "uid": 4211,
  "messageId": "b2f4…@qq.com"
}
```

| 字段 | 说明 |
| --- | --- |
| `path` | 草稿追加到的邮箱路径 |
| `uid` | 新草稿的 UID；服务器不支持 UIDPLUS 时为 `0` |
| `messageId` | 生成的草稿 `Message-ID` |

| 状态码 | 含义 |
| --- | --- |
| `201` | 草稿已保存 |
| `400` | 请求体无效（规则同发信） |
| `404` | 账号不存在 |
| `409` | 账号没有 `\Drafts` 邮箱（`code: "no_drafts"`） |
| `502` | IMAP 连接、列表或追加失败 |

Web UI 的写信与回复模态新增**保存草稿**按钮。草稿与其他邮件一样出现在草稿箱；
阅读器中 Replies 按钮会替换为**继续编辑**，重新打开写信模态并预填
To/Cc/主题/正文，附件从服务器取回。再次保存会替换旧版本（先存新草稿，再
永久删除旧副本），发送成功后自动删除草稿。

限制：本地邮件缓存不保存 Bcc 与线程头，因此重新编辑草稿无法恢复 Bcc 字段与
`In-Reply-To`/`References` 头。回复的引用文本保存在正文中不会丢失，但重新
保存或发送编辑后的草稿时 Bcc 收件人会被丢弃，发送后也不再与原线程关联。