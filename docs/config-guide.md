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

`cx init` 会打印一个 batch 包装，保存为 PATH 上的 `cx.bat`
（如 `C:\bin\cx.bat`，仓库里也有 `scripts/cx.bat`）：

```bat
@echo off
setlocal enabledelayedexpansion

:: capture cx output and execute each printed cd line
for /f "delims=" %%a in ('c:\bin\cx.exe %*') do (
    %%a
)
endlocal
```

**3. 使用**

```bat
cx github    :: 传别名直接跳转
cx list      :: 列表
cx -d        :: 干跑
```

> **cmd 下不能交互选择**：`for /f` 会把 `cx.exe` 的 stdin 重定向到管道，
> 交互式选择器无法读取控制台。cmd 用户请显式传别名（`cx github`）；
> 想要交互选择请用 PowerShell。PowerShell 下 `cx`（不带参数）不受影响。
