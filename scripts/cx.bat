@echo off
setlocal enabledelayedexpansion

:: 捕获 cx.exe 的输出，把输出的 cd 命令拿出来执行
for /f "delims=" %%a in ('cx.exe %*') do (
    %%a
)
endlocal
