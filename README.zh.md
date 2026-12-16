# Pigeon

[English](README.md) | 简体中文

**单一二进制打造的现代本地优先邮件客户端**：邮件聚合、精美的 Web UI，以及面向 AI Agent 的 MCP。

## 亮点

- **邮件聚合** — 按发件人聚合、会话视图，多账号合并进一个统一收件箱。
- **拥抱 AI Agent** — 内置 10 个 MCP 邮件工具与 curl 友好的 REST API，Agent 可直接列出、搜索、读取和发送邮件。
- **现代审美，键盘至上** — 清爽现代的界面，明暗主题、中英双语；`w` 写信、`/` 搜索、`a` 所有收件箱、方向键导航，键盘完成一切。
- **全服务商支持** — Gmail、Outlook、Yahoo、iCloud、QQ、163、126、Foxmail 等数千家服务商，任意自有域名同样支持；配置从 Thunderbird ISPDB、MX 记录与主机名探测中自动识别。
- **一键启动，一键备份** — `pigeon serve` 一键启动全部服务；`pigeon backup` 把数据库与密钥打成一个归档。
- **数据本地、跨平台、可远程** — 邮件全部缓存在本地 SQLite；一个静态二进制运行于 Linux、macOS 与 Windows。部署在家用服务器上，任何浏览器、API 客户端或 MCP Agent 都能远程使用。

## 快速开始

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
pigeon serve      # 浏览器打开 http://127.0.0.1:8787
```

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

输入邮箱与密码即可使用；Gmail 需应用专用密码，QQ / 163 需授权码。bash 那条命令覆盖 Linux 与 macOS；PowerShell 那条在 Windows 上按当前用户安装，并在桌面留一个 **Pigeon-Mail** 图标——双击即可启动并自动打开浏览器，没有需要一直开着的命令行窗口。

再跑一遍同样的命令即可升级——它会替换二进制，邮件与设置不受影响。用 `--version v0.3.0` / `-Version v0.3.0` 可以固定版本或回退。

要让 Pigeon 在终端关闭后继续运行（Linux 与 macOS）：

```bash
nohup pigeon serve >/dev/null 2>&1 &
```

日志本来就写入 `~/.pigeon/logs/`，所以重定向掉输出不会丢任何东西。用 `pkill -x pigeon` 停止。

## 文档

**完整文档：https://mail-pigeon.pages.dev/zh/docs/**（English: https://mail-pigeon.pages.dev/docs/）

涵盖 REST API、MCP、CLI、远程访问、安全等全部内容；源码位于 `site/`。

## MCP

`pigeon serve` 同时在 `http://127.0.0.1:8787/mcp` 暴露 MCP 端点（Streamable HTTP，远程客户端需 Bearer Token）：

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

内置 10 个邮件工具——`mail_list_messages`、`mail_search_messages`、`mail_send_email` 等。

## CLI

```bash
pigeon serve                    # Web UI + REST + MCP
pigeon digest --unread          # 未读摘要
pigeon token create --name ci   # 创建 API Token
pigeon backup                   # 数据库与密钥打包备份
```

其余命令见文档。

## License

[Apache-2.0](LICENSE)