_default:
    @just --list

# Shared build ldflags (version from vstamp.yaml -> package.json)
ldflags := '-s -w -X cx/cmd.version=$(vst show)'
name := "cx"

# aliases
alias b := macos-build

[group('dev')]
start *args:
    go run main.go {{args}}

[group('dev')]
tidy:
    go mod tidy

[group('dev')]
test:
    go test ./...

# ------- macos -------
# Build for macOS (arm64 on Apple Silicon)
[group('macos')]
macos-build:
    go build -ldflags "{{ldflags}}" -o dist/{{name}} main.go

# Link the macOS binary into /usr/local/bin
[group('macos')]
macos-link:
    ln -sf "{{justfile_directory()}}/dist/{{name}}" /usr/local/bin/{{name}}

# Remove the linked binary from /usr/local/bin
[group('macos')]
macos-unlink:
    rm -f /usr/local/bin/{{name}}

# ------- linux -------
# Build for Linux amd64
[group('linux')]
linux-build:
    GOOS=linux GOARCH=amd64 go build -ldflags "{{ldflags}}" -o dist/{{name}}-linux-amd64 main.go

# Upload the Linux binary to a server
[group('linux')]
linux-upload-server server='aly1':
    scp dist/{{name}}-linux-amd64 {{server}}:/usr/local/bin/{{name}}

# Upload the Linux binary to Weiyun
[group('linux')]
linux-upload-to-weiyun:
    wy upload dist/{{name}}-linux-amd64 --dir /100-WeiyunCli/002-bins/001-linux/

# ------- windows -------
# Build the Windows binary (PowerShell-only setup; plain cx.exe)
[group('windows')]
windows-build:
    GOOS=windows GOARCH=amd64 go build -ldflags "{{ldflags}}" -o dist/{{name}}-windows-amd64.exe main.go

# Upload the Windows binary to Weiyun
[group('windows')]
windows-upload-to-weiyun:
    wy upload dist/{{name}}-windows-amd64.exe --dir /100-WeiyunCli/002-bins/002-windows/

# ------- deploy -------
# Deploy to elpw1 c:\bin, removing retired cmd.exe wrapper leftovers first
[group('deploy')]
deploy-windows: windows-build
    ssh elpw1 'powershell -NoProfile -Command "Remove-Item -Force -ErrorAction SilentlyContinue c:\bin\cx.core.exe,c:\bin\cx.cmd,c:\bin\cx.bat"' || true
    scp dist/{{name}}-windows-amd64.exe elpw1:"c:/bin/{{name}}.exe"
    ssh elpw1 "c:\\bin\\{{name}}.exe init" | iconv -f GBK -t UTF-8 || true
    @echo "Deployed cx.exe to elpw1 c:/bin"

# Deploy to elp-it3 /usr/local/bin
[group('deploy')]
deploy-linux: linux-build
    scp dist/{{name}}-linux-amd64 elp-it3:/usr/local/bin/{{name}}.exe
    ssh elp-it3 "chmod +x /usr/local/bin/{{name}}"
    ssh elp-it3 "/usr/local/bin/{{name}} init"
    @echo "Deployed cx to elp-it3 /usr/local/bin"

# Push the Linux path config to elp-it3
[group('deploy')]
config-to-linux:
    scp os-config/linux/config.yml elp-it3:~/.config/cx/config.yml

# Push the Windows path config to elpw1
[group('deploy')]
config-to-windows:
    scp os-config/windows/config.yml elpw1:~/.config/cx/config.yml

# ------- composite -------
build-unix-like: macos-build linux-build
build-all: build-unix-like windows-build
