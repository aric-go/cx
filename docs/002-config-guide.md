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

把 exe 放到如 `C:\bin\cx.core.exe`（**注意是 cx.core.exe，不是 cx.exe**），并将
`C:\bin` 加入 PATH。命名很关键，原因有二：PowerShell 的 `&` 只接受可执行扩展名
（`.bin` 会报"操作不被支持"，所以必须是 `.exe`）；独特的名字让 PATHEXT 永远不会
把裸 `cx` 解析到二进制本体 —— `cx` 会解析到 `cx init` 写出的 `cx.cmd` 包装，
cmd 和 PowerShell 都会包装求值，而不是直接跑 exe。

**2. 配 PowerShell**

`cx init` 会打印下面这段，粘进 PowerShell profile
（`notepad $PROFILE` 打开；文件不存在先
`New-Item -Type File -Force $PROFILE`）：

```powershell
function global:cx {
    Invoke-Expression "$( & C:\bin\cx.core.exe @args )"
}
```

重开 PowerShell 生效。

**3. 使用**

与 macOS 相同：`cx` 交互选择跳转，`cx -d`/`-e`/`list` 照常。

> 注意：含反引号 `` ` `` 或 `$` 的路径在 PowerShell 下可能转义异常
> （cx 按 POSIX 规则转义）；常规路径（空格、中文、`\`）没问题。

---

## Windows — cmd.exe

**1. 构建**：同上，`cx.core.exe` 已在 PATH。

**2. 配 cmd**

`cx init` 会**自动创建** `cx.cmd` 到 cx.core.exe 同目录（如 `C:\bin\cx.cmd`），
已存在则不动，`cx init --force` 覆盖。内容与 `scripts/cx.cmd` 一致
（CRLF 行尾；`%~dp0` 锁定同目录的 cx.core.exe）：

```bat
@echo off

:: cx.cmd - cmd.exe wrapper for the cx directory jumper.
:: The real binary is cx.core.exe next to this file; "cx" resolves here
:: (PATHEXT) so both "cx" (interactive) and "cx <alias>" go through the
:: for /f capture which executes the printed cd line.
:: NOTE: no "setlocal" - verified it breaks for /f cd execution.

for /f "delims=" %%a in ('"%~dp0cx.core.exe" %*') do (
    %%a
)
```

PowerShell 包装仍需手动（贴到 `$PROFILE`）。

> **删除旧的 cx.exe / cx.bat / cx_org.exe**：PATHEXT 顺序是
> .COM;.EXE;.BAT;.CMD —— 同目录残留 `cx.exe` 会让 `cx` 绕过包装直接跑 exe
> （打印 cd 行不执行），残留 `cx.bat` 会优先于 `.CMD` 遮蔽新包装。
> `cx init` 会检测并警告。

**3. 使用**

```bat
cx           :: 交互选择跳转（经 cx.cmd 的 for /f 捕获执行）
cx github    :: 传别名直接跳转
cx list      :: 列表
cx -d        :: 干跑
```

> **裸 `cx` 现在在 cmd 下也能跳**：因为 exe 已改名为 `cx.core.exe`，`cx` 只会
> 解析到 cx.cmd 包装。若 stdout 是控制台（没有任何包装捕获，例如直接运行
> cx.core.exe），cx 会在 stderr 提示 cd 行未被求值。

---

## 实测记录（elpw1，Windows Server 2025）

以下为真实机器验证过的行为，供排查参考：

| 操作 | 结果 |
|---|---|
| `C:\bin\cx.core.exe init` | 生成 `C:\bin\cx.cmd`；config 已存在时报 "already exists, leaving it unchanged"；打印 PowerShell 函数（调 `c:\bin\cx.core.exe`） |
| cmd: `cx work` | 经 cx.cmd 的 for /f 捕获执行 → **真实跳转** ✅ |
| cmd: `cx`（交互） | picker 正常渲染；选择后 cd 行由 for /f 捕获执行 ✅ |
| PowerShell: `cx` / `cx <alias>` | 经 `$()` 捕获求值 → 跳转 ✅（需 $PROFILE 函数） |
| 直接跑 `cx.core.exe`（无包装） | 打印 cd 行 + stderr 提示，不跳转 |

### 已踩过的坑

1. **`setlocal` 会破坏 for /f**：cx.cmd 里若加 `setlocal`（含
   `enabledelayedexpansion`），for /f 循环体不会执行捕获到的 cd 行——
   逐字节对比测试确认，原因未深究，保持无 setlocal。
2. **PATHEXT 顺序是 .COM;.EXE;.BAT;.CMD**：二进制绝不能叫 `cx.exe`（会
   遮蔽 cx.cmd）；旧版生成的 `cx.bat` 也必须删（优先于 .CMD）。
   `cx init` 会检测这两种残留并警告。
3. **for /f 会重定向内层命令的 stdout/stdin**：这就是为什么必须有包装
   文件求值 cd 行，而 exe 单独跑永远无法跳转。
4. **PowerShell 转义差异**：cx 按 POSIX 规则转义 `\` `"` `$` 反引号；
   PowerShell 的转义符是反引号，含这两类字符的路径可能出错（实测
   双反斜杠路径在 PS/cmd 下都能正确折叠，常规路径无碍）。
