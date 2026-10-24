# 构建最新 Windows 版本并部署到 elpw1 服务器的 c:\bin 目录
deploy-windows:
    npm run build:windows
    ssh elpw1 "del /f c:\\bin\\cx.exe 2>nul & exit /b 0" | iconv -f GBK -t UTF-8 || true
    scp dist/cx-windows-amd64.exe elpw1:"c:/bin/cx.exe"
    @echo "Deployed cx.exe to elpw1 c:/bin"
