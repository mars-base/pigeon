---
title: MCP Server
description: 通过 stdio 或 Streamable HTTP 将 AI 客户端接入 Pigeon。
weight: 90
icon: fa-solid fa-robot
menus:
  main:
    identifier: docs-mcp
    parent: docs
    weight: 90
    params:
      icon: fa-solid fa-robot
---

Pigeon 内置 MCP Server，提供 10 个邮件工具。推荐使用 `pigeon serve` 暴露的
`/mcp` HTTP 端点；stdio 仅用于只能以本地子进程方式接入 MCP 的客户端。

**添加 server 之后需要重启 agent**（或新开一个会话）—— 正在运行的 agent
不会感知会话中途新增的 server，不重启就看不到这些工具。

## Streamable HTTP（推荐）

`pigeon serve` 把 MCP 端点挂载在 `/mcp`，无状态运行并使用 JSON 响应
（`application/json`，不是 SSE）。鉴权与 REST API 相同：回环客户端无需凭据，
非回环客户端必须携带 Bearer Token：

```json
{
  "mcpServers": {
    "pigeon-mail": {
      "type": "http",
      "url": "http://127.0.0.1:8787/mcp",
      "headers": { "Authorization": "Bearer pigeon_xxx" }
    }
  }
}
```

也可以不经 CLI，直接编辑 `~/.claude.json`：放进顶层 `mcpServers` 即对本机
所有项目生效；只对某个项目生效则放进
`projects → "<项目绝对路径>" → mcpServers`。追加一个新的键只是新增一个条目，
不影响已有的其它 MCP server；该键名会成为工具命名空间。改完用
`claude mcp list` 验证。

## 在 Claude Code 中配置

MCP 配置在客户端侧完成，与所选 Claude 模型（Opus、Sonnet 等）无关。
Claude Code 用一条命令注册端点：

```bash
claude mcp add --transport http pigeon-mail http://127.0.0.1:8787/mcp
```

默认是 **local scope**：配置写入 `~/.claude.json` 的当前项目路径下，只在
该目录启动 Claude Code 时生效。其它 scope：

```bash
# 本机所有项目可用
claude mcp add --scope user --transport http pigeon-mail http://127.0.0.1:8787/mcp

# 通过仓库根的 .mcp.json 共享给项目
claude mcp add --scope project --transport http pigeon-mail http://127.0.0.1:8787/mcp
```

端点不在回环地址时，token 需要在服务端主机创建、在客户端主机使用。在服务端：

```bash
pigeon token create --name claude
```

复制打印出的 token（只显示一次）。在客户端：

```bash
claude mcp add --scope user --transport http pigeon-mail http://192.168.1.10:8787/mcp \
  -H "Authorization: Bearer <token>"
```

常见部署是 pigeon 服务端在一台主机上，客户端跑在同局域网的个人电脑或
虚拟机里，直接通过 IP 访问，不需要域名。先让服务端监听局域网可达的地址，
例如 `PIGEON_ADDR=0.0.0.0:8787 pigeon serve`。

token 会以明文写入客户端配置。共享的 `.mcp.json` 应改为引用环境变量，
写成 `Bearer ${PIGEON_TOKEN}`。

server 名（上面例子中的 `pigeon-mail`）会成为工具命名空间，工具全名为
`mcp__pigeon-mail__mail_list_messages` 这样的形式。`claude mcp list` 可做连接
健康检查，会话启动时加载 10 个工具。Claude Desktop 等支持自定义
Streamable HTTP connector 的客户端填同一个 URL 即可。

环境导出了 `HTTP_PROXY`/`HTTPS_PROXY`（企业代理常见）时，客户端发往 pigeon
的请求可能被代理劫走，Claude Code 会报类似
`Failed to connect — HTTP 502 trying to load OAuth metadata` 的错误。
需要把回环地址排除在代理之外，让请求直连：

```bash
export NO_PROXY=127.0.0.1,localhost
```

Claude Code 可把它写进 `~/.claude/settings.json` 的 `env` 块持久生效：

```json
{
  "env": {
    "NO_PROXY": "127.0.0.1,localhost,::1",
    "no_proxy": "127.0.0.1,localhost,::1"
  }
}
```

## 在 Codex 中配置

Codex CLI 用 `codex mcp add` 注册端点，条目写入用户级
`~/.codex/config.toml`：

```bash
codex mcp add pigeon-mail --url http://127.0.0.1:8787/mcp
```

等价的 `~/.codex/config.toml` 配置为：

```toml
[mcp_servers.pigeon-mail]
url = "http://127.0.0.1:8787/mcp"
```

`codex mcp list` 查看已配置的 server 与连接状态，`codex mcp remove pigeon-mail`
注销 server。端点不在回环地址时，token 需要在服务端主机创建、在客户端主机
使用。在服务端：

```bash
pigeon token create --name codex
```

复制打印出的 token（只显示一次）。在客户端把环境变量写进 shell 配置文件，
并在 `config.toml` 中引用：

```bash
export PIGEON_TOKEN=<token>
```

```toml
[mcp_servers.pigeon-mail]
url = "http://192.168.1.10:8787/mcp"
bearer_token_env_var = "PIGEON_TOKEN"
```

`enabled = false` 可在不删除配置的情况下停用 server；`required = true` 会让
`codex exec` 在 server 无法启动时直接报错退出。Codex 同样遵循 `NO_PROXY`，
所以配置了 `HTTP_PROXY`/`HTTPS_PROXY` 时要像 Claude Code 一样加上
`NO_PROXY=127.0.0.1,localhost`。

## stdio（不推荐）

`pigeon mcp` 只适合无法连接 HTTP MCP 的客户端：每个客户端都会单独启动一个
进程，直接打开同一数据目录，绕过 HTTP 的 Token 鉴权（进程所属的 OS 用户就是
唯一权限边界），且需要为每个客户端单独维护配置。建议优先使用上面的 HTTP 端点。

```json
{
  "mcpServers": {
    "pigeon-mail": {
      "command": "pigeon",
      "args": ["mcp"]
    }
  }
}
```

该进程从 stdin/stdout 收发 MCP JSON-RPC，日志写入 stderr。它打开与
`pigeon serve` 相同的数据目录（默认 `~/.pigeon`）；自定义目录时在
`args` 中加 `--data DIR`。

## 工具列表

工具名统一带 `mail_` 前缀，避免同时接入多个 MCP server 时与其它 server
的同名工具混淆。

| 工具 | 参数 | 说明 |
| --- | --- | --- |
| `mail_list_accounts` | — | 账号列表与未读数 |
| `mail_list_mailboxes` | `account`? | 邮箱列表、未读/总数与属性 |
| `mail_list_messages` | `account`?、`mailbox`?、`limit`?、`unseenOnly`? | 按时间倒序的邮件摘要；只做列表，不做文本搜索 |
| `mail_read_message` | `id`、`includeHtml`? | 完整邮件；未缓存时自动拉取正文 |
| `mail_search_messages` | `query`?、`from`?、`subject`?、`body`?、`since`?、`until`?、`account`?、`limit`? | 跨邮箱搜索本地缓存邮件；匹配规则与 Web UI 搜索栏一致 |
| `mail_sync_mailbox` | `account`?、`mailbox`? | 通过 IMAP 拉取新邮件 |
| `mail_set_message_flags` | `id`、`seen`?、`flagged`? | 修改服务器与本地的已读/星标状态 |
| `mail_delete_message` | `id`、`permanent`? | 服务器与本地的删除；默认移入回收站，已在回收站或 `permanent=true` 时永久删除 |
| `mail_move_message` | `id`、`mailbox` | 把邮件移动到同账号的另一个邮箱（归档、还原、归入文件夹） |
| `mail_send_email` | `account`?、`to`、`cc`?、`bcc`?、`subject`、`text`、`html`?、`inReplyTo`?、`attachments`? | SMTP 发送并归档到已发送 |

参数说明：

- `account` 支持账号 **ID、邮箱地址或名称**；仅配置一个账号时可以省略。
- `mailbox` 支持**路径或显示名**，默认 `INBOX`。
- `mail_list_messages` 默认 20 条、最多 100 条；`mail_search_messages` 相同。
- 文本搜索只走 `mail_search_messages`，匹配规则与 Web UI 搜索栏一致；`mail_list_messages`
  不接受文本过滤，只按时间倒序列出单个邮箱。
- `mail_search_messages` 要求 `query`、`from`、`subject`、`since`、`until` 至少
  提供一个；未指定 `account` 时搜索所有账号。`since`/`until` 接受
  `YYYY-MM-DD`（本地时间，`until` 含当天整日）或 RFC3339 时间戳。
- `mail_read_message` 返回的纯文本截断到 64 KiB；`includeHtml` 时 HTML 最多
  256 KiB。它**不会**把邮件标为已读。邮件带附件时，结果中包含
  `{id, filename, contentType, size}` 元数据数组，附件字节通过 REST 接口
  `GET /api/attachments/{id}` 下载。本地存储的附件单文件上限 25 MB，超限的
  附件会被跳过、不出现在数组中。
- `mail_send_email` 接受 `attachments` 数组，元素为 `{filename, contentType?,
  content}`，其中 `content` 为标准 base64。需要用户明确意图。它标注为非幂等
  （non-idempotent）与 OpenWorld，
  支持确认提示的 MCP 客户端会先向用户确认。
- `mail_delete_message` 在 IMAP 服务器与本地同时删除邮件。默认移入账号的回收站
  邮箱；邮件已在回收站、或 `permanent=true` 时直接永久删除。账号没有回收站
  邮箱时默认删除会报错，用户确认后可改用 `permanent=true` 重试。锁定账号
  不能删除邮件。该工具标注为破坏性（destructive），
  支持确认提示的 MCP 客户端会先向用户确认。
- `mail_move_message` 在邮件所属账号内解析 `mailbox`——先按路径精确匹配，再按
  唯一显示名匹配；匹配失败的错误信息会列出可用路径。归档即移动到带
  `\Archive` 属性的邮箱，回收站还原即移回收件箱。锁定账号仍可移动邮件
  （锁只禁止删除）。该工具标注为 OpenWorld，
  支持确认提示的 MCP 客户端可能先向用户确认。

## 输出结构

MCP 输出是 REST 对象的 JSON 友好变体。日期为 ISO-8601 UTC 字符串
（如 `2026-12-01T08:30:00Z`），而不是 Unix 秒。示例：

```json
// mail_list_messages
{
  "account": "someone@qq.com",
  "mailbox": "INBOX",
  "messages": [
    {
      "id": 42,
      "accountId": 1,
      "subject": "Invoice for November",
      "from": [{"name": "Billing", "address": "billing@example.com"}],
      "date": "2026-11-30T10:00:00Z",
      "snippet": "Your invoice is attached…",
      "seen": false,
      "flagged": false,
      "hasAttachments": true
    }
  ]
}
```

```json
// mail_sync_mailbox
{"mailbox": "INBOX", "mailboxes": 6, "newMessages": 2, "total": 128, "unread": 3}
```

```json
// mail_send_email
{"ok": true, "messageId": "b2f4…@qq.com", "appended": true}
```

```json
// mail_move_message
{"ok": true, "mailbox": "Archive"}
```

## 推荐流程

服务端的内置指令会引导 Agent 按以下方式使用：

1. 先 `mail_list_accounts` → `mail_list_mailboxes` 了解有哪些账号和邮箱。
2. 若邮箱为空或过旧，调用 `mail_sync_mailbox`。
3. 用 `mail_list_messages` / `mail_search_messages` 找邮件，`mail_read_message` 读正文。
4. 只有用户希望改变已读/星标状态时才调用 `mail_set_message_flags`。
5. 用 `mail_move_message` 归档或归入文件夹，或把邮件从回收站还原。
6. 仅在用户明确要求删除邮件时调用 `mail_delete_message`；除非用户要求永久删除，
   保持默认的移入回收站行为。
7. 仅在用户明确要求发送、并确认收件人与内容后调用 `mail_send_email`。

## 示例 prompt

工具名带 server 名，所以在 prompt 里点名 server，客户端才会选 pigeon 的工具
而不是其它 MCP server 的。写你注册时用的名字即可（上面的配置示例是
`pigeon-mail`）：

- 「用 pigeon-mail 查一下我今天的邮件」
- 「用 pigeon-mail 的搜索功能，找标题包含「告警」的邮件，只看最近 7 天」

下面的 prompt 可以直接粘贴使用。每个都会驱动一串工具，说明里写了具体是哪些，
方便你在发出之前先知道 Agent 会做什么。

**汇总今日邮件，标出要紧的**

> 用 pigeon-mail 汇总我今天的邮件，告诉我哪些比较重要、哪些需要回复。

`mail_search_messages` 只传 `since`（今天）就能拿到今天所有账号的邮件，不需要
任何关键词。问「哪些重要」是关键——它会让 Agent 用 `mail_read_message` 打开正文，
而不是停在标题列表。

**梳理未读**

> 用 pigeon-mail 过一遍我的未读邮件，告诉我哪些还在等我处理。

`mail_list_accounts` 先看未读数分布，再 `mail_list_messages` 配合 `unseenOnly`。
配置了多个账号时 Agent 必须传 `account`，否则工具会返回可选账号列表让它挑。

**找一封特定的邮件**

> 用 pigeon-mail 找一下上个月 Acme 发来的发票，告诉我金额和到期日。

`mail_search_messages` 用 `from` 加 `since`/`until` 时间窗，命中后
`mail_read_message` 读正文。加一句「也搜正文」，Agent 会把 `body` 设为 `true`，
这样还会匹配缓存的摘要和正文——邮箱大时会更慢。

**先同步再汇报**

> 用 pigeon-mail 先同步 INBOX，再告诉我昨天以来有哪些新邮件。

`mail_sync_mailbox` 会先从 IMAP 拉新邮件再搜索，报告才覆盖缓存里还没有的邮件。
这句话值得明说：不加的话，Agent 只会报告上次同步时缓存下来的内容。

**先读再处理**

> 用 pigeon-mail 搜标题带「通知」的未读邮件，读完内容后全部标为已读。

读邮件本身不会把邮件标为已读，所以 `mail_set_message_flags` 是独立且明确的一步。

**归档处理完的邮件**

> 用 pigeon-mail 列出 INBOX 里 30 天前已读的邮件，然后归档。

`mail_search_messages` 找出候选，`mail_move_message` 逐封移入该账号的归档邮箱
——`mail_list_mailboxes` 返回的 `attrs` 里能看到哪个是归档。移动会改动 IMAP 服务器
而不只是本地缓存，所以让它先列出来是合理的。

**起草回复，等你确认**

> 用 pigeon-mail 找到房东最近发来的那封邮件，起草一封回复说周五到，先给我看再发。

`mail_send_email` 会立即通过 SMTP 发出，所以「先给我看」能保证发送是明确决定。
会弹确认的客户端也会在发出前再问一次。

在 Claude Code 里，`/mcp` 查看已配置的 MCP server 状态、工具列表、认证情况。
不确定有哪些工具时，直接问：「pigeon-mail 有哪些工具能用？」