@echo off
setlocal
cd /d "%~dp0"

set "K6_VERSION=v1.0.0"
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
set "OUTPUT=better-k6.exe"

if /i "%~1"=="linux" (
  set "GOOS=linux"
  set "OUTPUT=better-k6-linux"
)

go mod tidy
if errorlevel 1 exit /b 1

xk6 build %K6_VERSION% --with better-k6=. --output "%OUTPUT%"
if errorlevel 1 exit /b 1

echo Build completed: %OUTPUT%
