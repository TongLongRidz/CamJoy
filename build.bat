@echo off
setlocal
cd /d "%~dp0"
set CGO_ENABLED=0
go test -v ./...
if errorlevel 1 exit /b 1
go build -trimpath -ldflags="-s -w -H=windowsgui" -o CamJoy.exe ./cmd/camjoy
if errorlevel 1 exit /b 1
echo Built CamJoy.exe successfully!
