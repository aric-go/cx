# 构建最新 Windows 版本并部署到 elpw1 服务器的 c:\bin 目录
# The real binary is cx.bin; "cx" resolves to the cx.cmd wrapper via PATHEXT.
deploy-windows:
    npm run build:windows
    ssh elpw1 "del /f c:\\bin\\cx.exe c:\\bin\\cx.bat c:\\bin\\cx.cmd 2>nul & exit /b 0" | iconv -f GBK -t UTF-8 || true
    scp dist/cx-windows-amd64.exe elpw1:"c:/bin/cx.bin"
    @echo "Deployed cx.bin to elpw1 c:/bin (run cx init there to write cx.cmd)"
