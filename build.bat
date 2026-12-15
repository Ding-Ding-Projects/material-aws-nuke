@echo off
rem Builds Material AWS Nuke from this source and, if you like, starts it.
rem Works on a fresh Windows machine: it fetches pinned, checksum-verified Go and Node
rem into your user profile and needs no administrator rights for any of that.
rem The real work happens in build\build.ps1, driven by build\manifest.tsv.
setlocal EnableExtensions
rem Capture this script's own folder and name now, because shift also moves the script name.
set "SELF_DIR=%~dp0"
set "SELF_NAME=%~nx0"
set "IS_SILENT="
if "%SILENT%"=="1" set "IS_SILENT=1"
set "PS_ARGS=-Action build"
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
echo Usage: build.bat [desktop^|cli^|web^|deploy] [/s] [--run] [--no-elevate] [--allow-dirty]
echo.
echo   desktop        Build the desktop app (default). Output: desktop\dist\win-unpacked
echo   cli            Build only the bundled aws-nuke.exe
echo   web            Build and serve the web app at http://127.0.0.1:8740
echo   deploy         Build the portable deployment app with this source bundled in.
echo                  Output: deploy\dist\win-unpacked
echo   /s, --silent   No questions, no pauses. Also SILENT=1.
echo   /run, --run    Start the result after a successful build. Also RUN_AFTER_BUILD=1.
echo   --no-elevate   Do not ask Windows for administrator rights.
echo   --allow-dirty  Build even with uncommitted changes.
exit /b 0
