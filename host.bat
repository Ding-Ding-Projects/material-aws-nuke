@echo off
rem Runs the Material AWS Nuke web app in a container with Docker Compose.
rem   host.bat            start (or update) it in the background and open the browser
rem   host.bat --logs     follow its log until Ctrl+C
rem   host.bat --status   show whether it is running and healthy
rem   host.bat --stop     stop it (your data stays in the material-aws-nuke-data volume)
rem   host.bat --update   pull the newest image and restart it
rem Without Docker, "build.bat web --run" serves the same app straight from this source.
setlocal EnableExtensions EnableDelayedExpansion
set "SELF_DIR=%~dp0"
cd /d "%SELF_DIR%"
set "MODE=%~1"
if "%MODE%"=="" set "MODE=start"
if /i "%MODE%"=="/?" goto usage
if /i "%MODE%"=="--help" goto usage
where docker >nul 2>nul
if errorlevel 1 (
  echo Docker is not installed. Install Docker Desktop, or run "build.bat web --run" to serve the app without it.
  endlocal & exit /b 1
)
docker info >nul 2>nul
if errorlevel 1 (
  echo Docker is installed but not running. Start Docker Desktop and try again.
  endlocal & exit /b 1
)
if /i "%MODE%"=="start" goto start
if /i "%MODE%"=="--update" goto update
if /i "%MODE%"=="--logs" goto logs
if /i "%MODE%"=="--status" goto status
if /i "%MODE%"=="--stop" goto stop
echo Unknown option: %MODE%
goto usage
:start
docker compose up -d
if errorlevel 1 (endlocal & exit /b 1)
goto wait
:update
docker compose pull
if errorlevel 1 (endlocal & exit /b 1)
docker compose up -d
if errorlevel 1 (endlocal & exit /b 1)
goto wait
:logs
docker compose logs -f --tail 200
endlocal & exit /b 0
:status
docker compose ps
endlocal & exit /b 0
:stop
docker compose down
endlocal & exit /b %ERRORLEVEL%
:wait
set /a TRIES=0
:waitloop
set "STATE=missing"
for /f "usebackq delims=" %%s in (`docker inspect -f "{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}" material-aws-nuke 2^>nul`) do set "STATE=%%s"
if "!STATE!"=="healthy" goto ready
if "!STATE!"=="unhealthy" (
  echo The container reports unhealthy. Recent log:
  docker compose logs --tail 50
  endlocal & exit /b 1
)
set /a TRIES+=1
if !TRIES! geq 60 (
  echo The web app did not become healthy within 2 minutes ^(state: !STATE!^).
  endlocal & exit /b 1
)
timeout /t 2 /nobreak >nul
goto waitloop
:ready
echo Material AWS Nuke is running at http://127.0.0.1:8740 (use --logs to follow it, --stop to stop it).
start "" "http://127.0.0.1:8740/"
endlocal & exit /b 0
:usage
echo Usage: host.bat [--logs^|--status^|--stop^|--update]
endlocal & exit /b 0
