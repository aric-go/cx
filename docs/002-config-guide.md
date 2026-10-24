# cx 配置指南

按平台分三节，每节三步：装二进制 → 配 shell → 配跳转条目。

配置文件统一在 `~/.config/cx/config.yml`（Windows 为
`%USERPROFILE%\.config\cx\config.yml`），格式：

```yaml
paths:
  - name: github
    path: $HOME/github
```

- `name` 是别名，`path` 支持 `$VAR`/`${VAR}` 和开头的 `~`（使用时展开，
  `%VAR%` 语法不支持）
- `cx init` 生成含示例条目的配置文件；`cx init --force` 覆盖重建
- 之后的增删改直接编辑这个文件
- `cx -d` 干跑（只显示路径），`cx -e` 校验目录存在，`cx list` 列表

---

## macOS / Linux

**1. 构建**

```shell
pnpm build            # 产出 dist/cx
npm run bin:link      # 软链到 /usr/local/bin/cx
```

**2. 配 shell**

`cx init` 会打印下面这段（`gopath_bin` 自动填好），粘进
`~/.zshrc` / `~/.bashrc`；或直接 source 仓库里的 `scripts/gopath.sh`：

```bash
gopath_bin="/usr/local/bin/cx"
cx() {
    eval "$( "$gopath_bin" "$@" )"
}
```

重开 shell（或 `source` 一下）生效。

**3. 使用**

```shell
cx          # 交互选择 → 跳转
cx -d       # 只显示路径
cx -e       # 目录不存在则报错
cx list
```

---

## Windows — PowerShell

**1. 构建**

```shell
pnpm build:windows     # 产出 dist/cx-windows-amd64.exe
```

把 exe 放到如 `C:\bin\cx.exe`，并将 `C:\bin` 加入 PATH。

**2. 配 PowerShell**

`cx init` 会打印下面这段，粘进 PowerShell profile
（`notepad $PROFILE` 打开；文件不存在先
`New-Item -Type File -Force $PROFILE`）：

```powershell
function global:cx {
    Invoke-Expression "$( & C:\bin\cx.exe @args )"
}
```

重开 PowerShell 生效。

**3. 使用**

与 macOS 相同：`cx` 交互选择跳转，`cx -d`/`-e`/`list` 照常。

> 注意：含反引号 `` ` `` 或 `$` 的路径在 PowerShell 下可能转义异常
> （cx 按 POSIX 规则转义）；常规路径（空格、中文、`\`）没问题。

---

## Windows — cmd.exe

**1. 构建**：同上，`cx.exe` 已在 PATH。

**2. 配 cmd**

`cx init` 会**自动创建** `cx.bat` 到 cx.exe 同目录（如 `C:\bin\cx.bat`），
已存在则不动，`cx init --force` 覆盖。写入的内容与 `scripts/cx.bat` 一致
（CRLF 行尾）：

```bat
@echo off

:: cx.bat - cmd.exe wrapper for the cx directory jumper.
:: Usage: cx.bat <alias>   (the interactive picker needs a real console
:: on stdin, so inside this wrapper pass the alias explicitly)
::
:: NOTE: no "setlocal" here - under some environments (e.g. SSH sessions on
:: Windows Server) setlocal makes the for /f body not execute the cd line.

for /f "delims=" %%a in ('cx.exe %*') do (
    %%a
)
```

PowerShell 包装仍需手动（贴到 `$PROFILE`）。

**3. 使用**

```bat
cx.bat github    :: 显式运行 bat：传别名直接跳转（cmd 下唯一能跳的方式）
cx github        :: 注意：PATHEXT 解析到 cx.exe（EXE 优先于 BAT），
                 :: cd 行打印在提示符上但不会执行；cx 会在 stderr 提示
cx list          :: 列表
cx -d            :: 干跑
```

> **cmd 下必须显式运行 `cx.bat <别名>`**：cmd 的 PATHEXT 让 `cx` 解析到
> `cx.exe`（EXE 优先于 BAT），无论带不带别名都只是打印 cd 行、不会执行；
> 此时 stdout 是控制台（没有被包装捕获），cx 会在 stderr 打印提示。
> 只有显式 `cx.bat <别名>`（for /f 捕获 stdout）才能真正跳转。
> 想要交互选择请用 PowerShell（`$()` 捕获 stdout 并求值，不受影响）。
