# Pigeon

**A simple, beautiful, practical email client — with a REST API and MCP for AI agents.**

简单、美观、实用的邮件客户端：单一 Go 二进制，内置 Web UI，同时提供 REST API 与 MCP 接口，
让 AI Agent 和命令行用户也能收发、汇总邮件。

## 特性

- **开箱即用** — 一个二进制、一条命令，无需数据库和前端构建链；数据全部保存在本地 SQLite。
- **Web UI** — 浏览器打开即用：邮箱登录（自动识别服务商）、账号与邮箱导航
  （账号可折叠）、收件箱（首次登录拉取最近 7 天并持续累积，打开期间按设置频率
  自动同步全部账号的收件箱，默认每分钟）、邮件阅读（HTML 沙箱 + 默认拦截远程图片，
  ↑↓ 方向键切换上一封 / 下一封）、星标/已读、
  中英双语界面与可调同步频率（设置中切换，保存于服务端 SQLite）、
  明暗主题（记住在浏览器本地）与移动端适配；写信与搜索开发中。
- **自动配置邮箱** — 输入邮箱地址即可自动识别服务商（Gmail / Outlook / QQ / 163 …），
  由 Thunderbird ISPDB 预设 + MX 记录探测 + 常见命名猜测三级兜底。
- **REST API** — JSON 接口，curl 友好，适合 AI Agent 或脚本调用。
- **MCP Server** — 同时支持 stdio 和 Streamable HTTP，内置 8 个邮件工具，可直接接入
  Claude Code / Claude Desktop 等 MCP 客户端。
- **CLI 邮件汇总** — `pigeon digest` 一条命令查看未读邮件摘要，支持 JSON 输出。
- **文档站点** — 中英双语文档（Hugo + OINK），含按业务功能划分的 REST API 参考，
  源码在 `site/`。
- **安全** — 账号密码使用 AES-256-GCM 加密落盘；API Token 仅存 SHA-256 哈希；
  邮件 HTML 在沙箱 iframe 中渲染并默认拦截远程图片。

## 快速开始

### 从源码构建

```bash
git clone https://github.com/mars-base/pigeon
cd pigeon
make build          # 生成 ./pigeon
./pigeon serve      # 浏览器打开 http://127.0.0.1:8787 即可使用
```

也可以直接 `go install github.com/mars-base/pigeon/cmd/pigeon@latest`。

### Docker

```bash
docker build -t pigeon .
docker run -d -p 8787:8787 -v pigeon-data:/data pigeon
```

容器监听 `0.0.0.0`，非本机访问需要携带 API Token（首次启动日志会打印一次）。

### 添加账号

最简单的方式是浏览器打开 http://127.0.0.1:8787，在弹框中输入邮箱与密码——
Pigeon 自动探测服务商配置、完成登录并加载最近一周邮件。也可以用 REST API 添加：

```bash
# 先探测服务商配置（可选）
curl 'http://127.0.0.1:8787/api/detect?email=someone@gmail.com'

# 创建账号（以下为 QQ 邮箱示例，IMAP/SMTP 主机可通过上一步自动探测）
curl -X POST http://127.0.0.1:8787/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "password": "授权码",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'

# 触发首次同步，然后查看邮件
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=10'
```

QQ / 163 等邮箱需要先在服务商后台开启 IMAP 并使用授权码作为密码。

## 文档

完整文档（项目介绍、快速开始、账号/邮箱/邮件/搜索/发信等按业务功能划分的
REST API 参考、MCP、CLI、安全与架构）位于 `site/`，使用 Hugo + OINK 主题，
中英双语。

```bash
make docs                     # 前台预览（默认 http://localhost:1313）
scripts/serve-docs.sh start   # 后台启动，端口被占用时自动顺延（status/stop/log）
make docs-build               # 构建静态站点到 site/public
```

`site/public` 可部署到任意静态托管（如 Cloudflare Pages，构建命令
`hugo --source site`，输出目录 `site/public`）。

## Roadmap

- [x] **Web UI 基础版** — 邮箱登录 / 账号与邮箱导航（账号可折叠）/ 收件箱（首同步
  最近 7 天，持续累积，自动收信频率可设，默认每分钟）/ 邮件阅读 / 星标与已读 /
  中英双语（默认英文）/ 设置保存于服务端 SQLite / 明暗主题 / 移动端适配
- [ ] **Web UI 进阶** — 写信与回复 / 搜索 / 附件 / 快捷键 / 更多设置项
- [ ] 附件下载与发送（后端）
- [ ] 后台定时同步

## REST API

本机回环地址访问默认免鉴权，便于开发调试；远程访问需 `Authorization: Bearer <token>`。
所有接口返回 JSON。

```bash
# 健康检查
curl http://127.0.0.1:8787/api/health

# 列出账号
curl http://127.0.0.1:8787/api/accounts

# 读取 / 修改客户端设置（界面语言、自动同步频率）
curl http://127.0.0.1:8787/api/settings
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"refreshIntervalMs": 300000}'

# 同步收件箱
curl -X POST http://127.0.0.1:8787/api/accounts/1/sync

# 查看某邮箱最近 20 封邮件
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=20'

# 读取正文（首次自动从服务器拉取）
curl http://127.0.0.1:8787/api/messages/42

# 标为已读并加星
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": true, "flagged": true}'

# 跨账号搜索
curl 'http://127.0.0.1:8787/api/search?q=invoice'

# 发信
curl -X POST http://127.0.0.1:8787/api/accounts/1/send \
  -H 'Content-Type: application/json' \
  -d '{"to": [{"address": "ops@example.com"}], "subject": "Hello", "text": "Hi!"}'

# 探测邮箱服务商配置
curl 'http://127.0.0.1:8787/api/detect?email=someone@gmail.com'
```

远程调用示例：

```bash
TOKEN=$(pigeon token create --name agent)   # Token 只显示一次
curl -H "Authorization: Bearer $TOKEN" http://server:8787/api/accounts
```

## MCP（AI Agent 接入）

### stdio（本地进程）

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

### Streamable HTTP

`pigeon serve` 同时在 `http://127.0.0.1:8787/mcp` 暴露 MCP 端点（需 Bearer Token）：

```json
{
  "mcpServers": {
    "pigeon": {
      "type": "http",
      "url": "http://127.0.0.1:8787/mcp",
      "headers": { "Authorization": "Bearer pigeon_xxx" }
    }
  }
}
```

### 内置工具

| 工具 | 说明 |
|------|------|
| `list_accounts` | 列出已配置账号 |
| `list_mailboxes` | 列出账号下的邮箱及未读数 |
| `list_messages` | 列出邮箱最近邮件（支持只看未读） |
| `read_message` | 读取邮件正文（可选 HTML，自动截断超长内容） |
| `search_messages` | 全文搜索本地缓存 |
| `sync_mailbox` | 拉取最新邮件 |
| `set_message_flags` | 标记已读 / 星标 |
| `send_email` | 发送邮件并存入已发送 |

读类工具不会改变邮件状态；`send_email` 标注为 OpenWorld，客户端会提示确认。

## CLI

```bash
pigeon serve                     # 启动 Web UI + REST + MCP HTTP
pigeon mcp                       # 以 stdio 方式运行 MCP Server
pigeon digest                    # 打印收件箱摘要（最近 10 封）
pigeon digest --unread --limit 5 # 只看 5 封未读
pigeon digest --sync --json      # 先同步再到输出 JSON
pigeon digest --mailbox Sent     # 查看已发送
pigeon token create --name ci    # 创建 API Token（仅输出一次）
pigeon token list                # 列出 Token
```

环境变量：`PIGEON_ADDR`（默认 `127.0.0.1:8787`）、`PIGEON_DATA`（默认 `~/.config/pigeon`）、
`PIGEON_DEBUG=1`。例如与默认实例并行起一个开发实例：

```bash
PIGEON_ADDR=127.0.0.1:8788 PIGEON_DATA=/tmp/pigeon-dev pigeon serve
```

## 架构

```
cmd/pigeon        CLI 入口（serve / mcp / digest / token）
internal/store    SQLite 持久化 + 密码加密 + Token 哈希
internal/detect   服务商预设探测（ISPDB / MX / 猜测）
internal/mailer   IMAP 同步、SMTP 发信、MIME 解析
internal/api      REST API + 鉴权 + MCP HTTP 端点 + 静态资源
internal/mcpsrv   MCP 工具定义（stdio 与 HTTP 共用）
web/              内嵌 Web UI（原生 JS 单页应用，无构建链）
site/             文档站点（Hugo + OINK，中英双语）
```

- 首次登录拉取最近 7 天的邮件正文用于搜索和离线阅读，之后按 UID 增量同步；
  未缓存正文在打开邮件时按需拉取。
- 增量同步基于 UID，`UIDVALIDITY` 变化时自动重建缓存。
- 邮件密码使用随机 `secret.key`（0600）AES-256-GCM 加密；请随数据目录一起备份。
- 运行日志同时写入数据目录的 `logs/pigeon-YYYY-MM-DD.log`，按本地日期自动分文件。

## 开发

```bash
make install  # 优先 /usr/local/bin（需要时自动 sudo），不可行则回退 ~/.local/bin
make test     # 单元测试
make vet      # go vet
make run      # 构建并启动
make dev      # 开发模式：Web UI 从磁盘加载，改动自动刷新浏览器
make docs     # 本地预览文档站点
```

## License

[MIT](LICENSE)