_default:
    @just --choose

# 构建最新 Windows 版本并部署到 elpw1 服务器的 c:\bin 目录
# The real binary is cx.core.exe; "cx" resolves to the cx.cmd wrapper via PATHEXT.
deploy-windows:
    npm run build:windows
    ssh elpw1 "del /f c:\\bin\\cx.exe c:\\bin\\cx.bat c:\\bin\\cx.bin c:\\bin\\cx.cmd 2>nul & exit /b 0" | iconv -f GBK -t UTF-8 || true
    scp dist/cx-windows-amd64.exe elpw1:"c:/bin/cx.core.exe"
    ssh elpw1 "c:\\bin\\cx.core.exe init" | iconv -f GBK -t UTF-8 || true
    @echo "Deployed cx.core.exe + cx.cmd to elpw1 c:/bin"

deploy-linux:
    npm run build:linux
    scp dist/cx-linux-amd64 elp-it3:/usr/local/bin/cx.exe
    ssh elp-it3 "chmod +x /usr/local/bin/cx"
    ssh elp-it3 "/usr/local/bin/cx init"
    @echo "Deployed cx to elp-it3 /usr/local/bin"


config-to-linux:
  scp os-config/linux/config.yml elp-it3:~/.config/cx/config.yml

config-to-windows:
  scp os-config/windows/config.yml elpw1:~/.config/cx/config.yml
