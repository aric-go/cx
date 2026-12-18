# cx 配置指南

按平台分两节，每节三步：装二进制 → 配 shell → 配跳转条目。Windows 仅支持
PowerShell（不支持 cmd.exe）。

配置文件统一在 `~/.config/cx/config.yml`（Windows 为
`%USERPROFILE%\.config\cx\config.yml`），格式：

```yaml
paths:
  - name: github
    path: $HOME/github
```

- `name` 是别名，`path` 支持 `$VAR`/`${VAR}` 和开头的 `~`（使用时展开）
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

把 exe 放到如 `C:\bin\cx.exe`（**注意是 cx.exe**），并将 `C:\bin` 加入 PATH。
必须是 `.exe` 扩展名：PowerShell 的 `&` 只接受可执行扩展名（`.bin` 会报
"操作不被支持"）。Windows 只支持 PowerShell，cmd.exe 不在支持范围内。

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

**4. 旧版cmd.exe 残留清理**

若之前使用过 cmd.exe 包装，请删除同目录下的旧文件，避免混淆：

```powershell
Remove-Item -Force -ErrorAction SilentlyContinue C:\bin\cx.core.exe,C:\bin\cx.cmd,C:\bin\cx.bat
```

---

## 构建与版本

- 构建任务集中在 [`justfile`](../justfile)，npm scripts 转调 `just`
- 版本号来自 `package.json`，由 `vstamp.yaml` 同步到 `cmd/root.go` 的
  `version` 变量，构建时通过 `-ldflags "-X cx/cmd.version=<ver>"` 注入
- `just build-all` 一次构建 macOS / Linux / Windows 三个平台

## 代码结构

- `cmd/` — Cobra 命令定义（root / init / list）
- `utils/` — 可复用逻辑：配置读写与路径展开（`config.go`）、cd 行与
  shell 片段渲染（`shell.go`）、终端检测（`console_*.go`、`terminal.go`）
- `internal/picker/` — survey.Select 交互选择器
- `internal/assets/` — 内嵌 shell 片段模板
