@echo off
setlocal
cd /d "%~dp0"
if not exist vector2.exe (
  echo vector2.exe is not present. Building from source...
  call build-and-run.cmd
  exit /b %errorlevel%
)
echo Starting Vector 2 public foundation v0.8.2...
echo Open http://127.0.0.1:8080 in your browser.
start "" http://127.0.0.1:8080
vector2.exe -assets assets -workspace vector2_workspace
endlocal
