@echo off
rem Fetches every build dependency: pinned Go and Node, then the app's npm packages.
rem Works on a fresh Windows machine: it fetches pinned, checksum-verified Go and Node
rem into your user profile and needs no administrator rights for any of that.
rem The real work happens in build\build.ps1, driven by build\manifest.tsv.
setlocal EnableExtensions
rem Capture this script's own folder and name now, because shift also moves the script name.
set "SELF_DIR=%~dp0"
set "SELF_NAME=%~nx0"
set "IS_SILENT="
if "%SILENT%"=="1" set "IS_SILENT=1"
set "PS_ARGS=-Action fetch"
:parse
if "%~1"=="" goto run
set "ARG=%~1"
if /i "%ARG%"=="/?" goto help
if /i "%ARG%"=="-h" goto help
if /i "%ARG%"=="--help" goto help
if /i "%ARG%"=="/s" (set "PS_ARGS=%PS_ARGS% -Silent" & set "IS_SILENT=1" & goto next)
if /i "%ARG%"=="-s" (set "PS_ARGS=%PS_ARGS% -Silent" & set "IS_SILENT=1" & goto next)
if /i "%ARG%"=="--silent" (set "PS_ARGS=%PS_ARGS% -Silent" & set "IS_SILENT=1" & goto next)
if /i "%ARG%"=="/run" (set "PS_ARGS=%PS_ARGS% -Run" & goto next)
if /i "%ARG%"=="--run" (set "PS_ARGS=%PS_ARGS% -Run" & goto next)
if /i "%ARG%"=="--no-publish" (set "PS_ARGS=%PS_ARGS% -NoPublish" & goto next)
if /i "%ARG%"=="--no-elevate" (set "PS_ARGS=%PS_ARGS% -NoElevate" & goto next)
if /i "%ARG%"=="--allow-dirty" (set "PS_ARGS=%PS_ARGS% -AllowDirty" & goto next)
if /i "%ARG%"=="desktop" (set "PS_ARGS=%PS_ARGS% -Target desktop" & goto next)
if /i "%ARG%"=="cli" (set "PS_ARGS=%PS_ARGS% -Target cli" & goto next)
if /i "%ARG%"=="web" (set "PS_ARGS=%PS_ARGS% -Target web" & goto next)
if /i "%ARG%"=="deploy" (set "PS_ARGS=%PS_ARGS% -Target deploy" & goto next)
echo Unknown option: %ARG%
goto help_fail
:next
shift
goto parse
:run
rem Windows PowerShell must not inherit PowerShell 7's module path, or its own cmdlets fail to load.
set "PSModulePath="
powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%SELF_DIR%build\build.ps1" %PS_ARGS%
set "CODE=%ERRORLEVEL%"
if not "%CODE%"=="0" (echo. & echo The step above failed with exit code %CODE%.)
rem Keep a double-clicked window open so the result can be read.
if not defined IS_SILENT (echo %CMDCMDLINE% | find /i "%SELF_NAME%" >nul && pause)
endlocal & exit /b %CODE%
:help
call :usage
endlocal & exit /b 0
:help_fail
call :usage
endlocal & exit /b 2
:usage
echo Usage: download-dependencies.bat [deploy] [/s]
echo.
echo   Downloads Go and Node at the versions and SHA-256 digests in build\manifest.tsv into
echo   %%LOCALAPPDATA%%\MaterialAwsNuke\toolchain, then installs the desktop app's npm
echo   packages from desktop\package-lock.json. Safe to run again: it re-checks and skips.
echo   deploy         Install the deployment app packages from deploy\package-lock.json.
echo   /s, --silent   No questions, no pauses. Also SILENT=1.
exit /b 0
