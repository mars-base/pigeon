---
title: 快速开始
description: 构建 Pigeon、启动服务并添加第一个邮箱账号。
weight: 10
icon: fa-solid fa-rocket
menus:
  main:
    identifier: docs-quickstart
    parent: docs
    weight: 10
    params:
      icon: fa-solid fa-rocket
---

几分钟内让 Pigeon 运行起来并拉取第一批邮件。

> **说明** — `pigeon serve` 同时在同一个地址提供内置 Web UI：浏览器打开
> http://127.0.0.1:8787，输入邮箱地址与密码（QQ 邮箱 / 163 需使用授权码）登录，
> 登录成功后自动加载最近一周的邮件。REST API、CLI 与 MCP 同样完整可用。

## 环境要求

- Go 1.27 或更新版本（从源码构建）
- 一个支持 IMAP/SMTP 的邮箱账号（QQ 邮箱、163 等需要先在服务商后台开启 IMAP，
  并使用授权码作为密码）

## 构建与启动

```bash
git clone https://github.com/mars-base/pigeon
cd pigeon
make build          # 生成 ./pigeon
./pigeon serve      # http://127.0.0.1:8787
```

首次启动时 Pigeon 会创建 `~/.config/pigeon` 数据目录、生成加密密钥，并打印一次
初始 API Token：

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

请保存好这个 Token，远程客户端需要它；本机回环地址的请求无需鉴权。

### 使用 Docker 运行

```bash
docker build -t pigeon .
docker run -d --name pigeon -p 8787:8787 -v pigeon-data:/data pigeon
```

容器监听 `0.0.0.0`；经端口映射进来的请求不属于回环地址，因此必须携带 API Token。

## 添加账号

先让 Pigeon 探测服务商配置：

```bash
curl 'http://127.0.0.1:8787/api/detect?email=someone@qq.com'
```

然后用探测结果创建账号（QQ 邮箱示例）：

```bash
curl -X POST http://127.0.0.1:8787/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "password": "授权码",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'
```

端口、加密方式与显示名默认分别为 `993/465`、`tls` 和邮箱地址，通常可以省略。
完整字段见[账号与自动探测](../accounts/)。

## 同步与读取邮件

```bash
# 刷新邮箱列表并拉取新邮件
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync

# 查看邮箱及其未读数
curl http://127.0.0.1:8787/api/accounts/1/mailboxes

# 查看某个邮箱最近的邮件（id 来自上一步）
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=10'

# 读取邮件全文
curl http://127.0.0.1:8787/api/messages/42
```

也可以直接在终端查看摘要，无需 curl：

```bash
./pigeon digest --sync --limit 10
```

## 接入 AI 客户端

将 MCP 客户端指向 stdio 服务即可：

```json
{
  "mcpServers": {
    "pigeon": {
      "command": "pigeon",
      "args": ["mcp"]
    }
  }
}
```

也可以使用 `pigeon serve` 在 `http://127.0.0.1:8787/mcp` 暴露的 HTTP 端点
（需携带 Bearer Token）。详见 [MCP Server](../mcp/)。

## 下一步

- [REST API 基础](../api/) — 鉴权、错误与接口总览
- [邮箱与同步](../mailboxes/) — 增量同步的原理
- [MCP Server](../mcp/) — 8 个内置邮件工具
- [CLI](../cli/) — digest 参数与 Token 管理