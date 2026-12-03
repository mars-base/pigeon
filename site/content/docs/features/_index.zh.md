---
title: 特色功能
description: Pigeon 的与众不同之处——亮点速览。
weight: 15
icon: fa-solid fa-star
menus:
  main:
    identifier: docs-features
    parent: docs
    weight: 15
    params:
      icon: fa-solid fa-star
---

Pigeon 是一个简单、美观、实用的邮件客户端，同时为 AI Agent 提供 REST API 与
MCP 接口。以下功能全部装在一个 Go 二进制里。

## 单一二进制，零部署负担

- **单个静态二进制。** Web UI、REST API、MCP Server 与 CLI 都在同一个 Go
  可执行文件中——无需外部数据库，也没有前端构建链。
- **一条命令启动。** `pigeon serve` 后浏览器打开 `http://127.0.0.1:8787`
  即可使用；数据保存在 `~/.pigeon`。
- **一行命令安装。** 安装脚本自动下载最新 release（Linux amd64/arm64）——见
  [快速开始](../quickstart/)。

## 本地优先

- **邮件留在本地。** IMAP 邮件缓存到本地 SQLite，离线也能浏览缓存与搜索。
- **没有中间人。** 邮件直接从你的 IMAP 服务器拉取——没有云端中转，没有遥测。
- **实时同步。** 页面打开期间自动同步邮箱；频率可在 30 秒到 15 分钟之间调整，
  也可以关闭。
- **完整历史。** 首次同步拉取最近一周，之后「Load more」逐天回溯更早的邮件。

## 三种使用方式

| 接口 | 适合场景 |
| --- | --- |
| **Web UI** | 在浏览器里浏览和阅读邮件 |
| **REST API** | 脚本与集成——curl 友好的 JSON |
| **MCP Server** | Claude Code、Claude Desktop 等 MCP 客户端（stdio 与 Streamable HTTP，内置 8 个邮件工具） |
| **CLI** | `pigeon digest` 打印未读邮件摘要，支持 JSON 输出 |

## Web UI 亮点

- **开箱即用。** 只需邮箱与密码登录——自动识别服务商（Gmail、Outlook、QQ、
  163 等）并填好服务器配置。
- **可配置的按发件人聚合。** 在设置中开启「按发件人聚合邮件」，邮件列表即折叠为
  每个发件人一行；点击后在右侧查看该发件人的邮件，并可在原处展开阅读任意一封。
  开关保存在服务端，所有浏览器共用。
- **远程图片隐私。** 默认拦截远程图片，横幅提供一键显示；也可以在设置中改为
  自动加载。
- **双语与主题。** 中英双语界面、明暗主题、适配移动端布局。
- **键盘导航。** 用方向键代替鼠标浏览：↑/↓ 在邮件列表间移动（开启聚合时在
  发件人分组间移动），右侧阅读区跟随切换；Enter/Space 打开聚焦的发件人分组；
  Esc 关闭设置与添加账号弹框。
- **共享设置。** 语言、同步频率、图片策略与发件人聚合保存在服务端，所有浏览器
  共用同一份。

## 安全

- 账号密码使用 AES-256-GCM 加密；API Token 仅存 SHA-256 哈希。
- 回环地址请求无需 Token；远程访问必须携带 Bearer Token。
- 邮件 HTML 在沙箱 iframe 中渲染，并启用严格的 CSP。

细节见[安全与部署](../security/)。