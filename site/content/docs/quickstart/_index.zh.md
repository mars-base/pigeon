---
title: 快速开始
description: 安装 Pigeon、启动服务并添加第一个邮箱账号。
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

## 安装与启动

Linux 与 macOS —— 一条命令，自动识别 x86_64 / arm64，下载最新 release 并放入
`/usr/local/bin` 或 `~/.local/bin`：

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

Windows —— 在 PowerShell 里同样一条命令，无需管理员权限：仅对当前用户安装，
并在桌面与开始菜单各留一个 **Pigeon-Mail** 图标：

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

双击该图标即可启动并自动打开浏览器——没有需要一直开着的命令行窗口。要卸载，
先退出 Pigeon，再删除 `%LOCALAPPDATA%\Pigeon-Mail` 与两个快捷方式。

指定版本或安装目录：`bash -s -- --version v0.1.0 --prefix ~/.local/bin`，
Windows 上则是 `-Version v0.1.0 -Prefix C:\Pigeon`。
也可以从源码构建：`make build && sudo install -m 0755 pigeon /usr/local/bin/`。

启动服务：

```bash
pigeon serve      # http://127.0.0.1:8787
```

要让它在终端关闭后继续运行，就把它放到后台：

```bash
nohup pigeon serve >/dev/null 2>&1 &
```

两种方式日志都写入 `~/.pigeon/logs/pigeon-YYYY-MM-DD.log`，所以重定向掉输出
不会丢任何东西。用 `pkill -x pigeon` 停止。

## 登录前：开启 IMAP 并获取应用专用密码

多数服务商不接受用账号登录密码直连 IMAP/SMTP。添加账号前，先登录邮箱的
网页版设置，做两件事：

1. **开启 IMAP/SMTP 访问。** 它默认通常是关闭的，位置因服务商而异，
   一般在「设置」「邮箱设置」或「POP/IMAP」下面。
2. **创建应用专用密码。** 到账号的**安全**设置里——通常要先开启两步验证——
   生成一串专供客户端使用的密码（Gmail 叫「应用专用密码」，网易叫「授权码」）。
   生成后立刻复制保存，有些服务商只显示一次。

把这一串填进 Pigeon 的密码框，而不是账号登录密码。收信和发信都用它。

登录失败几乎都是这个原因：IMAP 还没开启，或者填了登录密码而不是应用专用密码。
Gmail、网易等服务商的具体步骤见[服务商](../providers/)，那里也列出了
Pigeon 完全无法登录的服务商。

## 升级

再跑一遍安装命令即可——它会拉取最新 release 并原地替换二进制：

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

邮件、账号、Token 与设置都在数据目录里（`~/.pigeon`，Windows 上是
`%USERPROFILE%\.pigeon`），不在二进制里，所以升级不会动到它们。
Windows 用户也可以从开始菜单或桌面图标所在目录运行安装器；两个快捷方式
与下载的图标会随二进制一起刷新。

两点需要注意：

- **先退出 Pigeon。** Windows 上运行中的 `pigeon.exe` 会占用自身文件，
  安装器会停下并提示你先关闭。Linux 与 macOS 上运行时替换文件是安全的，
  但已运行的进程要重启后才会用上新版本。
- **最新版不一定是你想要的。** 用 `--version v0.3.0` / `-Version v0.3.0`
  可以固定在某个可信版本，或者在升级出问题后回退。

用 `pigeon version` 查看当前版本。想装某个特定版本又不动已有那份，
把 `--prefix` / `-Prefix` 指向另一个目录即可。

## API Token

首次启动时 Pigeon 会创建 `~/.pigeon` 数据目录、生成加密密钥，并把初始
API Token 写入日志文件——只写这一次：

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

`pigeon serve` 只打印它监听的 URL，上面这些日志行写入
`~/.pigeon/logs/pigeon-YYYY-MM-DD.log`。请保存好这个 Token——浏览器登录与远程
客户端都会用到（本机回环访问除外）。丢了就用 `pigeon token create --name web`
再建一个。

## 打开浏览器

Pigeon 会自动打开 http://127.0.0.1:8787。若没有打开，手动访问该地址，如提示
输入 API Token 就粘贴上面日志里的 Token，然后输入邮箱地址与密码添加账号
（Gmail 需应用专用密码，QQ 邮箱 / 163 需授权码）。
Pigeon 会自动识别服务商配置并加载最近一周的邮件。
