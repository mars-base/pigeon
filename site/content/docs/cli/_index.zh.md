---
title: CLI
description: 在终端里启动服务、同步、查看摘要和管理 Token。
weight: 17
icon: fa-solid fa-terminal
menus:
  main:
    identifier: docs-cli
    parent: docs
    weight: 17
    params:
      icon: fa-solid fa-terminal
---

`pigeon` 二进制既是服务器，也是一个小型邮件客户端。

```bash
pigeon serve [--addr ADDR] [--data DIR]   # Web UI + REST API + MCP HTTP
pigeon mcp [--data DIR]                   # stdio 方式的 MCP Server（优先 /mcp）
pigeon digest [flags]                     # 打印邮件摘要
pigeon backup [-o FILE | --to-dir DIR]    # 备份数据库与 secret.key
pigeon restore [-f FILE]                  # 从备份恢复数据库与 secret.key
pigeon token create|list|delete ...       # 管理 API Token
pigeon account list|lock|unlock ...       # 查看与锁定邮箱账号
pigeon version
pigeon help
```

不带子命令运行 `pigeon` 等同于 `pigeon serve`。

## digest

从本地缓存打印邮箱摘要——无需启动服务器，直接打开数据目录。

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--account` | 唯一账号 | 账号 ID、邮箱或名称 |
| `--mailbox` | `INBOX` | 邮箱路径或显示名 |
| `--limit` | `10` | 显示的邮件数量 |
| `--unread` | — | 只看未读 |
| `--sync` | — | 打印前先同步；同步失败时回退到缓存并提示 |
| `--json` | — | 输出 JSON 而不是表格 |
| `--data` | `~/.pigeon` | 数据目录 |

```bash
pigeon digest                          # 最近的收件箱邮件
pigeon digest --unread --limit 5       # 5 封未读
pigeon digest --sync --json            # 先同步，输出 JSON
pigeon digest --mailbox Sent           # 查看已发送
```

输出示例：

```
Inbox · someone@qq.com · 3 unread / 128 total

11-30 10:00 ●    Billing       Invoice for November
11-29 18:24      GitHub        [pigeon] New release published
11-28 09:12 ● ★  Ada Lovelace  Re: design review
```

`●` 表示未读，`★` 表示星标。表头的邮箱名取服务端显示名（`INBOX` 特判为
`Inbox`），计数与列标签固定为英文，不随界面语言变化。加 `--json` 时输出：

```json
{
  "account": "someone@qq.com",
  "mailbox": "INBOX",
  "unread": 3,
  "total": 128,
  "messages": [
    {"id": 42, "subject": "Invoice for November", "date": 1764500000, "seen": false, "...": "..."}
  ]
}
```

## backup

`pigeon backup` 把 `pigeon.db` 的一致性快照、解密账号密码用的 `secret.key` 以及
`manifest.json` 打包成 gzip 压缩的 tar 归档。参数、恢复步骤与安全提示见
[数据备份](../backup/)。

## restore

`pigeon restore -f FILE` 校验备份归档并把数据库与 secret.key 恢复到数据目录。
用法与限制见[数据备份](../backup/)。

## token

```bash
pigeon token create --name agent              # 创建；Token 只向 stdout 输出一次
pigeon token create --name agent --expire 30  # 同上，但 Token 30 天后过期
pigeon token list                  # id、名称、创建、最近使用与过期时间
pigeon token delete <id>           # 吊销
```

不传 `--expire 天数` 时 Token 永久有效。

同样的操作也通过 REST API 提供，见 [Token 与鉴权](../tokens/)。

## account

```bash
pigeon account list                 # id、邮箱、名称与锁定状态
pigeon account lock <id|email>      # 标记账号为锁定
pigeon account unlock <id|email>    # 解除锁定
```

锁定是落库的标记，体现在账号对象的 `locked` 字段上；不会影响同步与发信。
锁定的账号无法删除：`DELETE /api/accounts/{id}` 会返回 `409`，需先解锁。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PIGEON_ADDR` | `127.0.0.1:8787` | `serve` 的监听地址 |
| `PIGEON_DATA` | 系统配置目录 + `/pigeon` | 数据目录 |
| `PIGEON_DEBUG` | — | 任意非空值启用调试日志 |

优先级：命令行参数 > 环境变量 > 默认值。

`serve`、`mcp` 与 `digest --sync` 的日志写入
`<数据目录>/logs/pigeon-YYYY-MM-DD.log`——按本地日期每天一个文件，且只写这里：
不输出到 stdout 或 stderr，因此在 Windows 上双击启动不会留下任何命令行输出。
`serve` 只打印它监听的 URL。

要与默认实例并行再起一个实例，用环境变量换端口（也可同时指定独立数据目录）：

```bash
PIGEON_ADDR=127.0.0.1:8788 pigeon serve
PIGEON_ADDR=127.0.0.1:8788 PIGEON_DATA=/tmp/pigeon-dev pigeon serve
```