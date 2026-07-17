@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo Go was not found on PATH.
  pause
  exit /b 1
)
echo Running Vector 2 public foundation tests...
go test ./...
if errorlevel 1 (
  echo Tests failed. Vector 2 was not started.
  pause
  exit /b 1
)
echo Building Vector 2 public foundation v0.8.2...
go build -o vector2.exe ./cmd/vector2
if errorlevel 1 (
  echo Build failed.
  pause
  exit /b 1
)
echo Open http://127.0.0.1:8080 in your browser.
start "" http://127.0.0.1:8080
vector2.exe -assets assets -workspace vector2_workspace
endlocal
