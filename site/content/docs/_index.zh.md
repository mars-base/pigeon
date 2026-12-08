---
title: 文档
description: 了解如何安装、配置和集成 Pigeon。
type: docs
icon: fa-solid fa-book
menus:
  main:
    identifier: docs
    weight: 20
    params:
      icon: fa-solid fa-book
cascade:
  type: docs
  footer_style: slim
---

Pigeon 是单一二进制的本地优先邮件客户端。它把 IMAP 账号同步到 SQLite，并通过
REST API、MCP Server 和命令行摘要对外提供能力。

建议先看快速开始，然后按需跳转到对应功能的文档。REST API 部分按业务功能划分。

- [快速开始](quickstart/) — 安装、运行并添加第一个账号
- [键盘快捷键](shortcuts/) — 脱离鼠标操作的全部快捷键
- [Token 与鉴权](tokens/) — 管理远程访问用的 API Token
- [CLI](cli/) — `pigeon digest` 等命令
- [数据备份](backup/) — 备份数据库与 secret.key，并安全恢复
- [支持的服务商](providers/) — 开箱即用的邮箱服务商
- [REST API 基础](api/) — 地址、鉴权、错误与通用约定
- [账号与自动探测](accounts/) — 创建账号与探测服务商配置
- [邮箱与同步](mailboxes/) — 邮箱列表、计数与 IMAP 同步
- [邮件与标记](messages/) — 读取邮件、懒加载正文与修改标记
- [删除邮件](delete/) — 把邮件移入回收站或永久删除
- [搜索](search/) — 跨账号搜索本地缓存
- [发信](send/) — SMTP 发信并存档到已发送
- [MCP Server](mcp/) — 通过 HTTP 接入 AI 客户端（兼容 stdio）
- [安全与部署](security/) — 加密、Token 与远程运行
- [架构](architecture/) — 组件、数据流与存储结构
{.cards}