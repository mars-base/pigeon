---
title: 架构
description: 组件、数据流与磁盘存储结构。
weight: 120
icon: fa-solid fa-diagram-project
menus:
  main:
    identifier: docs-architecture
    parent: docs
    weight: 120
    params:
      icon: fa-solid fa-diagram-project
---

Pigeon 是一个进程、一个二进制。Web UI 资源、REST API、MCP Server 与 CLI 共用
同一份本地 SQLite 存储。所有界面——包括现有的内置 Web UI 与将来的桌面 GUI——
都是**纯粹的 REST API 客户端**，与脚本、AI Agent 完全一致；服务端没有 UI
专属的特殊接口或旁路。

## 组件

| 包 | 职责 |
| --- | --- |
| `cmd/pigeon` | CLI 入口：`serve`、`mcp`、`digest`、`token` |
| `internal/store` | SQLite 持久化、密码加密、Token 哈希 |
| `internal/detect` | 服务商自动探测（ISPDB、MX、猜测） |
| `internal/mailer` | IMAP 同步、SMTP 发信、MIME 解析 |
| `internal/api` | REST 处理器、鉴权、MCP HTTP 端点、静态资源 |
| `internal/mcpsrv` | 8 个 MCP 工具（stdio 与 HTTP 共用） |
| `internal/version` | 链接期注入的版本号 |
| `web` | 内嵌 Web UI：零依赖的原生 JS 单页应用 |

## 请求路径

```
浏览器 / curl ──► api.REST ──┐
MCP 客户端  ──► /mcp ──► mcpsrv ──┤──► store (SQLite)
stdio MCP   ──► mcpsrv ───────────┤
pigeon digest ────────────────────┘

mailer ──► IMAP 服务器（同步、正文、标记）
       └─► SMTP 服务器（发信）
detect ──► ISPDB / DNS MX
```

`pigeon serve` 组装 API 处理器，把内嵌资源挂载到 `/` 并启动 HTTP 服务。
`pigeon mcp` 不监听端口，直接通过 stdio 运行同一套工具。两者打开同一个数据
目录；SQLite 会串行化写入，多进程同用一个目录可以工作，但不适合高并发。

## 同步流程

1. 按账号的主机、端口与加密方式连接 IMAP 并登录。
2. `LIST` 所有邮箱；跳过 `\Noselect` 与不存在的条目；逐个 upsert 并用
   `STATUS` 读取最新计数。
3. 记录服务器的 `\Sent` 邮箱，发信副本会归档到正确位置。
4. 以只读方式选中目标邮箱。
5. 比较 `UIDVALIDITY`；若变化则丢弃该邮箱的本地缓存——旧 UID 已不可比较。
6. 拉取邮件：
   - **首次同步**：按 IMAP `SEARCH SINCE` 拉取最近 7 天收到的邮件；批次不超过
     200 封时含正文。
   - **增量同步**：搜索比本地最大 UID 更大的邮件；每轮最多 200 封，积压时
     从新到旧处理。批次不超过 200 封时一并保存正文。
7. 解析信封与 MIME、写入邮件，然后更新计数与 `lastSyncAt`。

正文解析提取 `text/plain`、`text/html`、摘要与附件标记。只有 HTML 的邮件会
推导出纯文本，保证搜索与阅读器有文本可用。拉取始终使用 `BODY.PEEK`；之后
打开未缓存正文时执行单封只读拉取。

## 存储结构

数据目录包含：

| 文件 | 用途 |
| --- | --- |
| `pigeon.db`（及 `-wal`、`-shm`） | WAL 模式的 SQLite 数据库 |
| `secret.key` | AES-256-GCM 密码密钥，权限 `0600` |
| `logs/pigeon-YYYY-MM-DD.log` | 按本地日期分文件的运行日志；同时输出到终端 |

| 表 | 内容 |
| --- | --- |
| `accounts` | 账号配置；`password_enc` 保存加密后的密码 |
| `mailboxes` | 邮箱元数据、UID 状态与计数；随账号级联删除 |
| `messages` | 缓存的邮件元数据与正文；随机箱级联删除 |
| `tokens` | Token ID、名称、SHA-256 哈希与时间戳 |

删除账号会级联删除其邮箱与缓存邮件，但绝不会改动 IMAP 服务器。

## 设计取舍

- **缓存而非镜像。** Pigeon 只保留近期窗口用于离线阅读与搜索，服务器始终是
  事实来源，未缓存的内容按需拉取。
- **正文懒加载。** 元数据同步很轻；正文只在上述批次内随同步保存，否则首次
  打开时获取。
- **本地优先鉴权。** 回环客户端跳过 Token；远程客户端没有 Token 就看不到
  邮件，路径上没有任何第三方服务。
- **一套工具，两种传输。** MCP 工具与传输方式解耦，stdio 与 HTTP 共用同一套
  处理器与存储。
- **UI 即 API 客户端。** Web UI 与任何 GUI 都通过本文档中的同一组 REST 接口
  管理账号、收发邮件，没有特权通道。API 是唯一需要测试与加固的契约。
- **无状态 MCP HTTP。** HTTP 端点独立处理每个请求并返回 JSON，便于在任意
  负载均衡后面部署。

## 限制

| 限制项 | 数值 |
| --- | --- |
| 每个邮箱首次同步的时间窗口 | 最近 7 天 |
| 每次增量同步处理的邮件数 | 200 |
| 邮件列表每页数量 | 默认 50，最大 200 |
| 搜索结果数 | 默认 20，最大 100 |
| 存储的纯文本正文 | 256 KiB |
| 存储的 HTML 正文 | 1 MiB |
| 摘要长度 | 180 字符 |