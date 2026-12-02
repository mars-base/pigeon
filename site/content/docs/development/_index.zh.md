---
title: 开发
description: 构建、测试、编写文档与参与贡献。
weight: 130
icon: fa-solid fa-code-branch
menus:
  main:
    identifier: docs-development
    parent: docs
    weight: 130
    params:
      icon: fa-solid fa-code-branch
---

## 环境要求

- Go 1.27 或更新版本（服务器与 CLI）
- Hugo Extended 0.168+（构建本文档站点）
- 无需 Node.js 工具链：Web UI 为原生 HTML/CSS/JS，构建时直接嵌入

## 仓库结构

```
cmd/pigeon        CLI 入口
internal/store    SQLite 存储与加密
internal/detect   服务商自动探测
internal/mailer   IMAP 同步与 SMTP 发信
internal/api      REST API、鉴权与静态资源
internal/mcpsrv   MCP 工具
web               内嵌 Web UI（原生 JS，无需构建）
site              本文档站点（Hugo）
tmp               本地参考仓库（已 git 忽略）
```

## 常用命令

```bash
make build     # 构建 ./pigeon 并写入版本号
make run       # 构建并启动服务
make dev       # 从磁盘加载 Web UI，改动自动刷新
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt Go 源码
make tidy      # go mod tidy
```

版本注入使用 `-X github.com/mars-base/pigeon/internal/version.Version`。

### 文档站点

```bash
make docs                     # 在 http://localhost:1313 前台启动 hugo server
scripts/serve-docs.sh start   # 后台启动，端口被占用时自动顺延
scripts/serve-docs.sh status  # 另有 stop / restart / log
make docs-build               # 静态构建到 site/public
```

`serve-docs.sh` 从 1313 端口开始探测，若被本机其他站点占用则自动改用下一个空闲端口。

站点使用 [OINK](https://oink.pgsty.com/) Hugo 主题。内容位于
`site/content/docs/`，每个页面都有英文原文和 `*.zh.md` 中文翻译。

## 测试

测试全部跑在临时目录中的真实 SQLite 数据库上，不使用 mock：

| 包 | 覆盖内容 |
| --- | --- |
| `internal/store` | 加密、级联删除、邮箱 upsert、邮件存储、标记、Token |
| `internal/mailer` | MIME 解析（multipart、仅 HTML、非法输入） |
| `internal/api` | 鉴权、账号 CRUD、邮件与搜索接口、MCP 握手、静态资源 |

用 `make test`（或 `go test ./...`）运行全部测试。测试会自建临时数据目录，
不会触碰 `~/.config/pigeon`。

## 日志

`serve`、`mcp` 与 `digest --sync` 将结构化日志同时输出到 stderr 与
`<数据目录>/logs/pigeon-YYYY-MM-DD.log`（按本地日期每天一个文件）。每个 API
请求都会记录方法、路径、状态码与耗时；设置 `PIGEON_DEBUG=1` 可额外输出
调试级日志（如 IMAP 连接细节）。

## Web UI

Web UI 是零依赖的原生 JS 单页应用（`web/index.html`、`app.js`、`style.css`），
通过 `web/embed.go` 嵌入二进制，无需 Node.js 构建步骤。它是纯粹的 REST API
客户端：

- **邮箱登录** — 邮箱 + 密码弹框调用 `GET /api/detect` 自动填充 IMAP/SMTP，
  然后 `POST /api/accounts` 并执行首次 `POST /api/accounts/{id}/sync`；
  同步失败会自动回滚该账号。弹框会按服务商提示凭据类型：Gmail 给出
  Google 应用专用密码的链接（若通行密钥或两步验证在手机上，建议用手机
  Chrome 打开），网易 / 腾讯会打开网页版邮箱以便生成授权码。
- **收件箱浏览** — 侧栏展示账号与邮箱，账号默认折叠、点击展开；邮件列表
  展示全部本地缓存（从新到旧，每页 50 封）。缓存起点是账号首次同步的
  7 天前，之后每次同步持续累积。
- **自动收信** — 页面打开期间，当前邮箱与其余账号的收件箱按设置中选定的频率
  自动同步（默认每分钟，可选 30 秒到 15 分钟或关闭），列表与未读数随之刷新；
  侧栏每个账号下方显示该账号的上次同步时间，有新邮件时弹出提示；切回标签页时
  立即刷新。
- **设置** — 显示语言与同步频率保存在服务端 SQLite 数据库中，访问同一实例的
  所有浏览器共用；首次启动自动创建数据库并写入默认值（英文、每分钟）。
- **多语言** — 界面提供英文（默认）与中文，可在设置（“添加账号”按钮下方）
  中切换显示语言。
- **阅读器** — 文本正文或沙箱 iframe 中的 HTML（默认拦截远程图片），星标
  切换，打开邮件自动标为已读；打开状态下按 ↑ / ↓ 方向键浏览上一封 / 下一封，
  列表跟随滚动，到达末尾自动加载更多。
- **远程访问** — 通过网络访问时，Token 弹框将 Bearer Token 保存在
  `localStorage`。

尚未实现：写信/回复、跨账号搜索、附件与更多设置项。将来的桌面 GUI 复用同一套
API，不重复实现后端逻辑。

开发时运行 `make dev`（或 `pigeon serve --web web`）：HTML、CSS、JS 直接从
`web/` 目录读取并禁用缓存，文件一改，已打开的页面自动刷新，无需重新构建或
重启服务。

开发服务默认监听 `127.0.0.1:8787`，可用环境变量换端口，与已有实例并行运行：

```bash
PIGEON_ADDR=127.0.0.1:8788 make dev
```

`PIGEON_DATA` 同样可以指向独立的数据目录。

## Docker

```bash
docker build -t pigeon .
docker run -d -p 8787:8787 -v pigeon-data:/data pigeon
```

镜像以 `CGO_ENABLED=0` 构建、以非 root 用户运行，监听 `0.0.0.0:8787`，数据卷
挂载在 `/data`。

## 参与贡献

- 保持 PR 聚焦；较大的功能请先开 issue 讨论。
- 提交 PR 前运行 `make fmt`、`make vet` 和 `make test`。
- 行为变更时同步更新文档的中英两个版本。
- API 与数据库格式目前务实演进；v0.x 可能随时变化，依赖 API 请固定 commit。