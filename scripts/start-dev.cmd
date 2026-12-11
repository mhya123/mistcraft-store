@echo off
setlocal EnableExtensions

set "PROJECT_DIR=%~dp0.."

if not exist "%PROJECT_DIR%\go.mod" goto :missing_root

where go >nul 2>nul
if errorlevel 1 goto :missing_go

where corepack >nul 2>nul
if errorlevel 1 goto :missing_corepack

if not exist "%PROJECT_DIR%\frontend\user\node_modules" goto :missing_user_dependencies
if not exist "%PROJECT_DIR%\frontend\admin\node_modules" goto :missing_admin_dependencies
if not exist "%PROJECT_DIR%\config.yml" goto :missing_config

pushd "%PROJECT_DIR%"
if errorlevel 1 goto :missing_root
echo Building the API executable...
go build -o "%PROJECT_DIR%\mistcraft-dev.exe" ./cmd/server
if errorlevel 1 goto :build_failed
popd

set "SERVER_PORT=9091"
start "MistCraft API :9091" /D "%PROJECT_DIR%" "%PROJECT_DIR%\mistcraft-dev.exe"
start "MistCraft User :5173" /D "%PROJECT_DIR%\frontend\user" cmd /k "corepack pnpm run dev"
start "MistCraft Admin :5174" /D "%PROJECT_DIR%\frontend\admin" cmd /k "corepack pnpm run dev"

echo Development services started in separate command windows:
echo   API:   http://localhost:9091
echo   User:  http://localhost:5173
echo   Admin: http://localhost:5174
echo Close each service window to stop that service.
exit /b 0

:missing_root
echo [ERROR] Project root was not found: "%PROJECT_DIR%"
exit /b 1

:missing_go
echo [ERROR] Go was not found. Install Go and add it to PATH.
exit /b 1

:missing_corepack
echo [ERROR] Corepack was not found. Install Node.js and ensure corepack is on PATH.
exit /b 1

:missing_config
echo [ERROR] config.yml is missing. Copy config.yml.example to config.yml and set three distinct strong secrets:
echo app.secret_key, jwt.secret, and user_jwt.secret.
exit /b 1

:build_failed
popd
echo [ERROR] API build failed. The development servers were not started.
exit /b 1

:missing_user_dependencies
echo [ERROR] User frontend dependencies are missing.
echo Run corepack pnpm install from: "%PROJECT_DIR%\frontend\user"
exit /b 1

:missing_admin_dependencies
echo [ERROR] Admin frontend dependencies are missing.
echo Run corepack pnpm install from: "%PROJECT_DIR%\frontend\admin"
exit /b 1
