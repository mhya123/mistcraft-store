@echo off
setlocal
cd /d "%~dp0.."
where pwsh.exe >nul 2>nul
if errorlevel 1 goto use_windows_powershell
pwsh.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-release.ps1" %*
exit /b %ERRORLEVEL%

:use_windows_powershell
where powershell.exe >nul 2>nul
if errorlevel 1 goto powershell_missing
powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-release.ps1" %*
exit /b %ERRORLEVEL%

:powershell_missing
echo [ERROR] PowerShell executable not found.
exit /b 1
