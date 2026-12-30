@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
set GO111MODULE=on
go build -trimpath -ldflags="-s -w -H=windowsgui" -o SnipDesk_v46.exe ./cmd/snipdesk
if errorlevel 1 exit /b 1
