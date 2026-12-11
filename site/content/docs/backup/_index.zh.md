---
title: 数据备份
description: 把数据库、secret.key 与清单打包成一个归档，并安全地恢复。
weight: 18
icon: fa-solid fa-box-archive
menus:
  main:
    identifier: docs-backup
    parent: docs
    weight: 18
    params:
      icon: fa-solid fa-box-archive
---

`pigeon backup` 生成恢复实例所需的 gzip 压缩 tar 归档。它只通过 CLI 提供——
不经过服务器与 API，而是像 `pigeon digest` 一样直接打开数据目录。

```bash
pigeon backup                        # 生成 ./pigeon-backup-YYYYMMDD-HHMMSS.tar.gz
pigeon backup -o /backup/pigeon.tar.gz
pigeon backup --to-dir /backup/pigeon   # 时间戳归档写入该目录
```

## 归档内容

| 文件 | 内容 |
| --- | --- |
| `pigeon.db` | SQLite 一致性快照：账号、缓存的邮件、附件、设置与 Token |
| `secret.key` | 解密账号密码的 AES-256-GCM 密钥 |
| `manifest.json` | 归档格式版本、应用版本、创建时间与各文件的 SHA-256 校验和 |

`<数据目录>/logs` 下的运行日志不包含在内。

快照使用 SQLite 的 `VACUUM INTO` 生成，因此备份期间服务器可以继续运行。邮箱
较大时建议在低峰执行——长时间快照会推迟 WAL checkpoint。

## 注意事项

**不要手动复制 `pigeon.db` 当备份（`cp`、`rsync`、`scp`、只对单文件打快照等
都不行）。** Pigeon 的 SQLite 运行在 WAL 模式，最近的写入可能还在
`pigeon.db-wal` 里：只拷 `pigeon.db` 会丢数据；在服务器持续写入时逐个拷
`.db`/`-wal`/`-shm` 还可能拿到读写交错的不一致快照，`integrity_check` 都可能
直接失败。备份一律使用 `pigeon backup`——`VACUUM INTO` 产出的是事务一致的
快照，服务器运行中也可以执行。

如果确实只能做文件级复制，请先停掉 `pigeon serve` / `pigeon mcp`，再复制整个
数据目录（至少要把 `pigeon.db` 和当时存在的 `pigeon.db-wal`、`pigeon.db-shm`
一起复制）。

快照会写在输出文件所在的文件系统上，因此该处需要约等于数据库大小的可用空间。
在线备份对服务几乎没有影响：快照本身只读，`pigeon backup` 只在打开数据库时
持有毫秒级的写锁。

## 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-o` | `./pigeon-backup-<时间戳>.tar.gz` | 输出文件；必须不存在；不能与 `--to-dir` 同时使用 |
| `--to-dir` | — | 时间戳归档写入的目录；不存在时创建（`0700`）；可单独使用，无需 `-o` |
| `--data` | `~/.pigeon` | 数据目录 |

缺少 `pigeon.db` 或 `secret.key` 时命令会直接报错：为现有数据库新建密钥只会
产出一个永远无法解密旧密码的归档。输出文件权限为 `0600`，绝不覆盖已有文件，
失败时会删除半成品。

## 示例

### 集中保存备份

```bash
pigeon backup --to-dir /backup/pigeon
# → /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

`--to-dir` 在目录不存在时以 `0700` 创建，并沿用时间戳文件名，无需再给 `-o`。

### 备份服务器上的数据目录

```bash
sudo -u pigeon pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
# 等价的写法：用环境变量指定数据目录
PIGEON_DATA=/srv/pigeon pigeon backup --to-dir /backup/pigeon
```

请用拥有数据目录的用户执行；显式 `--data`（或 `PIGEON_DATA`）让命令不再依赖
当前工作目录。

### 用 cron 每天备份

```cron
# /etc/cron.d/pigeon-backup — 每天 03:17 备份，30 天后清理
17 3 * * * pigeon /usr/local/bin/pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
30 3 * * * pigeon find /backup/pigeon -name 'pigeon-backup-*.tar.gz' -mtime +30 -delete
```

cron 的 `PATH` 很精简，请写绝对路径；显式 `--data`/`--to-dir` 可避免依赖工作
目录。邮件量大的实例请错开高峰（见上文注意事项）。

### 异地保存前加密归档

```bash
age -r age1ql3z7hjy54pw3hyww5a… \
  -o /backup/pigeon/pigeon-backup-20261208-103241.tar.gz.age \
  /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

归档里含 `secret.key`，离开本机前请先加密（也可用 `gpg`）。

### 不恢复也能检查归档

```bash
tar tzf pigeon-backup-20261208-103241.tar.gz            # pigeon.db、secret.key、manifest.json
mkdir /tmp/pigeon-check
tar xzf pigeon-backup-20261208-103241.tar.gz -C /tmp/pigeon-check
cd /tmp/pigeon-check && sha256sum pigeon.db secret.key   # 与 manifest.json 对照
rm -rf /tmp/pigeon-check                                 # 密钥刚被解包到这里，用完即删
```

## 安全提示

**归档里包含解密邮件密码的密钥，请像对待密码一样对待它。** 异地保存前建议再
加密（例如 `age` 或 `gpg`），搬运后可用 `manifest.json` 里的校验和确认完整性：

```bash
sha256sum pigeon.db secret.key   # 与 manifest.json 对比
```

## 恢复备份

用 `pigeon restore` 把备份解包回数据目录：

```bash
pigeon restore -f pigeon-backup-20261204-153005.tar.gz            # 恢复到 ~/.pigeon
pigeon restore --data /srv/pigeon -f /backup/pigeon.tar.gz
```

它会先用 `manifest.json` 里的 SHA-256 校验每个文件，确认 `secret.key` 为
32 字节、数据库通过 SQLite 的 `integrity_check`，全部通过后才写入。目标
目录里不能已有 `pigeon.db`、`secret.key` 或残留的 `-wal`/`-shm` 文件——命令
会拒绝而不是覆盖。目标目录不存在时会以 `0700` 创建。

覆盖已有实例的典型流程：

1. 停止运行中的服务器（`pigeon serve` / `pigeon mcp`）。
2. 移走或删除旧的状态文件：

   ```bash
   cd ~/.pigeon
   rm -f pigeon.db pigeon.db-wal pigeon.db-shm secret.key
   ```

3. 恢复并重新启动：

   ```bash
   pigeon restore -f /path/to/pigeon-backup-20261204-153005.tar.gz
   pigeon serve
   ```

归档保留每个文件的 `0600` 权限；请用运行 Pigeon 的同一用户执行恢复。归档
本身就是普通 tar.gz，也可以手动解包。

### 恢复到并行实例

```bash
pigeon restore --data /srv/pigeon-test -f /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
PIGEON_DATA=/srv/pigeon-test pigeon serve --addr 127.0.0.1:8788
```

恢复到新路径即可在不碰线上实例的前提下翻看旧邮件。目标目录不能已有
`pigeon.db`、`secret.key` 或残留的 `-wal`/`-shm` 文件。看完后停掉测试服务器
并删除该目录。

## Windows

归档文件在所有平台上完全相同——在 Windows 上做的备份可以恢复到 Linux 或
macOS，反之亦然。这正是该格式的意义：迁移到新主机或新操作系统时，无需重新
下载邮件，也无需重新填写各服务商的授权码。

需要区分两个目录，它们是刻意分开的：

| 内容 | 位置 |
| --- | --- |
| 程序 | `%LOCALAPPDATA%\Pigeon-Mail\pigeon.exe` |
| 数据 | `%USERPROFILE%\.pigeon` |

更新或删除程序目录不会影响邮件。桌面与开始菜单的快捷方式启动 `pigeon.exe`
时不带参数，因此走的就是这个默认数据目录。

安装器不会把 Pigeon 加进 `PATH`——它本来就该从图标启动。执行下面的命令时，
请用完整路径，或者带 `-AddPath` 重装：

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
& $pigeon version
```

### 停止与重启 Pigeon

从桌面或开始菜单图标启动的 Pigeon 会隐藏控制台窗口，因此没有窗口可关——
**要用任务管理器来停**：

1. 按 `Ctrl+Shift+Esc` 打开任务管理器（或右键任务栏，选择**任务管理器**）。
2. 在**进程**页签找到 **`pigeon.exe`**。二进制不带版本资源，所以任务管理器
   只显示这个文件名。若你运行了多个实例，每个都会单独出现；请结束要操作的
   那个数据目录对应的实例。
3. 点击**结束任务**。
4. 重新启动时，双击桌面上的 **Pigeon-Mail** 图标。

升级与恢复都需要先停掉 Pigeon：安装器拒绝替换运行中的 `pigeon.exe`，因为它
占着自身文件；`restore` 拒绝写入仍有活动状态文件的目录。**备份不需要停服务**
——服务器运行时快照依然一致。

**结束任务是强制停止。** 服务器不会正常关闭，因此 `pigeon.db-wal` 与
`pigeon.db-shm` 会带着最近的提交残留下来。这对备份无害——下次打开数据库时
SQLite 会重放 WAL——但 `restore` 会把这些文件视为已有状态而拒绝执行，所以下面
的恢复步骤里要显式删除它们。

### 备份

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
& $pigeon backup --to-dir "$env:USERPROFILE\Documents\pigeon-backups"
# → C:\Users\me\Documents\pigeon-backups\pigeon-backup-20261211-114801.tar.gz
```

所有路径都要加引号：Windows 用户目录里带空格的文件夹不止 `Documents` 一个。
`--to-dir` 在目录不存在时会自动创建，因此无需再给 `-o`。

备份期间服务器可以继续运行——快照是只读的 `VACUUM INTO`，`pigeon backup`
只在打开数据库时持有极短的写锁。服务器运行期间 `-wal` 与 `-shm` 文件会一直
保留，服务器关闭时才 checkpoint 进 `pigeon.db`。

### 恢复

`pigeon restore` 拒绝覆盖已有实例，因此要先停掉服务器。停服务有两层原因：
运行中的 `pigeon.exe` 占着 `pigeon.db`，而且它的 `-wal`/`-shm` 是活动文件——
在服务器运行中删掉它们，会丢掉尚未 checkpoint 的写入。

请先停掉 Pigeon（见[停止与重启 Pigeon](#停止与重启-pigeon)——任务管理器 →
**结束任务**，之后双击桌面图标重新启动）。只停拥有目标目录的那个实例；
`Stop-Process -Name pigeon` 会杀掉**所有** `pigeon.exe`，包括正在服务另一个
数据目录的第二个实例：

```powershell
$pigeon = "$env:LOCALAPPDATA\Pigeon-Mail\pigeon.exe"
$data   = "$env:USERPROFILE\.pigeon"

# 停掉使用 $data 的实例——若你还跑了其他实例，请分别处理
Get-CimInstance Win32_Process -Filter "Name='pigeon.exe'" |
  Where-Object { $_.CommandLine -like "*$data*" } |
  ForEach-Object { Stop-Process -Id $_.ProcessId -Force }

# 现在安全了：没有进程占用数据库
Remove-Item "$data\pigeon.db", "$data\pigeon.db-wal", `
            "$data\pigeon.db-shm", "$data\secret.key" `
            -ErrorAction SilentlyContinue

& $pigeon restore --data $data -f "$env:USERPROFILE\Documents\pigeon-backups\pigeon-backup-20261211-114801.tar.gz"
```

然后双击桌面上的 **Pigeon-Mail** 图标重新启动 Pigeon，或在终端里执行
`& $pigeon serve`。

如果跳过停服务这一步，`restore` 会报 `data directory … already contains
pigeon.db` 并原样退出——它绝不覆盖。

### 不恢复也能检查归档

Windows 没有 `sha256sum`，`Get-FileHash` 作用相同；Windows 10 1803 及以后
自带 `tar`。

```powershell
$check = "$env:TEMP\pigeon-check"
New-Item -ItemType Directory -Path $check -Force | Out-Null
tar tzf pigeon-backup-20261211-114801.tar.gz     # pigeon.db、secret.key、manifest.json
tar xzf pigeon-backup-20261211-114801.tar.gz -C $check
Get-FileHash "$check\pigeon.db", "$check\secret.key" -Algorithm SHA256   # 与 manifest.json 对照
Remove-Item $check -Recurse -Force                # 密钥刚被解包到这里，用完即删
```

### 迁移到另一台机器

把归档拷过去，在目标机器上恢复：

```powershell
# Windows → Windows
& $pigeon restore --data $data -f "\\server\share\pigeon-backup-20261211-114801.tar.gz"
```

```bash
# Windows → Linux / macOS
pigeon restore -f ~/pigeon-backup-20261211-114801.tar.gz
pigeon serve
```

全程没有任何转换。归档里存的是裸文件名（`pigeon.db`、`secret.key`、
`manifest.json`，不含盘符），SQLite 与 AES-256-GCM 密钥都与平台无关，因此
同一个归档在任何受支持的操作系统上都能用。`pigeon restore` 会先校验
checksum 并执行 `integrity_check` 再写入，所以传输不完整会在碰数据目录之前
就失败。

### 排查

| 现象 | 原因 |
| --- | --- |
| `data directory … already contains pigeon.db` | 服务器还在运行，或旧的状态文件没删干净 |
| `The process cannot access the file … because it is being used by another process` | `pigeon.exe` 正在运行——停掉使用该数据目录的那个实例 |
| `check database: SQL logic error: invalid uri authority: C:` | Windows 上版本过旧——升级到当前版本 |

最后一条是旧版本的一个缺陷：完整性检查构造 SQLite URI 时把 Windows 盘符
放进了 authority 位置，导致 Windows 上**每一次**恢复都失败。备份本身从未
受影响。