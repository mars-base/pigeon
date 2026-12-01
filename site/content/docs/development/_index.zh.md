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
- Node.js 20+：仅开发计划中的 Web UI 时需要（当前不需要）

## 仓库结构

```
cmd/pigeon        CLI 入口
internal/store    SQLite 存储与加密
internal/detect   服务商自动探测
internal/mailer   IMAP 同步与 SMTP 发信
internal/api      REST API、鉴权与静态资源
internal/mcpsrv   MCP 工具
web               内嵌 UI 资源（占位）
site              本文档站点（Hugo）
tmp               本地参考仓库（已 git 忽略）
```

## 常用命令

```bash
make build     # 构建 ./pigeon 并写入版本号
make run       # 构建并启动服务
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

## Web UI 状态

Web UI 开发暂停中，设计稿在 `tmp/ui-draft/`（已 git 忽略）。计划架构为
React + Vite + Tailwind 前端，像其他客户端一样调用 REST API，构建产物通过
`web/embed.go` 嵌入，保持二进制自包含。将来的桌面 GUI 复用同一套 API，
不重复实现后端逻辑。在此之前 `web/index.html` 是占位落地页。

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