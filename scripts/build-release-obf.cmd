@echo off
setlocal DisableDelayedExpansion

where /q py.exe
if errorlevel 1 goto use_python
py.exe -3 -c "import sys; sys.exit(0 if sys.version_info >= (3, 11) else 1)" >nul 2>&1
if errorlevel 1 goto use_python
py.exe -3 "%~dp0build-release-obf.py" %*
exit /b %ERRORLEVEL%

:use_python
where /q python.exe
if errorlevel 1 goto python_missing
python.exe -c "import sys; sys.exit(0 if sys.version_info >= (3, 11) else 1)" >nul 2>&1
if errorlevel 1 goto python_missing
python.exe "%~dp0build-release-obf.py" %*
exit /b %ERRORLEVEL%

:python_missing
>&2 echo [ERROR] Python 3.11 or later is required.
exit /b 1
